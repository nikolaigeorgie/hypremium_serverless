package transaction_log

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jinzhu/gorm"
)

// All gets all records of this type
func (tl *TransactionLog) All(db *gorm.DB) []byte {
	var tls []TransactionLog
	var jsonb []byte

	db.Find(&tls)
	jsonb, _ = json.Marshal(&tls)

	return jsonb
}

// Create is used to create a TransactionLog record in the database
func (tl *TransactionLog) Create(db *gorm.DB) error {
	if !db.NewRecord(tl) {
		return fmt.Errorf("a transaction log with id=%v already exists", tl.ID)
	}
	err := db.Create(tl).Error
	return err
}

// Destroy deletes a record from the database
func (tl *TransactionLog) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	if err := db.First(tl, id).Error; err != nil {
		return nil, err
	}

	if !db.NewRecord(tl) {
		if err := db.Delete(tl).Error; err != nil {
			return nil, err
		}
	}
	jsonb, _ = json.Marshal(tl)

	return jsonb, nil
}

// Find finds a record by id
func (tl *TransactionLog) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	if err := db.First(tl, id).Error; err != nil {
		return nil, err
	}
	jsonb, _ = json.Marshal(tl)

	return jsonb, nil
}
