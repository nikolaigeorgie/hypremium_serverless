package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/outbound_shipment"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		os   outbound_shipment.OutboundShipment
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
	rtr.Get("/outbound_shipments", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = os.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/outbound_shipments/{id}", auth.OutboundShipmentPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = os.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/outbound_shipments", auth.OutboundShipmentBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = os.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/outbound_shipments", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = os.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/outbound_shipments/recreate_label/{id}", auth.Developer, func(ctx *router.APIGContext) {
		input, _ := strconv.ParseUint(ctx.Path["id"], 10, 32)
		ctx.Err = os.CreateShipment(db, uint(input))
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/outbound_shipments/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = os.Destroy(db, ctx.Path["id"])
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
