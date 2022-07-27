package release

import (
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// Release is remade in the entity specific schema in order to add methods
type Release struct {
	schema.Release
}
