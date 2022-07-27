package address

import (
	"encoding/json"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres" // this blank import is required to use gorm with postgres
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// Address is remade in the entity specific schema in order to add methods
type Address struct {
	schema.Address
}

// UserAddresses gets all Addresses associated with a User ID
func (a *Address) UserAddresses(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	var as []Address
	id := idString

	db.Where("user_id = ?", id).Find(&as)
	jsonb, _ = json.Marshal(as)

	return jsonb, nil
}
