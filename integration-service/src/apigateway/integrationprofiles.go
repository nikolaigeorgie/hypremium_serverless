package apigateway

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/types"

	router "github.com/mitchelljfs/lambdarouter"
)

// IntegrationProfileActions is the interface that the IntegrationProfileActions must implement
type IntegrationProfileActions interface {
	Get(uint64) (*types.IntegrationProfile, error)
	Put(*types.IntegrationProfile) error
	Delete(uint64) error
}

// IntegrationProfileHandler is a struct that we will use in the function handlers with the router
type IntegrationProfileHandler struct {
	IntegrationProfileActions
}

// CreateIntegrationProfile creates an IntegrationProfile in the dynamo store
func (iph *IntegrationProfileHandler) CreateIntegrationProfile(ctx *router.APIGContext) {
	var (
		jsonb []byte
		err   error

		response = types.HTTPResponse{}
		ipa      = iph.IntegrationProfileActions
		ip       = types.IntegrationProfile{}
	)

	ctx.Status = http.StatusCreated
	err = json.Unmarshal(ctx.Body, &ip)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	err = ipa.Put(&ip)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	response.Data = ip

	jsonb, err = json.Marshal(response)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	ctx.Body = jsonb
}

// DeleteIntegrationProfile deletes an IntegrationProfile from the dynamo store
func (iph *IntegrationProfileHandler) DeleteIntegrationProfile(ctx *router.APIGContext) {
	var (
		spid uint64
		err  error

		ipa = iph.IntegrationProfileActions
	)

	ctx.Status = http.StatusOK
	spid, err = strconv.ParseUint(ctx.Path["id"], 10, 64)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	err = ipa.Delete(spid)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	ctx.Body = nil
}

// GetIntegrationProfile gets an IntegrationProfile from the dynamo store
func (iph *IntegrationProfileHandler) GetIntegrationProfile(ctx *router.APIGContext) {
	var (
		spid  uint64
		ip    *types.IntegrationProfile
		jsonb []byte
		err   error

		response = types.HTTPResponse{}
		ipa      = iph.IntegrationProfileActions
	)

	ctx.Status = http.StatusOK
	spid, err = strconv.ParseUint(ctx.Path["id"], 10, 64)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	ip, err = ipa.Get(spid)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	response.Data = ip
	jsonb, err = json.Marshal(response)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	ctx.Body = jsonb
}

// PutIntegrationProfile updates an IntegrationProfile in the dynamo store
func (iph *IntegrationProfileHandler) PutIntegrationProfile(ctx *router.APIGContext) {
	var (
		jsonb []byte
		err   error

		response = types.HTTPResponse{}
		ipa      = iph.IntegrationProfileActions
		ip       = types.IntegrationProfile{}
	)

	ctx.Status = http.StatusOK
	err = json.Unmarshal(ctx.Body, &ip)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	err = ipa.Put(&ip)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusBadRequest
	}

	response.Data = ip

	jsonb, err = json.Marshal(response)
	if err != nil {
		ctx.Err = err
		ctx.Status = http.StatusInternalServerError
	}

	ctx.Body = jsonb
}
