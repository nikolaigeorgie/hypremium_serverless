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
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/notification_log"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		nl   notification_log.NotificationLog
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
	rtr.Get("/notification_logs", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Body = nl.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/notification_logs/by_user/{id}", auth.NotificationLogPathUID, func(ctx *router.APIGContext) {
		offset, _ := strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		limit, _ := strconv.ParseUint(ctx.QryStr["limit"], 10, 32)
		startKey, _ := strconv.ParseUint(ctx.QryStr["start_key"], 10, 32)
		ctx.Body, ctx.Err = nl.ByUserID(db, ctx.Path["id"], offset, limit, startKey)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/notification_logs/{id}", auth.NotificationLogPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = nl.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/notification_logs", auth.NotificationLogRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = nl.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/notification_logs/view/{ids}", func(ctx *router.APIGContext) {
		offset, _ := strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		limit, _ := strconv.ParseUint(ctx.QryStr["limit"], 10, 32)
		ctx.Body, ctx.Err = nl.ViewMultiple(db, ctx.Path["ids"], offset, limit)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/notification_logs/{id}", auth.NotificationLogPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = nl.Destroy(db, ctx.Path["id"])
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
