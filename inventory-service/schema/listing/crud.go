package listing

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// All returns all Listing records from the database
func (l *Listing) All(db *gorm.DB, offset int, limit int) []byte {
	var ls []Listing
	var jsonb []byte

	db = db.Preload("Product")

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&ls)

	jsonb, _ = json.Marshal(results)

	return jsonb
}

// Create creates a Listing record in the database
func (l *Listing) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var (
		err      error
		tsVector string
		p        = &schema.Product{}
	)

	if err = json.Unmarshal(jsonb, l); err != nil {
		return nil, err
	} else if err = db.First(p, l.ProductID).Error; err != nil {
		return nil, err
	}

	if p.State == Pending {
		l.SetState(PendingProduct)
	} else {
		l.SetState(Deactivated)
	}

	if db.NewRecord(l) {
		err = db.Create(l).Error
		if err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("the listing with id=%v already exists", l.ID)
	}

	// NOTE: deprecated xrelations
	// err := l.publishXRelations("false")
	db.Preload("Product.Brand").First(l)
	tsVector = fmt.Sprintf("%v %v %v %v %v", l.ID, l.Size, l.SellerProfileID, l.Product.Name, l.Product.Brand.Name)
	db.Model(&l).Update("search_vector", tsVector)

	jsonb, err = json.Marshal(l)
	return jsonb, err
}

// Destroy deletes a Listing record from the database
func (l *Listing) Destroy(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(l, id)
	l.TriggerEvent(db, idString, "deactivate")
	if !db.NewRecord(l) {
		// NOTE: deprecated xrelations
		// err = l.publishXRelations("destroy")
		db.Delete(l)
	}

	jsonb, _ = json.Marshal(l)

	return jsonb, err
}

// Find finds a Listing record by id
func (l *Listing) Find(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("Product.Brand").First(l, id)
	jsonb, _ = json.Marshal(l)

	return jsonb, nil
}

// Update updates a Listing record with the attributes in the given byte array
func (l *Listing) Update(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error
	immutables := []string{
		"id",
		"created_at",
		"updated_at",
		"deleted_at",
		"state",
		"is_new",
		"user_id",
		"seller_profile_id",
	}

	if err = json.Unmarshal(jsonb, l); err != nil {
		return nil, err
	} else if err = db.First(l).Error; err != nil {
		return nil, err
	} else if jsonb, err = schema.PreventChanges(jsonb, immutables); err != nil {
		return nil, err
	} else if err = json.Unmarshal(jsonb, l); err != nil {
		return nil, err
	}

	if err = db.Save(l).Error; err != nil {
		return nil, err
	}

	err = db.Preload("Product.Subcategory.Category").
		Preload("Product.Brand").
		First(l).Error

	if l.State == Listed {
		l.listingProductUpdates(db)

		if err = db.Save(l).Error; err != nil {
			return nil, err
		}
	}

	jsonb, _ = json.Marshal(l)

	return jsonb, nil
}
