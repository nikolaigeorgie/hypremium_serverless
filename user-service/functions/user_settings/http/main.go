package main

import (
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/user_settings"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var (
		us   user_settings.UserSettings
		db   = schema.ConnectDB()
		auth = authorizer.New(db)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/user",
			Headers: schema.DefineCORSHeaders(),
		})
	)
	defer db.Close()

	// NOTE: GETs
	rtr.Get("/user_settings", func(ctx *router.APIGContext) {
		ctx.Body = us.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/user_settings/{id}", auth.UserSettingsPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = us.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/user_settings", auth.UserSettingsBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = us.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/user_settings", auth.UserSettingsRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = us.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/user_settings/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = us.Destroy(db, ctx.Path["id"])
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
