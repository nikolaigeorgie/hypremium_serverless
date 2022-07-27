package seller_profile

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/asaskevich/govalidator"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
)

// All gets all records of this type
func (sp *SellerProfile) All(db *gorm.DB) []byte {
	var sps []SellerProfile
	var jsonb []byte

	db.Preload("User").Find(&sps)
	hideFieldsMultiple(sps)
	jsonb, _ = json.Marshal(&sps)

	return jsonb
}

// Create is used to create a record in the database
func (sp *SellerProfile) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, sp); err != nil {
		return nil, err
	}
	sp.SetState("pending")

	_, err := govalidator.ValidateStruct(sp)
	if err != nil {
		return nil, err
	}

	if db.NewRecord(sp) {
		if err := db.Create(sp).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("a seller profile with user_id=%v already exists", sp.UserID)
	}

	db.Preload("User").First(&sp)

	tsVector := string(sp.ID) + " " + sp.LegalName + " " + sp.User.FullName + " " + sp.User.PreferredUsername + " " + sp.User.Email
	db.Model(&sp).Update("search_vector", tsVector)
	sp.HideFields()
	if sp.User != nil {
		sp.User.HideFields()
	}
	jsonb, _ = json.Marshal(sp)

	return jsonb, nil
}

// Destroy deletes a record from the database
func (sp *SellerProfile) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(sp, id)
	if !db.NewRecord(sp) {
		sp.UserID = ""
		db.Delete(sp)
	}

	sp.HideFields()
	if sp.User != nil {
		sp.User.HideFields()
	}
	jsonb, _ = json.Marshal(sp)

	return jsonb, nil
}

// Find finds a record by id
func (sp *SellerProfile) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("User").First(sp, id)
	sp.HideFields()
	if sp.User != nil {
		sp.User.HideFields()
	}
	jsonb, _ = json.Marshal(sp)

	return jsonb, nil
}

// Update uses inputted byte
func (sp *SellerProfile) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error
	immutables := []string{
		"id",
		"created_at",
		"updated_at",
		"deleted_at",
		"user_id",
		"state",
		"points",
		"stripe_user_id",
		"stripe_verification_status",
		"stripe verification_details",
		"stripe_provided_last4_ssn",
		"stripe_provided_full_ssn",
		"stripe_provided_id_front",
		"stripe_provided_id_back",
		"stripe_provided_tax_id",
		"authenticated_balance",
		"unauthenticated_balance",
	}

	if err = json.Unmarshal(jsonb, sp); err != nil {
		return nil, err
	} else if err = db.First(sp).Error; err != nil {
		return nil, err
	} else if jsonb, err = schema.PreventChanges(jsonb, immutables); err != nil {
		return nil, err
	} else if err = json.Unmarshal(jsonb, sp); err != nil {
		return nil, err
	}

	_, err = govalidator.ValidateStruct(sp)
	if err != nil {
		return nil, err
	}

	if err = db.Save(sp).Error; err != nil {
		return nil, err
	}

	db.Preload("User").First(&sp)
	sp.HideFields()
	if sp.User != nil {
		sp.User.HideFields()
	}
	jsonb, _ = json.Marshal(sp)

	return jsonb, nil
}
