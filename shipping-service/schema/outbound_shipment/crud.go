package outbound_shipment

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/asaskevich/govalidator"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// All gets all records of this type
func (os *OutboundShipment) All(db *gorm.DB) []byte {
	var oss []OutboundShipment
	var jsonb []byte

	db.Preload("Order").Preload("Address").Find(&oss)

	jsonb, _ = json.Marshal(&oss)

	return jsonb
}

// Create is used to create a record in the database
func (os *OutboundShipment) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, os); err != nil {
		return nil, err
	}

	// NOTE: deprecated OrderID
	if os.OrderID == 0 {
		o := &schema.Order{}
		db.Table("orders").Where("order_number = ?", os.OrderNumber).First(o)
		os.OrderID = o.ID
	} else if os.OrderNumber == "" {
		o := schema.Order{}
		db.Table("orders").First(o, os.OrderID)
		os.OrderNumber = o.OrderNumber
	}

	_, err := govalidator.ValidateStruct(os)
	if err != nil {
		return nil, err
	}

	if db.NewRecord(os) {
		if err := db.Create(os).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("an outbound shipment with order_number=%v already exists", os.OrderNumber)
	}

	db.Preload("Order").Preload("Address").Find(os)
	jsonb, _ = json.Marshal(os)

	return jsonb, nil
}

// Destroy deletes a record from the database
func (os *OutboundShipment) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(os, id)
	if !db.NewRecord(os) {
		os.OrderID = 0
		db.Delete(os)
	}
	jsonb, _ = json.Marshal(os)

	return jsonb, nil
}

// Find finds a record by id
func (os *OutboundShipment) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("Order").Preload("Address").First(&os, id)
	jsonb, _ = json.Marshal(os)

	return jsonb, nil
}

// Update uses inputted byte
func (os *OutboundShipment) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, os); err != nil {
		return nil, err
	}
	db.First(os)
	if err := json.Unmarshal(jsonb, os); err != nil {
		return nil, err
	}

	_, err := govalidator.ValidateStruct(os)
	if err != nil {
		return nil, err
	}

	if err := db.Save(os).Error; err != nil {
		return nil, err
	}

	db.Preload("Order").Preload("Address").Find(os)
	jsonb, _ = json.Marshal(os)

	return jsonb, nil
}
