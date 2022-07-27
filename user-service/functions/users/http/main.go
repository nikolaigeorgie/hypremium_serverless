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
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/user"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		u    user.User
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
	rtr.Get("/users", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = u.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/users/filter", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body = u.Filter(db, offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/users/search", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = u.Search(db, ctx.QryStr["q"], offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/users/{id}", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/users/{id}/list_cards", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.ListUserCards(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/users/upload", func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.UploadImage(ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/users", auth.UserRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/users/{id}/add_card", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.AddCardToUser(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/users/{id}/update_card", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Err = u.UpdateCard(db, ctx.Path["id"], ctx.Body)
		ctx.Body = nil
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	rtr.Put("/users/charge", auth.UserSellerBodyIDs, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.ChargeUser(db, ctx.Body, ctx.Request.Headers["Authorization"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	// rtr.Get("/users/refund_order/{id}", auth.Administrator, func(ctx *router.APIGContext) {
	// 	ctx.Body, ctx.Err = u.RefundOrder(db, ctx.Path["id"])
	// 	ctx.Status = http.StatusOK
	// 	schema.ErrorReporting(ctx)
	// })
	rtr.Put("/users/{id}/delete_card", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.DeleteCardFromUser(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/users/{id}/set_default_card", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.SetUserDefaultCard(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/users/{id}/update_favorites/{pid}", auth.UserPathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.FavoritesUpdate(db, ctx.Path["id"], ctx.Path["pid"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/users/{id}", auth.Administrator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = u.Destroy(db, ctx.Path["id"])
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

func paginatedFilterVars(ctx *router.APIGContext) (uint64, uint64, user.FilterTerms) {
	var (
		offset, _ = strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		limit, _  = strconv.ParseUint(ctx.QryStr["limit"], 10, 32)
		ft        = user.FilterTerms{
			SortString: ctx.QryStr["sort_string"],
			Desc:       ctx.QryStr["sort_order"],
		}
	)

	return offset, limit, ft
}
