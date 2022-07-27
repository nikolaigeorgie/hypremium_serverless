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
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/inbound_shipment"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		is   inbound_shipment.InboundShipment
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
	rtr.Get("/inbound_shipments", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = is.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/inbound_shipments/{id}", auth.InboundShipmentPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = is.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/inbound_shipments/email_label/{number}", auth.InboundShipmentSellerPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = inbound_shipment.EmailShippingLabel(db, ctx.Path["number"])
		ctx.Status = http.StatusOK
	})
	rtr.Get("/inbound_shipments/by_order/{number}", auth.InboundShipmentSellerPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = is.ByOrderNumber(db, ctx.Path["number"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/inbound_shipments", auth.InboundShipmentBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = is.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/inbound_shipments", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = is.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/inbound_shipments/recreate_label/{id}", auth.Developer, func(ctx *router.APIGContext) {
		input, _ := strconv.ParseUint(ctx.Path["id"], 10, 32)
		ctx.Err = is.CreateShipment(db, uint(input))
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/inbound_shipments/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = is.Destroy(db, ctx.Path["id"])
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
