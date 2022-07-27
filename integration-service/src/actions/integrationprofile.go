package actions

import (
	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/types"
)

// IntegrationProfileStorer is an interface that any store can implement
type IntegrationProfileStorer interface {
	GetIntegrationProfile(uint64) (*types.IntegrationProfile, error)
	PutIntegrationProfile(*types.IntegrationProfile) error
	DeleteIntegrationProfile(uint64) error
}

// IntegrationProfileService is a type shell for the modeler layer
type IntegrationProfileService struct {
	IntegrationProfileStorer
}

// Get fetches a single IntegrationProfile from the store
func (ip *IntegrationProfileService) Get(sellerProfileID uint64) (*types.IntegrationProfile, error) {
	return ip.GetIntegrationProfile(sellerProfileID)
}

// Put creates and updates an IntegrationProfile in the store
func (ip *IntegrationProfileService) Put(profile *types.IntegrationProfile) error {
	return ip.PutIntegrationProfile(profile)
}

// Delete deletes a single IntegrationProfile from the store
func (ip *IntegrationProfileService) Delete(sellerProfileID uint64) error {
	return ip.DeleteIntegrationProfile(sellerProfileID)
}
