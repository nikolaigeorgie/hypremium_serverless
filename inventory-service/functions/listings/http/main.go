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
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/listing"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		l    listing.Listing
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
	rtr.Get("/listings", auth.Authenticator, func(ctx *router.APIGContext) {
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body = l.All(db, offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/by_seller/{id}", auth.ListingPathSPID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.SellerListings(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/by_seller/{id}/sorted", auth.ListingPathSPID, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = l.ByIDSorted(db, ctx.Path["id"], ft, offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/by_state/{state}", auth.Authenticator, func(ctx *router.APIGContext) {
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body, ctx.Err = l.ByState(db, ctx.Path["state"], offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/filter", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body = l.Filter(db, offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/ids/{ids}", auth.ListingPathIDs, func(ctx *router.APIGContext) {
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body, ctx.Err = l.FindMultiple(db, ctx.Path["ids"], offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/search", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = l.Search(db, ctx.QryStr["q"], offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/{id}", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/listings/{id}/state/{event}", auth.ListingPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.TriggerEvent(db, ctx.Path["id"], ctx.Path["event"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/listings", auth.ListingBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})
	rtr.Post("/listings/upload", auth.Seller, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.UploadImage(ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/listings", auth.ListingRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/listings/approve_product/{id}", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Err = l.ApproveProductAndListings(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/listings/hold_cheapest", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.HoldCheapest(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/listings/vacation/{id}", auth.ListingPathSPID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.VacationToggle(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
	})
	rtr.Put("/listings/reset_new_listings_counts", auth.Developer, func(ctx *router.APIGContext) {
		l.SetAllNewListingsCounts(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/listings/update_addresses", auth.ListingAddress, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.UpdateListingsWithNewAddress(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/listings/{id}/hold", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.TriggerEvent(db, ctx.Path["id"], "hold")
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/listings/{id}/purchase", auth.BodyUID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.Purchase(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/listings/{id}", auth.ListingPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = l.Destroy(db, ctx.Path["id"])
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

func paginatedFilterVars(ctx *router.APIGContext) (int, int, listing.FilterTerms) {
	var (
		offset, _    = strconv.Atoi(ctx.QryStr["offset"])
		limit, _     = strconv.Atoi(ctx.QryStr["limit"])
		productID, _ = strconv.ParseUint(ctx.QryStr["product_id"], 10, 32)

		ft = listing.FilterTerms{
			SortString: ctx.QryStr["sort_string"],
			Desc:       ctx.QryStr["sort_order"],
			ProductID:  uint(productID),
		}
	)

	if sizesString := ctx.QryStr["sizes"]; sizesString != "" {
		ft.Sizes = strings.Split(sizesString, " ")
	}

	if statesString := ctx.QryStr["states"]; statesString != "" {
		ft.States = strings.Split(statesString, " ")
	}

	return offset, limit, ft
}
