package dynamodb

import (
	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/types"
)

// DeleteIntegrationProfile removes a ProductDiscount entry from the appropriate table
func (st *StoreTable) DeleteIntegrationProfile(sellerProfileID uint64) (err error) {
	ip := &types.IntegrationProfile{
		SellerProfileID: sellerProfileID,
	}
	return st.deleteByType(ip)
}

// GetIntegrationProfile gets an item from the specified alternate index.
func (st *StoreTable) GetIntegrationProfile(sellerProfileID uint64) (ip *types.IntegrationProfile, err error) {
	ip = &types.IntegrationProfile{
		SellerProfileID: sellerProfileID,
	}
	err = st.getByType(ip)
	return ip, err
}

// PutIntegrationProfile adds a ProductDiscount entry to the appropriate table
func (st *StoreTable) PutIntegrationProfile(ip *types.IntegrationProfile) error {
	return st.putByType(ip)
}
