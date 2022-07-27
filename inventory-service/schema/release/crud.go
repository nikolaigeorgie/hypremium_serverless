package release

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jinzhu/gorm"
)

// All returns all Release records from the database, ordered by ReleaseDate
func (r *Release) All(db *gorm.DB) []byte {
	var rs []Release
	db.Preload("Product.Subcategory.Category").Order("release_date").Find(&rs)
	jsonb, _ := json.Marshal(&rs)
	return jsonb
}

// Create creates a Release record in the database
func (r *Release) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, r); err != nil {
		return nil, err

	} else if !db.NewRecord(r) {
		return nil, fmt.Errorf("a release with id=%v already exists", r.ID)
	}

	err := db.Create(r).Error
	jsonb, _ = json.Marshal(r)
	return jsonb, err
}

// Destroy deletes a Release record from the database
func (r *Release) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	if id, err := strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(r, id).Error; err != nil {
		return nil, err

	} else if !db.NewRecord(r) {
		db.Delete(r)
	}

	jsonb, _ := json.Marshal(r)
	return jsonb, nil
}

// Find finds a Release record by id
func (r *Release) Find(db *gorm.DB, idString string) ([]byte, error) {
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	err = db.Preload("Product.Subcategory.Category").First(r, id).Error
	jsonb, _ := json.Marshal(r)
	return jsonb, err
}

// Update updates a Release record with the attributes in the given byte array
func (r *Release) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, r); err != nil {
		return nil, err

	} else if err = db.First(r).Error; err != nil {
		return nil, err

	} else if err = json.Unmarshal(jsonb, r); err != nil {
		return nil, err
	}

	err := db.Save(r).Error
	jsonb, _ = json.Marshal(r)
	return jsonb, err
}
