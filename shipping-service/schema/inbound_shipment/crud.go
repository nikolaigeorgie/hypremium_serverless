package inbound_shipment

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/asaskevich/govalidator"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// All gets all records of this type
func (is *InboundShipment) All(db *gorm.DB) []byte {
	var iss []InboundShipment
	var jsonb []byte

	db.Preload("Order").Preload("Address").Find(&iss)

	jsonb, _ = json.Marshal(&iss)

	return jsonb
}

// Create is used to create a record in the database
func (is *InboundShipment) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, is); err != nil {
		return nil, err
	}

	if is.OrderID == 0 {
		o := &schema.Order{}
		db.Table("orders").Where("order_number = ?", is.OrderNumber).First(o)
		is.OrderID = o.ID
	} else if is.OrderNumber == "" {
		o := schema.Order{}
		db.Table("orders").First(o, is.OrderID)
		is.OrderNumber = o.OrderNumber
	}

	if db.NewRecord(is) {
		if err := db.Create(is).Error; err != nil {
			return nil, err
		}

		if err := is.CreateShipment(db, is.ID); err != nil {
			log.Printf("inboundshipment create:1 error: %v\n", err.Error())
		}

		if err := db.Save(is).Error; err != nil {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("an inbound shipment with order_number=%v already exists", is.OrderNumber)
	}

	db.Preload("Order").Preload("Address").Find(is)
	jsonb, _ = json.Marshal(is)

	return jsonb, nil
}

// Destroy deletes a record from the database
func (is *InboundShipment) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(is, id)
	if !db.NewRecord(is) {
		is.OrderID = 0
		db.Delete(is)
	}
	jsonb, _ = json.Marshal(is)

	return jsonb, nil
}

// Find finds a record by id
func (is *InboundShipment) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("Order").Preload("Address").First(is, id)
	jsonb, _ = json.Marshal(is)

	return jsonb, nil
}

// Update uses inputted byte
func (is *InboundShipment) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, is); err != nil {
		return nil, err
	}
	db.First(is)
	if err := json.Unmarshal(jsonb, is); err != nil {
		return nil, err
	}

	_, err := govalidator.ValidateStruct(is)
	if err != nil {
		return nil, err
	}

	if err := db.Save(is).Error; err != nil {
		return nil, err
	}

	db.Preload("Order").Preload("Address").Find(is)
	jsonb, _ = json.Marshal(is)

	return jsonb, nil
}
