package listing

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/qor/transition"
	"github.com/rickar/cal"
)

// Listing States
const (
	AppRejected         = "app_rejected"
	Authenticated       = "authenticated"
	Deactivated         = "deactivated"
	Held                = "held"
	Listed              = "listed"
	Pending             = "pending"
	PendingProduct      = "pending_product"
	PendingProductDraft = "pending_product_draft"
	ReceivedByCustomer  = "received_by_customer"
	ReceivedBySeller    = "received_by_seller"
	ShippedToCustomer   = "shipped_to_customer"
	ShippedToSeller     = "shipped_to_seller"
	ShippedToWarehouse  = "shipped_to_warehouse"
	Sold                = "sold"
	TimeOutExpired      = "time_out_expired"
	TimeOutShipment     = "time_out_shipment"
	Vacation            = "vacation"
	WarehouseRejected   = "warehouse_rejected"
)

// GetState get current state from
func (l Listing) GetState() string {
	return l.State
}

// SetState set state to Stater, just set, won't save it into database
func (l *Listing) SetState(name string) {
	l.State = name
}

// SetStateByOrderState is used in the listing_state handler to set the appropriate state in response to it's orders state.
func (l *Listing) SetStateByOrderState(db *gorm.DB, orderNumber string, orderState string) error {
	lsm := initStates()
	triggerEventMap := map[string]string{
		"error":                         "charge_invalid",
		"delivered_to_customer":         "receive_customer",
		"delivered_to_seller":           "receive_seller",
		"warehouse_accepted":            "authenticate",
		"warehouse_rejected":            "reject",
		"warehouse_shipped_to_customer": "ship_on_to_customer",
		"warehouse_shipped_to_seller":   "ship_back_to_seller",
	}

	if err := db.Preload("Product.Brand").Preload("Product.Subcategory.Category").
		Where("order_number = ?", orderNumber).First(l).Error; err != nil {
		return err

	} else if err = lsm.Trigger(triggerEventMap[orderState], l, db); err != nil {
		return err

	} else if err = db.Save(l).Error; err != nil {
		return err
	}

	return nil
}

// TriggerEvent is used to trigger a state machine event for this entity.
func (l *Listing) TriggerEvent(db *gorm.DB, idString string, event string) (response []byte, err error) {
	var (
		id  uint64
		lsm = initStates()
	)

	if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		panic(err)

	}

	if err = db.Preload("Product.Brand").
		Preload("Product.Subcategory.Category").
		Set("gorm:query_option", "FOR UPDATE").
		First(l, id).Error; err != nil {
		return response, err

	} else if err = lsm.Trigger(event, l, db); err != nil {
		return response, err

	} else if err = db.Save(l).Error; err != nil {
		return response, err
	}

	response, _ = json.Marshal(l)

	return response, err
}

func determineTimeout(days int) time.Time {
	var (
		timeoutDays = days
		timeout     = time.Now().Add(time.Hour * time.Duration(days*24))
		c           = cal.NewCalendar()
	)

	if days <= 0 {
		return time.Now()
	}

	cal.AddUsHolidays(c)

	if timeout.Weekday().String() == "Monday" {
		timeout = timeout.Add(time.Hour * time.Duration(2*24))
	} else if timeout.Weekday().String() == "Sunday" {
		timeout = timeout.Add(time.Hour * time.Duration(3*24))
	}

	for c.IsHoliday(timeout) {
		timeoutDays++
		timeout = time.Now().Add(time.Hour * time.Duration(timeoutDays*24))
	}

	return timeout
}

func deadLine(days int) func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		li.ActionDeadline = determineTimeout(days)
		return nil
	}
}

func decrementNewListingCount() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		if li.Product.TotalNewListings > 0 {
			li.Product.TotalNewListings--
		}
		if li.Product.Brand.TotalNewListings > 0 {
			li.Product.Brand.TotalNewListings--
		}
		if li.Product.Subcategory.TotalNewListings > 0 {
			li.Product.Subcategory.TotalNewListings--
		}
		if li.Product.Subcategory.Category.TotalNewListings > 0 {
			li.Product.Subcategory.Category.TotalNewListings--
		}
		return nil
	}
}

func enterListedChecks() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)

		li.listingProductUpdates(db)

		return nil
	}
}

