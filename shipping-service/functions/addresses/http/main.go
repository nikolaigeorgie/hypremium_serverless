package main

import (
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/address"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/authorizer"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		a    address.Address
		db   = schema.ConnectDB()
		auth = authorizer.New(db)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/shipping",
			Headers: schema.DefineCORSHeaders(),
		})
	)
	defer db.Close()

	// NOTE: GETs
	rtr.Get("/addresses", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = a.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/addresses/by_user/{id}", auth.AddressPathUID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = a.UserAddresses(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/addresses/{id}", auth.AddressPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = a.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/addresses", auth.AddressBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = a.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/addresses", auth.AddressRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = a.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/addresses/{id}", auth.AddressPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = a.Destroy(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	return rtr.Respond(), nil
}

func main() {
	configureBugsnag()
	lambda.Start(handler)
}

func configureBugsnag() {
	bugsnag.Configure(bugsnag.Configuration{
		APIKey:          "658e7b199a0f2bea9569ca3d15f21e5d",
		ReleaseStage:    os.Getenv("STAGE"),
		ProjectPackages: []string{"main", "github.com/nikolaigeorgie/hypremium_serverless/inventory-service/brands"},
	})
}
