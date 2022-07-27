package category

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// All returns all Category records from the database or cache
func (c *Category) All() ([]byte, error) {
	response, err := schema.RetrieveStringAndReadThrough(schema.RetrieveStringAndReadThroughInput{
		RetrievalFunc:   (*schema.ElastiCache).GetCategories,
		ReadThroughFunc: AllCategoriesCacheReadThrough,
		QueueMessage:    "categories",
	})
	return []byte(response), err
}

// AllCategoriesCacheReadThrough retrieves the list of all Category records from the database,
// puts them in the cache, and returns them.
func AllCategoriesCacheReadThrough() (string, error) {
	var (
		cs  []schema.Category
		err error

		db = schema.ConnectDB()
		ec = schema.NewElastiCache(false)
	)
	defer db.Close()
	defer ec.Close()

	db.Order("position").Preload("Subcategories").Find(&cs)
	jsonb, _ := json.Marshal(&cs)
	response := string(jsonb)

	if err = ec.PutCategories(response); err != nil {
		log.Printf("ElastiCache.PutCategories error: %v", err.Error())
	}

	return response, nil
}

// Create creates a Category record in the database
func (c *Category) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, c); err != nil {
		return nil, err
	}

	if db.NewRecord(c) {
		if err := db.Create(c).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("a category with id=%v already exists", c.ID)
	}

	db.Preload("Subcategories").Find(c)

	jsonb, _ = json.Marshal(c)

	return jsonb, nil
}

// Destroy deletes a Category record from the database
func (c *Category) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var (
		jsonb []byte
		id    uint64
		err   error
		sc    schema.Subcategory
	)

	id, err = strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(c, id)
	if !db.NewRecord(c) {
		db.Where("id IN (?)", c.Subcategories).Delete(&sc)
		db.Delete(c)
	}

	jsonb, _ = json.Marshal(c)

	return jsonb, nil
}

// Find finds a Category record by id
func (c *Category) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("Subcategories").First(c, id)
	jsonb, _ = json.Marshal(c)

	return jsonb, nil
}

// Update updates a Category record with the attributes in the given byte array
func (c *Category) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, c); err != nil {
		return nil, err
	}
	db.First(c)
	if err := json.Unmarshal(jsonb, c); err != nil {
		return nil, err
	}

	if err := db.Save(c).Error; err != nil {
		return nil, err
	}
	db.Preload("Subcategories").Find(c)
	jsonb, _ = json.Marshal(c)

	return jsonb, nil
}
