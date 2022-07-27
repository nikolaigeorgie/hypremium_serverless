package brand

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// All returns all Brand records from the database or cache, ordered by position
func (b *Brand) All() ([]byte, error) {
	response, err := schema.RetrieveStringAndReadThrough(schema.RetrieveStringAndReadThroughInput{
		RetrievalFunc:   (*schema.ElastiCache).GetBrands,
		ReadThroughFunc: AllBrandsCacheReadThrough,
		QueueMessage:    "brands",
	})
	return []byte(response), err
}

// AllBrandsCacheReadThrough retrieves the list of all Brand records from the database (ordered by position),
// puts them in the cache, and returns them.
func AllBrandsCacheReadThrough() (string, error) {
	var (
		bs  []schema.Brand
		err error

		db = schema.ConnectDB()
		ec = schema.NewElastiCache(false)
	)
	defer db.Close()
	defer ec.Close()

	db.Order("position").Find(&bs)
	jsonb, _ := json.Marshal(&bs)
	response := string(jsonb)

	if err = ec.PutBrands(response); err != nil {
		log.Printf("ElastiCache.PutBrands error: %v", err.Error())
	}

	return response, nil
}

// Create creates a Brand record in the database
func (b *Brand) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, b); err != nil {
		return nil, err
	}

	if db.NewRecord(b) {
		if err := db.Create(b).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("a brand with id=%v already exists", b.ID)
	}

	db.Preload("Products").Find(b)

	jsonb, _ = json.Marshal(b)

	return jsonb, nil
}

// Destroy deletes a Brand record from the database
func (b *Brand) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var (
		jsonb []byte
		id    uint64
		err   error
		p     schema.Product
	)

	id, err = strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(b, id)
	if !db.NewRecord(b) {
		db.Where("id IN (?)", b.Products).Delete(&p)
		db.Delete(b)
	}
	jsonb, _ = json.Marshal(b)

	return jsonb, nil
}

// Find finds a Brand record by id
func (b *Brand) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("Products").First(b, id)
	jsonb, _ = json.Marshal(b)

	return jsonb, nil
}

// Update updates a Brand record with the attributes in the given byte array
func (b *Brand) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, b); err != nil {
		return nil, err
	}
	db.First(b)
	if err := json.Unmarshal(jsonb, b); err != nil {
		return nil, err
	}

	if err := db.Save(b).Error; err != nil {
		return nil, err
	}

	db.Preload("Products").Find(b)
	jsonb, _ = json.Marshal(b)

	return jsonb, nil
}
