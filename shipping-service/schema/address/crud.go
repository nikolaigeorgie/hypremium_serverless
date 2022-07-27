package address

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	shippo "github.com/coldbrewcloud/go-shippo"
	"github.com/coldbrewcloud/go-shippo/models"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// All gets all records of this type
func (a *Address) All(db *gorm.DB) []byte {
	var as []Address
	var jsonb []byte

	db.Find(&as)

	jsonb, _ = json.Marshal(&as)

	return jsonb
}

// Create is used to create a record in the database
func (a *Address) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, a); err != nil {
		if err.Error() == "json: cannot unmarshal number into Go struct field Address.zip of type string" {
			return nil, fmt.Errorf(`{"message":"There is a problem adding or updating your address, please upgrade to the latest version of Hypremium to resolve this."}`)
		}
		return nil, err
	}
	if db.NewRecord(a) {

		if err := validateAddress(a); err != nil {
			return nil, err
		}

		if err := db.Create(a).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("an address with id=%v already exists", a.ID)
	}

	// NOTE: deprecated xrelations
	// err := a.publishXRelations("false")

	jsonb, _ = json.Marshal(a)

	return jsonb, nil
}

// Destroy deletes a record from the database
func (a *Address) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(a, id)
	if !db.NewRecord(a) {
		// NOTE: deprecated xrelations
		// err = a.publishXRelations("destroy")
		db.Model(a).Update("user_id", "")
	}
	jsonb, _ = json.Marshal(a)

	return jsonb, err
}

// Find finds a record by id
func (a *Address) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(a, id)
	jsonb, _ = json.Marshal(a)

	return jsonb, nil
}

// Update uses inputted byte
func (a *Address) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, a); err != nil {
		if err.Error() == "json: cannot unmarshal number into Go struct field Address.zip of type string" {
			return nil, fmt.Errorf(`{"message":"There is a problem adding or updating your address, please upgrade to the latest version of Hypremium to resolve this."}`)
		}
		return nil, err
	}
	db.First(a)
	if err := json.Unmarshal(jsonb, a); err != nil {
		if err.Error() == "json: cannot unmarshal number into Go struct field Address.zip of type string" {
			return nil, fmt.Errorf(`{"message":"There is a problem adding or updating your address, please upgrade to the latest version of Hypremium to resolve this."}`)
		}
		return nil, err
	}

	if err := validateAddress(a); err != nil {
		return nil, err
	}

	if err := db.Save(a).Error; err != nil {
		return nil, err
	}

	// NOTE: deprecated xrelations
	// err := a.publishXRelations("false")

	jsonb, _ = json.Marshal(a)

	return jsonb, nil
}

func validateAddress(a *Address) error {
	c := shippo.NewClientWithVersion(schema.GetSecret("SHIPPO_API_KEY"), shippo.APIVersion20170329)

	addressInput := &models.AddressInput{
		Name:     a.Address.Addressee,
		Street1:  a.Address.StreetAddress,
		Street2:  a.Address.SecondaryAddress,
		City:     a.Address.City,
		State:    a.Address.State,
		Zip:      a.Address.Zip,
		Country:  a.Address.Country,
		Phone:    a.Address.PhoneNumber,
		Email:    a.Address.Email,
		Validate: true,
	}

	address, err := c.CreateAddress(addressInput)
	if err != nil {
		return fmt.Errorf("Create Address error: %v", err.Error())
	}

	if !address.ValidationResults.IsValid {
		return errors.New(address.ValidationResults.Messages[0].Text)
	}

	return nil
}
