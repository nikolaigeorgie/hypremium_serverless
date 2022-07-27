package order

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// All gets all records of this type
func (o *Order) All(db *gorm.DB) []byte {
	var os []Order
	db.Preload("OutboundShipment").Preload("InboundShipment").Find(&os)

	jsonb, _ := json.Marshal(&os)
	return jsonb
}

// Create is responsible for triggering the createCharge function and upon a successful reponse from Stripe, will create an Order entry in the database
func (o *Order) Create(db *gorm.DB, jsonb []byte, listing []byte, sizeInfo []byte) ([]byte, error) {
	var l map[string]interface{}

	if err := json.Unmarshal(jsonb, &o); err != nil {
		return nil, err
	}

	o.SetState("order_submitted")
	o.Listing.Scan(listing)

	if db.NewRecord(o) {
		if err := db.Create(o).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("the order with order_number=%v already exists", o.OrderNumber)
	}

	tsVector := o.OrderNumber + " " + o.UserID
	db.Model(&o).Update("search_vector", tsVector)

	if err := o.CreateShipments(db, jsonb, sizeInfo); err != nil {
		return nil, err
	}

	if o.FromOffer {
		if err := db.Preload("OutboundShipment.Address").First(o).Error; err != nil {
			log.Println("push notification sns error: " + err.Error())

		} else if err := o.publishPushNotification(db, "Your offer has been accepted, and an order has been placed."); err != nil {
			log.Println("push notification sns error: " + err.Error())
		}
	}

	if err := json.Unmarshal(listing, &l); err != nil {
		return nil, err
	} else if err := o.publishPurchasePrice(uint(l["product_id"].(float64))); err != nil {
		log.Printf("order.create:1 error: %v\n", err.Error())
	}

	o.EmailOrderConfirmation(db, o.OrderNumber)

	jsonb, _ = json.Marshal(o)
	return jsonb, nil
}

// Destroy deletes a record from the database
func (o *Order) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var (
		os = &schema.OutboundShipment{}
		is = &schema.InboundShipment{}
	)

	if id, err := strconv.ParseUint(idString, 10, 32); err == nil {
		db.Preload("OutboundShipment.Address").Preload("InboundShipment.Address").First(o, id) // NOTE: deprecated

	} else {
		db.Preload("OutboundShipment.Address").Preload("InboundShipment.Address").Where("order_number = ?", idString).First(o)
	}

	if !db.NewRecord(o) {
		db.First(is, o.InboundShipment.ID)
		if !db.NewRecord(is) {
			db.Delete(is)
		}

		db.First(os, o.OutboundShipment.ID)
		if !db.NewRecord(os) {
			db.Delete(os)
		}

		db.Delete(o)
	}

	jsonb, _ := json.Marshal(o)
	return jsonb, nil
}

// Find finds a record by id
func (o *Order) Find(db *gorm.DB, idString string) ([]byte, error) {
	if id, err := strconv.ParseUint(idString, 10, 32); err == nil && id != 0 {
		if err = db.Preload("OutboundShipment.Address").Preload("InboundShipment.Address").First(o, id).Error; err != nil { // NOTE: deprecated
			return nil, err
		}
	} else if err := db.Preload("OutboundShipment.Address").Preload("InboundShipment.Address").Where("order_number = ?", idString).First(o).Error; err != nil {
		return nil, err
	}

	jsonb, _ := json.Marshal(o)
	return jsonb, nil
}

// Update uses inputted byte
func (o *Order) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error

	if err = json.Unmarshal(jsonb, o); err != nil {
		return nil, err
	}
	fields := []string{"state"}
	jsonb, err = schema.PreventChanges(jsonb, fields)
	if err != nil {
		return nil, err
	}

	if err = db.First(o).Error; err != nil {
		return nil, err

	} else if err = json.Unmarshal(jsonb, o); err != nil {
		return nil, err

	} else if err = db.Save(o).Error; err != nil {
		return nil, err
	}

	err = db.Preload("OutboundShipment").Preload("InboundShipment").First(o).Error
	jsonb, _ = json.Marshal(o)
	return jsonb, err
}
