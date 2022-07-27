package inbound_shipment

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	shippo "github.com/coldbrewcloud/go-shippo"
	"github.com/coldbrewcloud/go-shippo/models"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres" // this blank import is required to use gorm with postgres
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// InboundShipment is remade in the entity specific schema in order to add methods
type InboundShipment struct {
	schema.InboundShipment
}

//CreateShipment creates the Shippo shipping label for the shipment from the seller to the warehouse
func (i *InboundShipment) CreateShipment(db *gorm.DB, iid uint) error {
	c := shippo.NewClientWithVersion(schema.GetSecret("SHIPPO_API_KEY"), shippo.APIVersion20170329)

	db.Preload("Address").First(i, iid)

	addressFromInput := &models.AddressInput{
		Name:     i.Address.Addressee,
		Street1:  i.Address.StreetAddress,
		Street2:  i.Address.SecondaryAddress,
		City:     i.Address.City,
		State:    i.Address.State,
		Zip:      i.Address.Zip,
		Country:  i.Address.Country,
		Phone:    i.Address.PhoneNumber,
		Email:    i.Address.Email,
		Validate: true,
	}

	addressFrom, err := c.CreateAddress(addressFromInput)
	if err != nil {
		log.Printf("Create Address From error:" + err.Error())

		return err
	}

	addressToInput := &models.AddressInput{
		Name:     "H. SHIPPING DEPT",
		Street1:  "1800 Vine St",
		Street2:  "Suite 315",
		City:     "Los Angeles",
		State:    "CA",
		Zip:      "90028",
		Country:  "US",
		Phone:    "(888) 870-2242",
		Email:    "support@hypremium.com",
		Validate: true,
	}
	addressTo, err := c.CreateAddress(addressToInput)
	if err != nil {
		log.Println("create address to error: " + err.Error())

		return err
	}

	parcelInput := &models.ParcelInput{
		Length:       fmt.Sprintf("%v", i.Length),
		Width:        fmt.Sprintf("%v", i.Width),
		Height:       fmt.Sprintf("%v", i.Height),
		DistanceUnit: models.DistanceUnitInch,
		Weight:       fmt.Sprintf("%v", i.Weight),
		MassUnit:     models.MassUnitPound,
	}

	parcel, err := c.CreateParcel(parcelInput)
	if err != nil {
		log.Println("parcel creation error: " + err.Error())

		return err
	}

	shipmentBilling := &models.ShipmentBilling{
		Type:    "RECIPIENT",
		Account: "440Y72",
		Zip:     "90670",
		Country: "USA",
	}

	shipmentExtras := &models.ShipmentExtra{
		Reference1: fmt.Sprintf("Order Number: %v", i.OrderNumber),
		Billing:    shipmentBilling,
	}

	shipmentInput := &models.ShipmentInput{
		AddressFrom: addressFrom.ObjectID,
		AddressTo:   addressTo.ObjectID,
		Parcels:     []string{parcel.ObjectID},
		Async:       false,
		Extra:       shipmentExtras,
	}

	shipment, err := c.CreateShipment(shipmentInput)
	if err != nil {
		log.Println("create shipment error: " + err.Error())

		return err
	}

	var finalRate *models.Rate
	for _, r := range shipment.Rates {
		if r.ServiceLevel.Token == "ups_ground" {
			finalRate = r
		}
	}

	if finalRate == nil {
		finalRate = shipment.Rates[0]
	}

	if finalRate.Provider != "UPS" {
		jsonb, _ := json.Marshal(shipment)
		log.Printf("Non UPS Shipment: %v", string(jsonb))
	}

	transactionInput := &models.TransactionInput{
		Rate:          finalRate.ObjectID,
		LabelFileType: models.LabelFileTypePNG,
		Async:         false,
	}

	transaction, err := c.PurchaseShippingLabel(transactionInput)
	if err != nil {
		log.Println("purchase shipping label error: " + err.Error())

		return err
	}

	i.ShippoStatus = transaction.Status
	i.ShippoTransactionID = transaction.ObjectID
	i.ShippingCost, _ = strconv.ParseFloat(transaction.TransactionInput.Rate, 32)
	i.TrackingNumber = transaction.TrackingNumber
	i.TrackingURLProvider = transaction.TrackingURLProvider
	i.LabelURL = transaction.LabelURL

	if err == nil {
		if err := db.Save(i).Error; err != nil {
			return err
		}
		if _, err = EmailShippingLabel(db, i.OrderNumber); err != nil {
			return err
		}

	}

	return err
}

//ByOrderNumber returns the corresponding InboundShipment based on the provided order number
func (i *InboundShipment) ByOrderNumber(db *gorm.DB, numString string) ([]byte, error) {
	var (
		err   error
		jsonb []byte
	)

	if err = db.Where("order_number = ?", numString).First(&i).Error; err != nil {
		return nil, err
	}

	jsonb, _ = json.Marshal(i)

	return jsonb, nil
}

// EmailShippingLabel sends the newly created shipping label to the provided seller's email address
func EmailShippingLabel(db *gorm.DB, numberString string) ([]byte, error) {
	type Product struct {
		Name   string   `json:"name"`
		Photos []string `json:"photos"`
		SKU    string   `json:"sku"`
	}
	type Listing struct {
		Product Product `json:"product"`
		UserID  string  `json:"user_id"`
		Size    string  `json:"size"`
	}

	var (
		o     schema.Order
		li    Listing
		email schema.PublishOrderUpdateEmailRequestInput
	)

	if err := db.Preload("InboundShipment.Address").Where("order_number = ?", numberString).First(&o).Error; err != nil {
		return nil, err
	}

	listing, _ := o.Listing.Value()

	if err := json.Unmarshal(listing.([]byte), &li); err != nil {
		return nil, err
	}

	if li.Product.SKU == "" {
		li.Product.SKU = "N/A"
	}

	body := fmt.Sprintf(listingSold, o.OrderNumber, li.Product.Name, o.InboundShipment.Address.Addressee, o.InboundShipment.Address.StreetAddress, o.InboundShipment.Address.City, o.InboundShipment.Address.State, o.InboundShipment.Address.Zip, o.ChargeAmount/100, o.InboundShipment.LabelURL, li.Product.Photos[0], li.Product.Name, li.Size, li.Product.SKU, o.ChargeAmount/100)

	var Subject = fmt.Sprintf("Hypremium Your %v has sold #%v", li.Product.Name, o.OrderNumber)

	email.EmailUserID = li.UserID
	email.EmailHTMLBody = body
	email.EmailSubject = Subject
	email.SettingsType = "listing"

	schema.PublishOrderUpdateEmailRequest(email)

	json, _ := json.Marshal(o)

	return json, nil
}
