package user

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/asaskevich/govalidator"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
)

// All gets all records of this type
func (u *User) All(db *gorm.DB) []byte {
	var us []User
	var jsonb []byte

	db.Preload("UserSettings").Preload("SellerProfile").Find(&us)
	hideFieldsMultiple(us)
	jsonb, _ = json.Marshal(&us)

	return jsonb
}

// CreateOrUpdateInput holds the input parameters for a User Create.
type CreateOrUpdateInput struct {
	DB       *gorm.DB
	ID       string
	Email    string
	Phone    string
	Username string
	FullName string
}

// CreateOrUpdate is used to create a User record in the database
func (u *User) CreateOrUpdate(in CreateOrUpdateInput) error {
	const usernameSetup = "USERNAME_SETUP"
	var (
		db         = in.DB
		ctnsFB     = strings.Contains(in.ID, "Facebook")
		ctnsGoogle = strings.Contains(in.ID, "Google")
		ctnsAnon   = strings.Contains(in.ID, "anonymous")
	)

	u.ID = in.ID
	if err := db.FirstOrInit(u, u).Error; err != nil {
		return err
	}

	u.Email = in.Email
	u.PhoneNumber = in.Phone
	u.FullName = in.FullName

	switch {
	case ctnsAnon:
		return nil
	case ctnsFB || ctnsGoogle:
		if u.PreferredUsername == "" {
			u.PreferredUsername = in.ID
			if err := u.setCognitoOnboardingStatus(usernameSetup); err != nil {
				return err
			}
		} else {
			u.PreferredUsername = in.Username
		}
	default:
		u.PreferredUsername = in.Username
	}

	if err := db.Save(&u).Error; err != nil {
		return err
	}

	return nil
}

// Destroy deletes a record from the database
func (u *User) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var (
		us = &schema.UserSettings{}
		sp = &schema.SellerProfile{}
	)

	db.Where("id = ?", idString).First(u)
	if !db.NewRecord(u) {
		// NOTE: deprecated xrelations
		// err = u.publishXRelations("destroy")

		db.First(us, u.UserSettings.ID)
		if !db.NewRecord(us) {
			db.Delete(us)
		}

		db.First(sp, u.SellerProfile.ID)
		if !db.NewRecord(sp) {
			db.Delete(sp)
		}

		db.Delete(u)
	}

	u.HideFields()
	jsonb, _ := json.Marshal(u)

	return jsonb, nil
}

// Find finds a record by id
func (u *User) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	var err error

	db.Preload("UserSettings").
		Preload("SellerProfile").
		Where("ID = ?", idString).
		First(u)

	u.HideFields()
	if u.SellerProfile != nil {
		u.SellerProfile.HideFields()
	}
	jsonb, err = json.Marshal(u)

	return jsonb, err
}

// Update uses inputted byte
func (u *User) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var (
		err        error
		sendEmail  = false
		immutables = []string{
			"id",
			"created_at",
			"updated_at",
			"deleted_at",
			"default_card_id",
			"preferred_username",
			"stripe_customer_id",
		}
	)

	if err := json.Unmarshal(jsonb, u); err != nil {
		return nil, err
	} else if err = db.First(u).Error; err != nil {
		return nil, err
	}

	if len(u.BrandIDs) == 0 {
		sendEmail = true
	}

	if jsonb, err = schema.PreventChanges(jsonb, immutables); err != nil {
		return nil, err
	} else if err := json.Unmarshal(jsonb, u); err != nil {
		return nil, err
	}

	_, err = govalidator.ValidateStruct(u)
	if err != nil {
		return nil, err
	}

	if err := db.Save(u).Error; err != nil {
		return nil, err
	}

	if sendEmail {
		var request EmailRequest

		request.EmailSubject = "Welcome to Hypremium."
		request.EmailHTMLBody = fmt.Sprintf(WelcomeUser, u.FullName)
		request.EmailTextBody = fmt.Sprintf(WelcomeUser, u.FullName)
		request.EmailUserID = u.ID

		u.SendEmail(db, request, true)

	}

	db.Preload("UserSettings").Preload("SellerProfile").First(u)
	u.HideFields()
	if u.SellerProfile != nil {
		u.SellerProfile.HideFields()
	}
	jsonb, _ = json.Marshal(u)

	return jsonb, nil
}
