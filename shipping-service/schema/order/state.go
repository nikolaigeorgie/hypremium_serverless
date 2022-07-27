package order

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"log"

	shippo "github.com/coldbrewcloud/go-shippo"
	"github.com/coldbrewcloud/go-shippo/models"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/inbound_shipment"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/outbound_shipment"
	"github.com/qor/transition"
)

// GetState get current state from
func (o Order) GetState() string {
	return o.State
}

// consts for all Order states
const (
	DeliveredToCustomer        = "delivered_to_customer"
	DeliveredToSeller          = "delivered_to_seller"
	Error                      = "error"
	OrderSubmitted             = "order_submitted"
	PackageLostToCustomer      = "package_lost_to_customer"
	PackageLostToSeller        = "package_lost_to_seller"
	PackageLostToWarehouse     = "package_lost_to_warehouse"
	SellerShippedToWarehouse   = "seller_shipped_to_warehouse"
	TimeOutShipment            = "time_out_shipment"
	WarehouseAccepted          = "warehouse_accepted"
	WarehouseReceived          = "warehouse_received"
	WarehouseRejected          = "warehouse_rejected"
	WarehouseShippedToCustomer = "warehouse_shipped_to_customer"
	WarehouseShippedToSeller   = "warehouse_shipped_to_seller"
)

// SetState set state to Stater, just set, won't save it into database
func (o *Order) SetState(name string) {
	o.State = name
}

// SetStateByListingState is used in the order_state handler to set the appropriate state in response to it's listing's state.
func (o *Order) SetStateByListingState(db *gorm.DB, orderNumber string, listingState string) error {
	triggerEventMap := map[string]string{
		"charge_failed":        "charge_failed",
		"charge_invalid":       "charge_invalid",
		"time_out_shipment":    "failed_to_ship",
		"shipped_to_warehouse": "seller_shipped",
	}

	_, err := o.TriggerEvent(db, orderNumber, triggerEventMap[listingState])
	return err
}

// TriggerEvent is used to trigger a state machine event for this entity.
func (o *Order) TriggerEvent(db *gorm.DB, orderNumber string, event string) ([]byte, error) {
	lsm := initStates()

	if err := db.Preload("InboundShipment.Address").Preload("OutboundShipment.Address").Where("order_number = ?", orderNumber).First(o).Error; err != nil {
		return nil, err

	} else if err = lsm.Trigger(event, o, db); err != nil {
		return nil, err

	} else if err = db.Save(o).Error; err != nil {
		return nil, err
	}

	jsonb, _ := json.Marshal(o)
	return jsonb, nil
}

// updateCharge is used for refunds and captures
func updateCharge(updateType string, shouldApplySellerFee bool) func(interface{}, *gorm.DB) error {
	return func(o interface{}, db *gorm.DB) error {
		var oi = o.(*Order)
		return oi.issueChargeUpdate(updateType, shouldApplySellerFee)
	}
}

func appendToOrderNumber() func(interface{}, *gorm.DB) error {
	return func(oi interface{}, db *gorm.DB) error {
		o := oi.(*Order)
		o.OrderNumber = o.OrderNumber + "e"
		o.InboundShipment.OrderNumber = o.OrderNumber
		o.OutboundShipment.OrderNumber = o.OrderNumber
		return nil
	}
}

//cancelInboundShippingLabel will cancel the created UPS label when a seller fails to ship
func cancelInboundShippingLabel() func(interface{}, *gorm.DB) error {
	return func(o interface{}, db *gorm.DB) error {

		oi := o.(*Order)
		is := &inbound_shipment.InboundShipment{InboundShipment: *oi.InboundShipment}

		c := shippo.NewClientWithVersion(schema.GetSecret("SHIPPO_API_KEY"), shippo.APIVersion20170329)

		refundInput := &models.RefundInput{
			Transaction: is.ShippoTransactionID,
		}

		c.CreateRefund(refundInput)

		return nil
	}
}

