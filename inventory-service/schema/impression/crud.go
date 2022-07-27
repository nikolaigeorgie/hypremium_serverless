package impression

import (
	"encoding/json"
	"log"
	"strconv"

	"github.com/jinzhu/gorm"
)

// All returns all Impression records from the database
func (i *Impression) All(db *gorm.DB) []byte {
	var is []Impression
	var jsonb []byte

	db.Preload("Product").Preload("Brand").Preload("Subcategory").Preload("Category").Find(&is)

	jsonb, _ = json.Marshal(&is)

	return jsonb
}

// Create creates an Impression record in the database
func (i *Impression) Create(db *gorm.DB) {
	if db.NewRecord(i) {
		if err := db.Create(i).Error; err != nil {
			panic(err.Error())
		}
	} else {
		log.Printf("the impression with id=%v already exists", i.ID)
	}
}

// Destroy deletes an Impression record from the database
func (i *Impression) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(i, id)
	if !db.NewRecord(i) {
		db.Delete(i)
	}
	jsonb, _ = json.Marshal(i)

	return jsonb, nil
}
