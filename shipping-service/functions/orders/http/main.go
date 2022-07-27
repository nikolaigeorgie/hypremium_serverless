package main

import (
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/order"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		o    order.Order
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
	rtr.Get("/orders", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = o.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/by_user/{id}", auth.UserPathID, func(ctx *router.APIGContext) {
		limit, _ := strconv.ParseUint(ctx.QryStr["limit"], 10, 32)
		offset, _ := strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		ctx.Body, ctx.Err = o.UserOrders(db, ctx.Path["id"], offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/filter", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body = o.Filter(db, offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/filter/by_user/{id}", auth.UserPathID, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ft.ID = ctx.Path["id"]
		ctx.Body = o.Filter(db, offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/search", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = o.Search(db, ctx.QryStr["q"], offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/tracking/{tracking}", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = o.GetOrderByTrackingNumber(db, ctx.Path["tracking"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/{id}", auth.OrderPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/orders/{id}/state/{event}", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.TriggerEvent(db, ctx.Path["id"], ctx.Path["event"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/orders/webhook", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.WebhookUpdate(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/orders", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/orders/{id}/upload", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.UploadImage(db, ctx.Body, ctx.Path["id"])
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/orders/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Destroy(db, ctx.Path["id"])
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

func paginatedFilterVars(ctx *router.APIGContext) (uint64, uint64, order.FilterTerms) {
	var (
		offset, _ = strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		limit, _  = strconv.ParseUint(ctx.QryStr["limit"], 10, 32)

		ft = order.FilterTerms{
			SortString: ctx.QryStr["sort_string"],
			Desc:       ctx.QryStr["sort_order"],
			ID:         ctx.QryStr["id"],
		}
	)

	if statesString := ctx.QryStr["states"]; statesString != "" {
		ft.States = strings.Split(statesString, " ")
	}

	return offset, limit, ft
}