func createOutboundShippingLabel(warehouseAccepted bool) func(interface{}, *gorm.DB) error {
	return func(o interface{}, db *gorm.DB) error {
		oi := o.(*Order)

		os := &outbound_shipment.OutboundShipment{OutboundShipment: *oi.OutboundShipment}

		if !warehouseAccepted {
			os.AddressID = oi.InboundShipment.AddressID
			os.Address = schema.Address{}
			db.Save(&os)
		}

		if err := os.CreateShipment(db, os.ID); err != nil {
			return err
		}

		oi.OutboundShipment = nil

		return nil
	}
}

func initStates() *transition.StateMachine {
	osm := transition.New(&Order{})

	osm.Initial(OrderSubmitted)
	osm.State(Error).
		Enter(publishStateChange(Error)).
		Enter(cancelInboundShippingLabel()).
		Enter(pushNotification("Your order has been cancelled.")).
		Enter(appendToOrderNumber())
	osm.State(TimeOutShipment).Enter(updateCharge("refund", true)).Enter(cancelInboundShippingLabel()).Enter(pushNotification("The seller has not shipped your order and it has been cancelled."))
	osm.State(SellerShippedToWarehouse).Enter(pushNotification("The seller has confirmed your order."))
	osm.State(PackageLostToWarehouse)
	osm.State(WarehouseReceived)
	osm.State(WarehouseRejected).Enter(updateCharge("refund", true)).Enter(publishStateChange(WarehouseRejected)).Enter(pushNotification("Your order was rejected by our warehouse. It has been cancelled."))
	osm.State(WarehouseShippedToSeller).Enter(publishStateChange(WarehouseShippedToSeller))
	osm.State(PackageLostToSeller)
	osm.State(DeliveredToSeller).Enter(publishStateChange(DeliveredToSeller))
	osm.State(WarehouseAccepted).Enter(updateCharge("authenticate", false)).Enter(publishStateChange(WarehouseAccepted))
	osm.State(WarehouseShippedToCustomer).Enter(publishStateChange(WarehouseShippedToCustomer)).Enter(pushNotification("Your order has been authenticated and shipped to you."))
	osm.State(PackageLostToCustomer)
	osm.State(DeliveredToCustomer).Enter(publishStateChange(DeliveredToCustomer))

	osm.Event("charge_invalid").To(Error).From(OrderSubmitted, SellerShippedToWarehouse, WarehouseReceived).Before(updateCharge("refund", false)).After(sendOrderUpdateEmail())
	osm.Event("seller_shipped").To(SellerShippedToWarehouse).From(OrderSubmitted)
	osm.Event("warehouse_receive").To(WarehouseReceived).From(SellerShippedToWarehouse).After(sendOrderUpdateEmail())
	osm.Event("failed_to_ship").To(TimeOutShipment).From(OrderSubmitted, SellerShippedToWarehouse).After(sendOrderUpdateEmail())
	osm.Event("warehouse_reject").To(WarehouseRejected).From(WarehouseReceived).After(createOutboundShippingLabel(false)).After(sendOrderUpdateEmail())
	osm.Event("warehouse_return").To(WarehouseShippedToSeller).From(WarehouseRejected)
	osm.Event("warehouse_accept").To(WarehouseAccepted).From(WarehouseReceived).After(createOutboundShippingLabel(true))
	osm.Event("warehouse_ship").To(WarehouseShippedToCustomer).From(WarehouseAccepted).After(sendOrderUpdateEmail())
	osm.Event("lost_to_warehouse").To(PackageLostToWarehouse).From(SellerShippedToWarehouse)
	osm.Event("lost_to_seller").To(PackageLostToSeller).From(WarehouseShippedToSeller)
	osm.Event("lost_to_customer").To(PackageLostToCustomer).From(WarehouseShippedToCustomer)
	osm.Event("deliver_to_seller").To(DeliveredToSeller).From(WarehouseShippedToSeller, PackageLostToSeller)
	osm.Event("deliver_to_customer").To(DeliveredToCustomer).From(WarehouseShippedToCustomer, PackageLostToCustomer)
	osm.Event("deliver_to_warehouse").To(WarehouseReceived).From(PackageLostToWarehouse)

	return osm
}