func exitListedChecks() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		lo := Listing{}

		err := db.Preload("Product.Subcategory.Category").
			Preload("Product.Brand").
			Order("asking_price").
			Where("state = ? AND product_id = ? AND id <> ?", Listed, li.ProductID, li.ID).
			First(&lo).Error

		if err == gorm.ErrRecordNotFound {
			li.Product.LowestListing = 0
			li.Product.SoldOut = true
			lo = *li
			lo.AskingPrice = 0

		} else if err != nil {
			return err

		} else if lo.AskingPrice != li.Product.LowestListing {
			li.Product.LowestListing = lo.AskingPrice
		}

		if err = lo.publishDealsUpdate(); err != nil {
			log.Printf("exitListedChecks:1 error: %v\n", err.Error())
		}

		return nil
	}
}

func incrementNewListingCount() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		li.Product.TotalNewListings++
		li.Product.Brand.TotalNewListings++
		li.Product.Subcategory.TotalNewListings++
		li.Product.Subcategory.Category.TotalNewListings++
		return nil
	}
}

func incrementNewOrderCount() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		li.Product.TotalNewOrders++
		return nil
	}
}

// initStates initializes listingStateMachine with possible states, their enter/exit functions, and transition functions
func initStates() *transition.StateMachine {
	lsm := transition.New(&Listing{})

	lsm.Initial(Deactivated)
	lsm.State(Pending)
	lsm.State(Listed).
		Enter(enterListedChecks()).
		Enter(incrementNewListingCount()).
		Exit(exitListedChecks()).
		Exit(decrementNewListingCount())
	lsm.State(ShippedToWarehouse).
		Enter(publishStateChange(ShippedToWarehouse))
	lsm.State(TimeOutShipment).
		Enter(publishStateChange(TimeOutShipment))
	lsm.State(Held)
	lsm.State(Sold).
		Enter(recordLastSoldAt()).
		Enter(incrementNewOrderCount())
	lsm.State(PendingProduct)
	lsm.State(PendingProductDraft)
	lsm.State(Authenticated)
	lsm.State(AppRejected)
	lsm.State(WarehouseRejected)
	lsm.State(TimeOutExpired)
	lsm.State(ShippedToSeller)
	lsm.State(ShippedToCustomer)
	lsm.State(ReceivedByCustomer)
	lsm.State(ReceivedBySeller)
	lsm.State(Vacation)

	lsm.Event("list").To(Listed).From(Deactivated, TimeOutShipment, TimeOutExpired, Vacation).
		After(deadLine(90)).
		After(notifyBuyers())

	lsm.Event("relist").To(Listed).From(TimeOutShipment, TimeOutExpired).
		After(deadLine(90)).
		After(notifyBuyers())

	lsm.Event("time_out_expire").To(TimeOutExpired).From(Listed).
		After(sendListingUpdateEmail()).
		After(pushNotification("Your listing has timed out, if you still have the item please re-list it."))

	lsm.Event("hold").To(Held).From(Listed)

	lsm.Event("release_hold").To(Listed).From(Held)

	lsm.Event("purchase").To(Sold).From(Held).
		After(setOrderNumber()).
		After(deadLine(2)).
		After(pushNotification("Your listing has been sold.")).
		After(recordLastSoldAt()).
		After(incrementNewOrderCount())

	lsm.Event("charge_failed").To(Listed).From(Sold).
		After(publishStateChange("charge_failed")).
		After(removeOrderNumber())

	lsm.Event("charge_invalid").To(Listed).From(Sold, ShippedToWarehouse).
		After(removeOrderNumber()).
		After(pushNotification("The order for your listing has been cancelled."))

	lsm.Event("failed_to_ship").To(TimeOutShipment).From(Sold, ShippedToWarehouse).
		After(publishPointChange(-10)).
		After(pushNotification("Your item was not shipped in time and has been cancelled."))

	lsm.Event("ship_to_warehouse").To(ShippedToWarehouse).From(Sold)

	lsm.Event("ship_back_to_seller").To(ShippedToSeller).From(WarehouseRejected)

	lsm.Event("receive_seller").To(ReceivedBySeller).From(ShippedToSeller)

	lsm.Event("authenticate").To(Authenticated).From(ShippedToWarehouse).
		After(sendListingUpdateEmail()).
		After(publishPointChange(2)).
		After(pushNotification("Your item has been authenticated by our warehouse and shipped to the buyer."))

	lsm.Event("ship_on_to_customer").To(ShippedToCustomer).From(Authenticated)

	lsm.Event("receive_customer").To(ReceivedByCustomer).From(ShippedToCustomer)

	lsm.Event("reject").To(WarehouseRejected).From(ShippedToWarehouse).
		After(publishPointChange(-10)).
		After(pushNotification("Your item has been rejected by our warehouse, it is being returned to you."))

	lsm.Event("deactivate").To(Deactivated).From(Listed, TimeOutShipment, TimeOutExpired)

	lsm.Event("draft").To(PendingProductDraft).From(PendingProduct)

	lsm.Event("list_pending").To(PendingProduct).From(PendingProductDraft)

	lsm.Event("approve").To(Listed).From(PendingProduct, Pending).
		After(deadLine(90)).
		After(notifyBuyers())

	lsm.Event("approve_draft").To(Deactivated).From(PendingProductDraft)

	lsm.Event("app_reject").To(AppRejected).From(Pending)

	lsm.Event("reapply").To(Pending).From(AppRejected)

	lsm.Event("vacation").To(Vacation).From(Listed)

	return lsm
}

