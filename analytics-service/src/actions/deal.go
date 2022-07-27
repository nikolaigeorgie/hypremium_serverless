package actions

import (
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

// DealStorer is an interface that any store can implement
type DealStorer interface {
	GetDeal(uint64) (*types.Deal, error)
	PutDeal(*types.Deal) error
	DeleteDeal(uint64) error
	GetAllDeals(string, uint) ([]*types.Deal, string, int64, error)
}

// DealService is a type shell for the modeler layer
type DealService struct {
	store  DealStorer
	pstore PurchaseStorer
}

// NewDealService instantiates a new Modeler for use in other methods
func NewDealService(ds DealStorer, ps PurchaseStorer) *DealService {
	return &DealService{
		store:  ds,
		pstore: ps,
	}
}

// GetAll gets all deals from the dynamo store
func (ds *DealService) GetAll(startKey string, limit uint) ([]*types.Deal, string, int64, error) {
	return ds.store.GetAllDeals(startKey, limit)
}

// Calculate will take a deal object,
func (ds *DealService) Calculate(pid uint, bestPrice uint, product map[string]interface{}) error {
	d := &types.Deal{}
	weeklyAverage, err := ds.pstore.GetWeeklyAverage(uint64(pid), 0)
	if err != nil {
		return err
	}

	d.Key = "deals"
	d.ProductID = uint64(pid)
	d.CurrentPrice = uint64(bestPrice)
	d.Discount = 1 - float64(bestPrice*100)/float64(weeklyAverage.Price)
	d.Product = product

	if d.Discount > 0 && d.Discount < 1 {
		err = ds.store.PutDeal(d)
	} else {
		err = ds.store.DeleteDeal(d.ProductID)
	}

	return err
}