func publishStateChange(state string) func(interface{}, *gorm.DB) error {
	return func(o interface{}, db *gorm.DB) error {
		oi := o.(*Order)

		if err := oi.publishStateChange(oi.OrderNumber, state); err != nil {
			panic("state sns error: " + err.Error())
		}

		return nil
	}
}

func pushNotification(message string) func(interface{}, *gorm.DB) error {
	return func(o interface{}, db *gorm.DB) error {
		oi := o.(*Order)

		if err := oi.publishPushNotification(db, message); err != nil {
			log.Println("push notification sns error: " + err.Error())
		}

		return nil
	}
}

func (o *Order) preloadStateLog(db *gorm.DB) {
	scl := transition.GetStateChangeLogs(o, db)
	o.StateChangeLogs = scl
}

func sendOrderUpdateEmail() func(o interface{}, db *gorm.DB) error {
	return func(o interface{}, db *gorm.DB) error {

		type productDetails struct {
			Name   string   `json:"name"`
			Photos []string `json:"photos"`
			SKU    string   `json:"sku"`
		}

		var (
			email schema.PublishOrderUpdateEmailRequestInput
			err   error
			value driver.Value
			body  string

			oi = o.(*Order)

			listingDetails struct {
				Product *productDetails
				UserID  string `json:"user_id"`
				Size    string `json:"size"`
			}
		)

		value, err = oi.Listing.Value()
		if err != nil {
			return err
		}

		err = json.Unmarshal(value.([]byte), &listingDetails)
		if err != nil {
			return err
		}

		if listingDetails.Product.SKU == "" {
			listingDetails.Product.SKU = "N/A"
		}

		email.EmailUserID = oi.UserID
		email.SettingsType = "order"

		switch oi.State {
		case WarehouseReceived:
			body = fmt.Sprintf(warehouseReceivedEmail,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name,
				oi.OrderNumber)
			email.EmailSubject = fmt.Sprintf("Your Order %v Has Arrived at Our Warehouse", oi.OrderNumber)

		case WarehouseRejected:
			cleanDB := db
			oi.OutboundShipment = &schema.OutboundShipment{}
			cleanDB.Table("outbound_shipments").Where("order_number = ?", oi.OrderNumber).Preload("Address").First(oi.OutboundShipment)

			email.EmailUserID = listingDetails.UserID
			email.SettingsType = "listing"
			email.EmailHTMLBody = fmt.Sprintf(warehouseRejectedEmailToSeller,
				oi.OrderNumber,
				listingDetails.Product.Name,
				oi.RejectionReason,
				oi.OutboundShipment.TrackingNumber,
				oi.OrderNumber,
				oi.CreatedAt.Format("02-Jan-2006"),
				oi.OutboundShipment.Address.Addressee,
				oi.OutboundShipment.Address.StreetAddress,
				oi.OutboundShipment.Address.City,
				oi.OutboundShipment.Address.State,
				oi.OutboundShipment.Address.Zip,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name,
				listingDetails.Size,
				listingDetails.Product.SKU,
				oi.ChargeAmount/100)
			email.EmailSubject = fmt.Sprintf("Hypremium #%v - Issue - %v", oi.OrderNumber, oi.RejectionReason)
			schema.PublishOrderUpdateEmailRequest(email)

			email.EmailUserID = oi.UserID
			email.SettingsType = "order"
			body = fmt.Sprintf(warehouseRejectedEmailToBuyer,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name)
			email.EmailSubject = fmt.Sprintf("Your Order %v Encountered Issues In Our Authentication Process", oi.OrderNumber)

		case WarehouseShippedToCustomer:
			body = fmt.Sprintf(warehouseAcceptedEmail,
				oi.OrderNumber,
				oi.OutboundShipment.TrackingNumber,
				oi.OrderNumber,
				oi.CreatedAt.Format("02-Jan-2006"),
				oi.OutboundShipment.Address.Addressee,
				oi.OutboundShipment.Address.StreetAddress,
				oi.OutboundShipment.Address.City,
				oi.OutboundShipment.Address.State,
				oi.OutboundShipment.Address.Zip,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name,
				listingDetails.Size,
				listingDetails.Product.SKU,
				oi.ChargeAmount/100,
				oi.ChargeAmount/100)
			email.EmailSubject = fmt.Sprintf("Your Order %v Has Been Shipped", oi.OrderNumber)

		case WarehouseShippedToSeller:
			email.EmailUserID = listingDetails.UserID
			email.SettingsType = "listing"
			body = fmt.Sprintf(warehouseRejectedReturnEmail,
				listingDetails.Product.Photos[0],
				oi.OutboundShipment.TrackingNumber)
			email.EmailSubject = fmt.Sprintf("Your Rejected Order %v Is Being Returned To You", oi.OrderNumber)

		case Error:
			email.EmailUserID = listingDetails.UserID
			email.SettingsType = "listing"
			email.EmailHTMLBody = fmt.Sprintf(warehouseErroredEmailToSeller,
				oi.OrderNumber,
				oi.InboundShipment.Address.Addressee,
				oi.InboundShipment.Address.StreetAddress,
				oi.InboundShipment.Address.City,
				oi.InboundShipment.Address.State,
				oi.InboundShipment.Address.Zip,
				oi.ChargeAmount/100,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name,
				listingDetails.Size,
				listingDetails.Product.SKU,
				oi.ChargeAmount/100)
			email.EmailSubject = fmt.Sprintf("Hypremium #%v - Issue - Order Cancelled", oi.OrderNumber)
			schema.PublishOrderUpdateEmailRequest(email)

			email.EmailUserID = oi.UserID
			email.SettingsType = "order"
			body = fmt.Sprintf(warehouseErroredEmailToBuyer,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name)
			email.EmailSubject = fmt.Sprintf("Hypremium #%v Payment Failure", oi.OrderNumber)

		case TimeOutShipment:
			email.EmailUserID = listingDetails.UserID
			email.SettingsType = "listing"
			email.EmailHTMLBody = fmt.Sprintf(failedToShipSeller,
				oi.OrderNumber,
				oi.OrderNumber,
				oi.CreatedAt.Format("02-Jan-2006"),
				oi.InboundShipment.Address.Addressee,
				oi.InboundShipment.Address.StreetAddress,
				oi.InboundShipment.Address.City,
				oi.InboundShipment.Address.State,
				oi.InboundShipment.Address.Zip,
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name,
				listingDetails.Size,
				listingDetails.Product.SKU,
				oi.ChargeAmount/100)
			email.EmailSubject = fmt.Sprintf("Hypremium #%v - Issue - Failure to Ship Within 48 Hours", oi.OrderNumber)
			schema.PublishOrderUpdateEmailRequest(email)

			email.EmailUserID = oi.UserID
			email.SettingsType = "order"
			body = fmt.Sprintf(failedToShipBuyer,
				oi.OrderNumber,
				oi.OrderNumber,
				oi.CreatedAt.Format("02-Jan-2006"),
				listingDetails.Product.Photos[0],
				listingDetails.Product.Name,
				oi.ChargeAmount/100)
			email.EmailSubject = fmt.Sprintf("Hypremium #%v - Your Order Has Been Cancelled", oi.OrderNumber)
		}

		email.EmailHTMLBody = body

		schema.PublishOrderUpdateEmailRequest(email)
		return nil
	}
}
