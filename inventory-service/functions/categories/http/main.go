package main

import (
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/category"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		c    category.Category
		auth = authorizer.New(schema.ConnectDB)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/inventory",
			Headers: schema.DefineCORSHeaders(),
		})
	)

	// NOTE: GETs
	rtr.Get("/categories", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = c.All()
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/categories/{id}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = c.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/categories/{id}/viewcount/{timespan}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = c.GetArbitraryViews(db, ctx.Path["id"], ctx.Path["timeSpan"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/categories", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = c.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})
	rtr.Post("/categories/upload", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = c.UploadImage(ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/categories", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = c.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/categories/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = c.Destroy(db, ctx.Path["id"])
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
