package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/transaction_log"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var (
		tl   transaction_log.TransactionLog
		db   = schema.ConnectDB()
		auth = authorizer.New(db)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/user",
			Headers: schema.DefineCORSHeaders(),
		})
	)
	defer db.Close()

	rtr.Get("/transaction_logs/by_user/{id}", auth.TransactionLogPathUID, func(ctx *router.APIGContext) {
		ctx.Status = http.StatusOK
		offset, _ := strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		limit, _ := strconv.ParseUint(ctx.QryStr["limit"], 10, 32)
		ctx.Body, ctx.Err = tl.ByUserID(db, ctx.Path["id"], offset, limit)
		schema.ErrorReporting(ctx)
	})

	rtr.Post("/transaction_logs/webhook", func(ctx *router.APIGContext) {
		ctx.Status = http.StatusOK
		ctx.Err = tl.ProcessWebhook(db, ctx.Body, ctx.Request.Headers["Stripe-Signature"])
		schema.ErrorReporting(ctx)
	})

	rtr.Delete("/transaction_logs/{id}", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Status = http.StatusOK
		ctx.Body, ctx.Err = tl.Destroy(db, ctx.Path["id"])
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
