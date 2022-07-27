package apigateway

import (
	"encoding/json"
	"net/http"
	"strconv"

	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

// DealServicer is the interface our DealServic (found in the actions package) must implement
type DealServicer interface {
	Calculate(uint, uint, map[string]interface{}) error
	GetAll(string, uint) ([]*types.Deal, string, int64, error)
}

// DealsHandler is a struct that we will use in the function handlers with the router
type DealsHandler struct {
	service DealServicer
}

// GetDeals fetches all relevant graph data from the datastore
func (dh *DealsHandler) GetDeals(ctx *router.APIGContext) {
	var (
		err      error
		response struct {
			Results []*types.Deal `json:"results"`
			EndKey  string        `json:"end_key"`
			Limit   uint64        `json:"limit"`
			Count   int64         `json:"count"`
		}

		d            = dh.service
		limit uint64 = 20
	)
	ctx.Status = http.StatusOK

	if ctx.QryStr["limit"] != "" {
		if limit, err = strconv.ParseUint(ctx.QryStr["limit"], 10, 64); err != nil {
			ctx.Err = err
			ctx.Status = http.StatusBadRequest
			return
		}
	}
	response.Limit = limit

	if response.Results, response.EndKey, response.Count, err = d.GetAll(ctx.QryStr["start_key"], uint(limit)); err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
		return
	}

	if ctx.Body, err = json.Marshal(response); err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}
}

// NewDealsHandler creates a new DealHandler with the DealModel initiated as a field of the DealHandler
func NewDealsHandler(dsc DealServicer) *DealsHandler {
	dh := &DealsHandler{service: dsc}
	return dh
}
