package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/product"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		p    product.Product
		auth = authorizer.New(schema.ConnectDB)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/inventory",
			Headers: schema.DefineCORSHeaders(),
		})
	)

	// NOTE: GETs
	rtr.Get("/products", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body = p.All(db, offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/filter", func(ctx *router.APIGContext) {
		ec := schema.NewElastiCache(true)
		defer ec.Close()
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = p.Filter(product.FilterInput{
			Cache:        ec,
			Terms:        ft,
			Offset:       offset,
			Limit:        limit,
			ApprovedOnly: true,
		})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/filter_all", auth.Authenticator, func(ctx *router.APIGContext) {
		ec := schema.NewElastiCache(true)
		defer ec.Close()
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = p.Filter(product.FilterInput{
			Cache:  ec,
			Terms:  ft,
			Offset: offset,
			Limit:  limit,
		})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/ids/{ids}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body, ctx.Err = p.FindMultiple(db, ctx.Path["ids"], offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/{id}/listings", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body, ctx.Err = p.GetListingsByProduct(db, offset, limit, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/search", func(ctx *router.APIGContext) {
		ec := schema.NewElastiCache(true)
		defer ec.Close()
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = p.Filter(product.FilterInput{
			Cache:        ec,
			Terms:        ft,
			QueryString:  ctx.QryStr["q"],
			Offset:       offset,
			Limit:        limit,
			ApprovedOnly: true,
		})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/search_all", auth.Seller, func(ctx *router.APIGContext) {
		ec := schema.NewElastiCache(true)
		defer ec.Close()
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = p.Filter(product.FilterInput{
			Cache:       ec,
			Terms:       ft,
			QueryString: ctx.QryStr["q"],
			Offset:      offset,
			Limit:       limit,
		})
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/{id}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/{id}/list_cheapest_listings", func(ctx *router.APIGContext) {
		ec := schema.NewElastiCache(true)
		defer ec.Close()
		ctx.Body, ctx.Err = p.CheapestListings(ec, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/{id}/state/{event}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.TriggerEvent(db, ctx.Path["id"], ctx.Path["event"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/{id}/viewcount/{timespan}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.GetArbitraryViews(db, ctx.Path["id"], ctx.Path["timeSpan"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/products/get_highest_offers", func(ctx *router.APIGContext) {
		ec := schema.NewElastiCache(true)
		defer ec.Close()
		limit, _ := strconv.Atoi(ctx.QryStr["limit"])
		offset, _ := strconv.Atoi(ctx.QryStr["offset"])
		ctx.Body, ctx.Err = p.HighestOffers(ec, offset, limit)
		ctx.Status = http.StatusOK
		if ctx.Err != nil && ctx.Err.Error() != "record not found" {
			schema.ErrorReporting(ctx)
		}
	})

	// NOTE: POSTs
	rtr.Post("/products", auth.Seller, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})
	rtr.Post("/products/bulk", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.BulkCreate(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})
	rtr.Post("/products/upload", auth.Seller, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = p.UploadImage(ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/products", auth.Authenticator, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/products/touch/{id}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		uuid := ctx.Claims["cognito:username"].(string)
		ctx.Body, ctx.Err = p.Touch(db, ctx.Path["id"], uuid)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/products/{id}/to_notify", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Err = p.ToNotifyAppend(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/products/{id}/fix", auth.Seller, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.UncategorizedFix(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/products/{id}", auth.Authenticator, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = p.Destroy(db, ctx.Path["id"])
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
		ReleaseStage:    "staging",
		ProjectPackages: []string{"main", "github.com/nikolaigeorgie/hypremium_serverless/inventory-service/brands"},
	})
}

func paginatedFilterVars(ctx *router.APIGContext) (int, int, schema.ProductFilterTerms) {
	var (
		offset, _ = strconv.Atoi(ctx.QryStr["offset"])
		limit, _  = strconv.Atoi(ctx.QryStr["limit"])

		ft = schema.ProductFilterTerms{
			Availability: ctx.QryStr["availability"],
			SortString:   ctx.QryStr["sort_string"],
			Desc:         ctx.QryStr["sort_order"],
		}
	)

	if offset < 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = 20
	}

	if priceFloor := ctx.QryStr["price_floor"]; priceFloor != "" {
		ft.PriceFloor, _ = strconv.ParseInt(priceFloor, 10, 32)
	} else {
		ft.PriceFloor = -1
	}

	if priceCeiling := ctx.QryStr["price_ceiling"]; priceCeiling != "" {
		ft.PriceCeiling, _ = strconv.ParseInt(priceCeiling, 10, 32)
	} else {
		ft.PriceCeiling = -1
	}

	if states := ctx.QryStr["states"]; states != "" {
		ft.States = strings.Split(states, " ")
	}

	if sizes := ctx.QryStr["sizes"]; sizes != "" {
		ft.Sizes = strings.Split(sizes, " ")
	}

	if brands := ctx.QryStr["brands"]; brands != "" {
		brandList := strings.Split(brands, " ")
		brandIds := make([]uint64, len(brandList))
		for i, obj := range brandList {
			brandIds[i], _ = strconv.ParseUint(obj, 10, 32)
		}
		ft.Brands = brandIds
	}

	if subcategories := ctx.QryStr["subcategories"]; subcategories != "" {
		subcategoryList := strings.Split(subcategories, " ")
		subcategoryIds := make([]uint64, len(subcategoryList))
		for i, obj := range subcategoryList {
			subcategoryIds[i], _ = strconv.ParseUint(obj, 10, 32)
		}
		ft.Subcategories = subcategoryIds
	}

	return offset, limit, ft
}
