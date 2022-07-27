package apigateway

import (
	"encoding/json"
	"net/http"

	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

// PurchaseServicer is the interface our PurchaseServicer (found in the modeler package) must match
type PurchaseServicer interface {
	Create(*types.Purchase) error
	GatherGraphData(string) (*types.Averages, error)
}

// PurchasesHandler is a struct that we will use in the function handlers with the router
type PurchasesHandler struct {
	service PurchaseServicer
}

// CreatePurchase unmarhsals the incoming data and sends it to the appropriate datastore
func (ph *PurchasesHandler) CreatePurchase(ctx *router.APIGContext) {
	p := &types.Purchase{}
	ctx.Status = http.StatusCreated

	if err := json.Unmarshal(ctx.Body, p); err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	if err := ph.service.Create(p); err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	resp, err := json.Marshal(p)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	ctx.Body = resp
}

// GetGraphData fetches all relevant graph data from the datastore
func (ph *PurchasesHandler) GetGraphData(ctx *router.APIGContext) {
	ctx.Status = http.StatusOK

	a, err := ph.service.GatherGraphData(ctx.Path["id"])
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	resp, err := json.Marshal(a)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	ctx.Body = resp
}

// NewPurchaseHandler creates a new PurchaseHandler with the PurchaseModel initiated as a field of the PurchaseHandler
func NewPurchaseHandler(psc PurchaseServicer) *PurchasesHandler {
	ph := &PurchasesHandler{service: psc}
	return ph
}
