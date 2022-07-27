package product

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"

	"github.com/jinzhu/gorm"
)

// All returns all Product records from the database, ordered by "sold_out"
func (p *Product) All(db *gorm.DB, offset, limit int) []byte {
	var ps []Product
	var jsonb []byte

	preDB := db.Preload("Brand").Preload("Subcategory.Category").Order("sold_out")

	paginator := &schema.Paginator{DB: preDB, Offset: offset, Limit: limit}
	results := paginator.Query(&ps)

	jsonb, _ = json.Marshal(results)

	return jsonb
}

// Create creates a Product record in the database
func (p *Product) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, p); err != nil {
		return nil, err
	}

	p.SetState("pending")

	if db.NewRecord(p) {
		if err := db.Create(p).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("the product with id=%v already exists", p.ID)
	}

	db.Preload("Listings").Preload("Brand").Preload("Subcategory.Category").Find(p)

	title := strings.Replace(p.Name, "®", "", -1)
	title = strings.Replace(title, "/", " ", -1)
	title = strings.Replace(title, "'", " ", -1)
	tsVector := strings.ToLower(title) + " " + strings.ToLower(p.Brand.Name) + " " + strings.ToLower(p.Subcategory.Name) + " " + strings.ToLower(p.Subcategory.Category.Name) + " " + strings.ToLower(p.SKU)

	p.SearchVector = tsVector
	p.Handle = schema.GenerateHandle(p.Brand.Name + " " + p.Name + " " + p.Color)
	if err := db.Save(p).Error; err != nil {
		return nil, err
	}

	jsonb, _ = json.Marshal(p)

	return jsonb, nil
}

// Destroy deletes a Product record from the database
func (p *Product) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var (
		jsonb []byte
		id    uint64
		err   error
	)

	id, err = strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	if err := db.Preload("Listings").First(p, id).Error; err != nil {
		return nil, err
	}

	if !db.NewRecord(p) && p.Listings != nil && len(p.Listings) <= 0 {
		if err := db.Delete(p).Error; err != nil {
			return nil, err
		}
	}

	jsonb, _ = json.Marshal(p)
	return jsonb, nil
}

// Find finds a Product record by id
func (p *Product) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte

	db.Preload("Brand").Preload("Subcategory.Category").Where("id = ?", idString).First(&p)
	jsonb, _ = json.Marshal(p)

	return jsonb, nil
}

// Update updates a Product record with the attributes in the given byte array
func (p *Product) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error

	if err = json.Unmarshal(jsonb, p); err != nil {
		return nil, err
	}

	fields := []string{"state"}
	jsonb, err = schema.PreventChanges(jsonb, fields)
	if err != nil {
		return nil, err
	}

	db.First(p)
	if err = json.Unmarshal(jsonb, p); err != nil {
		return nil, err
	}

	if err = db.Save(p).Error; err != nil {
		return nil, err
	}

	db.Preload("Listings").Preload("Brand").Preload("Subcategory.Category").First(p)
	jsonb, _ = json.Marshal(p)

	return jsonb, nil
}
