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
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/feature"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		f    feature.Feature
		auth = authorizer.New(schema.ConnectDB)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/inventory",
			Headers: schema.DefineCORSHeaders(),
		})
	)

	// NOTE: GETs
	rtr.Get("/features", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = f.All()
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/features/{id}", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = f.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/features/{id}/products", func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = f.GetProducts(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/features", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = f.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/features", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = f.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/features/{id}", auth.Developer, func(ctx *router.APIGContext) {
		db := schema.ConnectDB()
		defer db.Close()
		ctx.Body, ctx.Err = f.Destroy(db, ctx.Path["id"])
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