func notifyBuyers() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		var (
			ns   []schema.Notifee
			dv   driver.Value
			nout []byte
			err  error

			li       = l.(*Listing)
			s        = li.Size
			toNotify = li.Product.ToNotify
		)

		dv, err = toNotify.Value()
		if err != nil {
			return err
		} else if dv == nil {
			return nil
		}

		err = json.Unmarshal(dv.([]byte), &ns)
		if err != nil {
			return err
		}

		for i := 0; i < len(ns); i++ {
			if ns[i].Size == s {
				err = li.publishPushNotification("There is a new listing for a product you're interested in.", true, ns[i].UserID)
				if err != nil {
					log.Printf("Error: %v", err)
				}

				ns[i] = ns[len(ns)-1]
				ns = ns[:len(ns)-1]
			}
		}

		nout, err = json.Marshal(ns)
		li.Product.ToNotify.Scan(nout)

		return err
	}
}

func (l *Listing) preloadStateLog(db *gorm.DB) {
	scl := transition.GetStateChangeLogs(l, db)
	if scl == nil {
		scl = []transition.StateChangeLog{}
	}

	l.StateChangeLogs = scl
}

func publishStateChange(state string) func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)

		if err := li.publishStateChange(li.OrderNumber, state); err != nil {
			panic("state sns error: " + err.Error())
		}

		return nil
	}
}

func pushNotification(message string) func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)

		if err := li.publishPushNotification(message, false, ""); err != nil {
			log.Println("sns error: " + err.Error())
		}

		return nil
	}
}

func publishPointChange(points int) func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		err := li.publishPointChange(points)
		return err
	}
}

func recordLastSoldAt() func(li interface{}, db *gorm.DB) error {
	return func(li interface{}, db *gorm.DB) error {
		l := li.(*Listing)
		l.Product.LastSoldAt = l.AskingPrice
		return nil
	}
}

func removeOrderNumber() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		li.OrderNumber = ""
		return nil
	}
}

func sendListingUpdateEmail() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) (err error) {
		//TODO: Have all the different listing update email HTML, have the state transition send in which to use
		//TODO: Need the HTML for emails

		var (
			email schema.PublishEmailRequestInput
			body  string

			li = l.(*Listing)
			// price = float64(li.AskingPrice)
		)

		email.SettingsType = "listing"
		email.EmailUserID = li.UserID

		photos, _ := li.Product.Photos.Value()
		photosByte := photos.([]byte)
		var photoURLs []string
		if err = json.Unmarshal(photosByte, &photoURLs); err != nil {
			return err
		}

		if li.Product.SKU == "" {
			li.Product.SKU = "N/A"
		}

		switch li.State {
		case "time_out_expired":
			body = fmt.Sprintf(listingExpired, photoURLs[0], li.Product.Name)
			email.EmailSubject = fmt.Sprintf("Your listing for %v has expired", li.Product.Name)

		case "authenticated":
			body = fmt.Sprintf(listingAuthenticated,
				li.OrderNumber,
				li.Product.Name,
				li.AskingPrice,
				photoURLs[0],
				li.Product.Name,
				li.Size,
				li.Product.SKU,
				li.AskingPrice)
			email.EmailSubject = "Your product has passed authentication with our warehouse techs"

		}

		email.EmailHTMLBody = body

		err = li.publishListingUpdateEmailRequest(email)
		return err
	}
}

func setOrderNumber() func(l interface{}, db *gorm.DB) error {
	return func(l interface{}, db *gorm.DB) error {
		li := l.(*Listing)
		li.setRandomOrderNumber(db)
		return nil
	}
}
