package main

import (
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/release"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		r    release.Release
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
	rtr.Get("/releases", func(ctx *router.APIGContext) {
		ctx.Body = r.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/releases/{id}", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = r.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/releases", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = r.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/releases", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = r.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/releases/{id}", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = r.Destroy(db, ctx.Path["id"])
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
