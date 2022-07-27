package main

import (
	"net/http"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/offer"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var (
		o    offer.Offer
		db   = schema.ConnectDB()
		auth = authorizer.New(schema.ConnectDB)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/inventory",
			Headers: schema.DefineCORSHeaders(),
		})
	)
	defer db.Close()

	// NOTE: GETs
	rtr.Get("/offers", func(ctx *router.APIGContext) {
		ctx.Body = o.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/offers/by_user/{uid}", auth.OfferPathUID, func(ctx *router.APIGContext) {
		offset, limit := paginatedVars(ctx)
		ctx.Body, ctx.Err = o.UserOffers(offer.UserOffersInput{DB: db, IDString: ctx.Path["uid"], Offset: offset, Limit: limit})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/offers/highest/{id}/{size}", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Highest(db, ctx.Path["id"], ctx.Path["size"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/offers/list_highest/{uid}", func(ctx *router.APIGContext) {
		offset, limit := paginatedVars(ctx)
		ctx.Body, ctx.Err = o.ListHighest(offer.ListHighestInput{DB: db, UID: ctx.Path["uid"], Offset: offset, Limit: limit})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/offers/list_offers", func(ctx *router.APIGContext) {
		offset, limit := paginatedVars(ctx)
		ctx.Body, ctx.Err = o.ListOffers(offer.ListOffersInput{DB: db, UID: ctx.QryStr["uid"], Size: ctx.QryStr["size"], PidString: ctx.QryStr["pid"], Offset: offset, Limit: limit})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/offers/{id}", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/offers", auth.OfferBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/offers", auth.OfferRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/offers/{id}/accept", auth.ListingBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Accept(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/offers/{id}/accept_listing/{lid}", auth.OfferPathLID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.AcceptWithListing(db, ctx.Path["id"], ctx.Path["lid"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/offers/{id}/hide_for_user/{uid}", auth.OfferPathUID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Hide(db, ctx.Path["id"], ctx.Path["uid"])
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/offers/{id}", auth.OfferPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = o.Destroy(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	return rtr.Respond(), nil
}

func paginatedVars(ctx *router.APIGContext) (offset, limit int) {
	if offset, _ = strconv.Atoi(ctx.QryStr["offset"]); offset < 0 {
		offset = 0
	}

	if limit, _ = strconv.Atoi(ctx.QryStr["limit"]); limit <= 0 {
		limit = 20
	}

	return
}

func main() {
	configureBugsnag()
	lambda.Start(handler)
}

func configureBugsnag() {
	bugsnag.Configure(bugsnag.Configuration{
		APIKey:          "658e7b199a0f2bea9569ca3d15f21e5d",
		ReleaseStage:    "staging",
		ProjectPackages: []string{"main", "github.com/nikolaigeorgie/hypremium_serverless/inventory-service/brands"},
	})
}
