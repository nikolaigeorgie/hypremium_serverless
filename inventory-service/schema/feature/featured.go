package feature

import (
	"encoding/json"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// Feature is remade in the entity specific schema in order to add methods
type Feature struct {
	schema.Feature
}

// GetProducts uses the ProductIDs array to retrieve the feature's product array
func (f *Feature) GetProducts(db *gorm.DB, idString string) ([]byte, error) {
	if id, err := strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(f, id).Error; err != nil {
		return nil, err
	}

	var pids []uint
	value, _ := f.ProductsIDs.Value()
	json.Unmarshal(value.([]byte), &pids)
	ps := []schema.Product{}
	for _, pid := range pids {
		var p schema.Product
		if err := db.Table("products").First(&p, pid).Error; err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}

	jsonb, _ := json.Marshal(ps)
	return jsonb, nil
}
