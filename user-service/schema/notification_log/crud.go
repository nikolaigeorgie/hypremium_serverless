package notification_log

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jinzhu/gorm"
)

// All gets all records of this type
func (nl *NotificationLog) All(db *gorm.DB) []byte {
	var nls []NotificationLog
	var jsonb []byte

	db.Find(&nls)
	jsonb, _ = json.Marshal(&nls)

	return jsonb
}

// Create is used to create a NotificationLog record in the database
func (nl *NotificationLog) Create(db *gorm.DB) error {
	if db.NewRecord(nl) {
		if err := db.Create(nl).Error; err != nil {
			return err
		}
	} else {
		return fmt.Errorf("an notification log with id=%v already exists", nl.ID)
	}
	return nil
}

// Destroy deletes a record from the database
func (nl *NotificationLog) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(nl, id)
	if !db.NewRecord(nl) {
		db.Delete(nl)
	}
	jsonb, _ = json.Marshal(nl)

	return jsonb, nil
}

// Find finds a record by id
func (nl *NotificationLog) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(nl, id)
	jsonb, _ = json.Marshal(nl)

	return jsonb, nil
}

// Update uses inputted byte
func (nl *NotificationLog) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error
	if err = json.Unmarshal(jsonb, nl); err != nil {
		return nil, err

	} else if err = db.First(nl).Error; err != nil {
		return nil, err

	} else if err = json.Unmarshal(jsonb, nl); err != nil {
		return nil, err

	} else if err = db.Save(nl).Error; err != nil {
		return nil, err
	}

	jsonb, _ = json.Marshal(nl)
	return jsonb, nil
}
