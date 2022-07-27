package user_settings

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/asaskevich/govalidator"
	"github.com/jinzhu/gorm"
)

// All gets all records of this type
func (us *UserSettings) All(db *gorm.DB) []byte {
	var uss []UserSettings
	var jsonb []byte

	db.Preload("User").Find(&uss)
	jsonb, _ = json.Marshal(&uss)

	return jsonb
}

// Create is used to create a User record in the database
func (us *UserSettings) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, us); err != nil {
		return nil, err
	}

	_, err := govalidator.ValidateStruct(us)
	if err != nil {
		return nil, err
	}

	if db.NewRecord(us) {
		us.EmailOrderStatus = true
		us.EmailSellerStatus = true
		us.EmailListingStatus = true
		us.EmailWishlistStatus = true
		us.EmailMarketingStatus = true
		us.PushEnabled = true
		us.PushOrderStatus = true
		us.PushSellerStatus = true
		us.PushListingStatus = true
		us.PushWishlistStatus = true
		us.PushMarketingStatus = true
		us.PushInStockListingStatus = true
		if err := db.Create(us).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("the user settings with id=%v already exists", us.ID)
	}

	db.Preload("User").Find(us)
	if us.User != nil {
		us.User.HideFields()
	}
	jsonb, _ = json.Marshal(us)

	return jsonb, nil
}

// Destroy deletes a record from the database
func (us *UserSettings) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(us, id)
	if !db.NewRecord(us) {
		db.Delete(us)
	}
	if us.User != nil {
		us.User.HideFields()
	}
	jsonb, _ = json.Marshal(us)

	return jsonb, nil
}

// Find finds a record by id
func (us *UserSettings) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("User").First(us, id)
	if us.User != nil {
		us.User.HideFields()
	}
	jsonb, _ = json.Marshal(us)

	return jsonb, nil
}

// Update uses inputted byte
func (us *UserSettings) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, us); err != nil {
		return nil, err
	}
	db.First(us)
	if err := json.Unmarshal(jsonb, us); err != nil {
		return nil, err
	}

	_, err := govalidator.ValidateStruct(us)
	if err != nil {
		return nil, err
	}

	if err := db.Save(us).Error; err != nil {
		return nil, err
	}

	db.Preload("User").Find(us)
	if us.User != nil {
		us.User.HideFields()
	}
	jsonb, _ = json.Marshal(us)

	return jsonb, nil
}
