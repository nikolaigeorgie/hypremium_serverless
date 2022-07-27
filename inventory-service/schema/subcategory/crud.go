package subcategory

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jinzhu/gorm"
)

// All returns all Subcategory records from the database
func (s *Subcategory) All(db *gorm.DB) []byte {
	var ss []Subcategory
	var jsonb []byte

	db.Preload("Category").Find(&ss)
	jsonb, _ = json.Marshal(&ss)

	return jsonb
}

// Create creates a Subcategory record in the database
func (s *Subcategory) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, s); err != nil {
		return nil, err
	}

	if db.NewRecord(s) {
		if err := db.Create(s).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("the subcategory with id=%v already exists", s.ID)
	}

	db.Preload("Category").Find(s)
	jsonb, _ = json.Marshal(s)

	return jsonb, nil
}

// Destroy deletes a Subcategory record from the database
func (s *Subcategory) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(s, id)
	if !db.NewRecord(s) {
		db.Delete(s)
	}

	jsonb, _ = json.Marshal(s)

	return jsonb, nil
}

// Find finds a Subcategory record by id
func (s *Subcategory) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("Category").First(s, id)
	jsonb, _ = json.Marshal(s)

	return jsonb, nil
}

// Update updates a Subcategory record with the attributes in the given byte array
func (s *Subcategory) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, s); err != nil {
		return nil, err
	}
	db.First(s)
	if err := json.Unmarshal(jsonb, s); err != nil {
		return nil, err
	}

	if err := db.Save(s).Error; err != nil {
		return nil, err
	}
	db.Preload("Category").Find(s)
	jsonb, _ = json.Marshal(s)

	return jsonb, nil
}
