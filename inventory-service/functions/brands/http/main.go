package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/brand"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		b    brand.Brand
		auth = authorizer.New(schema.ConnectDB)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/inventory",
			Headers: schema.DefineCORSHeaders(),
		})
	)

	// NOTE: GETs
	rtr.Get("/brands", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = b.All()
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/brands/filter", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body = b.Filter(db, offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/brands/multiple/{ids}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.FindMultiple(db, ctx.Path["ids"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/brands/search", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = b.Search(db, ctx.QryStr["q"], offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/brands/{id}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/brands/{id}/viewcount/{timespan}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.GetArbitraryViews(db, ctx.Path["id"], ctx.Path["timespan"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/brands", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})
	rtr.Post("/brands/upload", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.UploadImage(ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/brands", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/brands/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = b.Destroy(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	return rtr.Respond(), nil
}

func main() {
	configureBugsnag()
	lambda.Start(handler)
}

func paginatedFilterVars(ctx *router.APIGContext) (int, int, brand.FilterTerms) {
	var (
		offset, _ = strconv.Atoi(ctx.QryStr["offset"])
		limit, _  = strconv.Atoi(ctx.QryStr["limit"])

		ft = brand.FilterTerms{
			SortString: ctx.QryStr["sort_string"],
			Desc:       ctx.QryStr["sort_order"],
			IsActive:   ctx.QryStr["is_active"],
		}
	)

	return offset, limit, ft
}

func configureBugsnag() {
	bugsnag.Configure(bugsnag.Configuration{
		APIKey:          "658e7b199a0f2bea9569ca3d15f21e5d",
		ReleaseStage:    os.Getenv("STAGE"),
		ProjectPackages: []string{"main", "github.com/nikolaigeorgie/hypremium_serverless/inventory-service/brands"},
	})
}
