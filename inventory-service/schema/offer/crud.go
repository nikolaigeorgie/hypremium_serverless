package offer

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/lib/pq"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// All returns all Offer records from the database
func (o *Offer) All(db *gorm.DB) []byte {
	var os []Offer
	var jsonb []byte

	db.Find(&os)
	hideFieldsMultiple(os)
	jsonb, _ = json.Marshal(&os)

	return jsonb
}

// Create creates a Offer record in the database
func (o *Offer) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error

	highest := Offer{}
	highest.Product = &schema.Product{}

	if err = json.Unmarshal(jsonb, &o); err != nil {
		return nil, err
	}

	o.HiddenUserIDs = pq.StringArray{}

	db.Preload("Product").
		Order("charge_amount desc").
		Where("accepted = ? AND product_id = ? AND size = ?", false, o.ProductID, o.Size).
		First(&highest)

	if db.NewRecord(o) {
		if err = db.Create(o).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("an offer with id=%v already exists", o.ID)
	}

	if o.ChargeAmount > highest.ChargeAmount {
		if highest.ID == 0 {
			if err = db.First(highest.Product, o.ProductID).Error; err != nil {
				log.Printf("Offer.Create:1 error: %v", err)
			}
		} else {
			highest.publishPushNotification("Your offer is no longer the highest, raise your offer to increase your chances of it being accepted.", false, 0)
		}

		o.updateProductHighest(db, highest.Product)
		o.notifySellers(db, highest.Product)
	}

	hideFields(o)
	jsonb, _ = json.Marshal(o)
	return jsonb, nil
}

// Destroy deletes a Offer record from the database
func (o *Offer) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(o, id)
	if !db.NewRecord(o) {
		db.Delete(o)
	}

	hideFields(o)
	jsonb, _ = json.Marshal(o)

	return jsonb, err
}

// Find finds a Offer record by id
func (o *Offer) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(o, id)
	jsonb, _ = json.Marshal(o)

	return jsonb, nil
}

// Update updates a Offer record with the attributes in the given byte array
func (o *Offer) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error
	immutables := []string{
		"id",
		"created_at",
		"updated_at",
		"deleted_at",
		"user_id",
		"accepted",
		"listing",
		"order_number",
	}

	if err = json.Unmarshal(jsonb, o); err != nil {
		return nil, err
	} else if err = db.First(o).Error; err != nil {
		return nil, err
	} else if jsonb, err = schema.PreventChanges(jsonb, immutables); err != nil {
		return nil, err
	} else if err := json.Unmarshal(jsonb, o); err != nil {
		return nil, err
	}

	if err := db.Save(o).Error; err != nil {
		return nil, err
	}

	hideFields(o)
	jsonb, _ = json.Marshal(o)

	return jsonb, nil
}
