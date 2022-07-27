package feature

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// All returns all Feature records from the database or cache
func (f *Feature) All() ([]byte, error) {
	response, err := schema.RetrieveStringAndReadThrough(schema.RetrieveStringAndReadThroughInput{
		RetrievalFunc:   (*schema.ElastiCache).GetFeatures,
		ReadThroughFunc: AllFeaturesCacheReadThrough,
		QueueMessage:    "features",
	})
	return []byte(response), err
}

// AllFeaturesCacheReadThrough retrieves the list of all Feature records from the database,
// puts them in the cache, and returns them.
func AllFeaturesCacheReadThrough() (response string, err error) {
	var (
		fs []schema.Feature

		db = schema.ConnectDB()
		ec = schema.NewElastiCache(false)
	)
	defer db.Close()
	defer ec.Close()

	if err = db.Preload("Subcategory.Category").Order("position").Find(&fs).Error; err != nil {
		return response, err
	}
	jsonb, _ := json.Marshal(&fs)
	response = string(jsonb)

	if err = ec.PutFeatures(response); err != nil {
		log.Printf("ElastiCache.PutFeatures error: %v", err.Error())
	}

	return response, nil
}

// Create creates a Feature record in the database
func (f *Feature) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, f); err != nil {
		return nil, err

	} else if !db.NewRecord(f) {
		return nil, fmt.Errorf("a release with id=%v already exists", f.ID)
	}

	err := db.Create(f).Error
	jsonb, _ = json.Marshal(f)
	return jsonb, err
}

// Destroy deletes a Feature record from the database
func (f *Feature) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	if id, err := strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(f, id).Error; err != nil {
		return nil, err

	} else if !db.NewRecord(f) {
		db.Delete(f)
	}

	jsonb, _ := json.Marshal(f)
	return jsonb, nil
}

// Find finds a Feature record by id
func (f *Feature) Find(db *gorm.DB, idString string) ([]byte, error) {
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	err = db.Preload("Subcategory.Category").First(f, id).Error
	jsonb, _ := json.Marshal(f)
	return jsonb, err
}

// Update updates a Feature record with the attributes in the given byte array
func (f *Feature) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, f); err != nil {
		return nil, err

	} else if err = db.First(f).Error; err != nil {
		return nil, err

	} else if err = json.Unmarshal(jsonb, f); err != nil {
		return nil, err
	}

	err := db.Save(f).Error
	jsonb, _ = json.Marshal(f)
	return jsonb, err
}
