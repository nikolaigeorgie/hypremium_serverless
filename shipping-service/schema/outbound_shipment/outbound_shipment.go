package outbound_shipment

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

// OutboundShipment is remade in the entity specific schema in order to add methods
type OutboundShipment struct {
	schema.OutboundShipment
}

// CreateShipment creates the necessary shippo shipment from the seller to the warehouse
func (o *OutboundShipment) CreateShipment(db *gorm.DB, oid uint) error {
	c := shippo.NewClientWithVersion(schema.GetSecret("SHIPPO_API_KEY"), shippo.APIVersion20170329)

	db.Preload("Address").First(o, oid)
	addressFromInput := &models.AddressInput{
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
	addressFrom, err := c.CreateAddress(addressFromInput)
	if err != nil {
		panic(err)
	}

	addressToInput := &models.AddressInput{
		Name:     o.Address.Addressee,
		Street1:  o.Address.StreetAddress,
		Street2:  o.Address.SecondaryAddress,
		City:     o.Address.City,
		State:    o.Address.State,
		Zip:      o.Address.Zip,
		Country:  o.Address.Country,
		Phone:    o.Address.PhoneNumber,
		Email:    o.Address.Email,
		Validate: true,
	}
	addressTo, err := c.CreateAddress(addressToInput)
	if err != nil {
		panic(err)
	}

	parcelInput := &models.ParcelInput{
		Length:       fmt.Sprintf("%v", o.Length),
		Width:        fmt.Sprintf("%v", o.Width),
		Height:       fmt.Sprintf("%v", o.Height),
		DistanceUnit: models.DistanceUnitInch,
		Weight:       fmt.Sprintf("%v", o.Weight),
		MassUnit:     models.MassUnitPound,
	}
	parcel, err := c.CreateParcel(parcelInput)
	if err != nil {
		panic(err)
	}

	shipmentBilling := &models.ShipmentBilling{
		Type:    "SENDER",
		Account: "440Y72",
		Zip:     "90670",
		Country: "USA",
	}

	shipmentExtras := &models.ShipmentExtra{
		Reference1: fmt.Sprintf("Order Number: %v", o.OrderNumber),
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
		panic(err)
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
		panic(err)
	}

	o.ShippoStatus = transaction.Status
	o.ShippoTransactionID = transaction.ObjectID
	o.ShippingCost, _ = strconv.ParseFloat(transaction.TransactionInput.Rate, 32)
	o.TrackingNumber = transaction.TrackingNumber
	o.TrackingURLProvider = transaction.TrackingURLProvider
	o.LabelURL = transaction.LabelURL
	if err == nil {
		if err := db.Save(o).Error; err != nil {
			return err
		}
	}

	return err
}
