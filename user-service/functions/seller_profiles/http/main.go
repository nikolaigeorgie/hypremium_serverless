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
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/authorizer"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/seller_profile"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if schema.IsWarmup(request) {
		return events.APIGatewayProxyResponse{}, nil
	}

	var (
		sp   seller_profile.SellerProfile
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
	rtr.Get("/seller_profiles", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body = sp.All(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/seller_profiles/filter", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body = sp.Filter(db, offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/seller_profiles/search", auth.Authenticator, func(ctx *router.APIGContext) {
		offset, limit, ft := paginatedFilterVars(ctx)
		ctx.Body, ctx.Err = sp.Search(db, ctx.QryStr["q"], offset, limit, ft)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/seller_profiles/{id}", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.Find(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/seller_profiles/{id}/list_payout_methods", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripeListAllPayoutMethods(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/seller_profiles/{id}/state/{event}", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.TriggerEvent(db, ctx.Path["id"], ctx.Path["event"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Get("/seller_profiles/{id}/stripe_transactions", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.GetTransactionList(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})

	// NOTE: POSTs
	rtr.Post("/seller_profiles", auth.SellerProfileBody, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
		schema.ErrorReporting(ctx)
	})
	rtr.Post("/seller_profiles/webhook", func(ctx *router.APIGContext) {
		ctx.Status = http.StatusOK
		ctx.Err = seller_profile.ProcessWebhook(db, ctx.Body, ctx.Request.Headers["Stripe-Signature"])
		ctx.Body = nil
		schema.ErrorReporting(ctx)
	})

	// NOTE: PUTs
	rtr.Put("/seller_profiles", auth.SellerProfileRecord, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.Update(db, ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/reset_all_balances", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Err = seller_profile.ResetAllBalances(db)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/reset_balances", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Err = sp.ResetBalances(db, ctx.Path["id"])
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/add_payout_method", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripeAddPayoutMethod(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/delete_payout_method", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripeDeletePayoutMethod(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/payout", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripePayout(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/photo_id", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Err = sp.StripePhotoIDUpload(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
		ctx.Body = nil
	})
	rtr.Put("/seller_profiles/{id}/set_default_payout_method", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripeSetDefaultPayoutMethod(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/setup_stripe", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripeCustomSetup(db, ctx.Request.RequestContext.Identity.SourceIP, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/{id}/update_stripe", auth.SellerProfilePathID, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.StripeUpdateAccount(db, ctx.Path["id"], ctx.Body)
		ctx.Status = http.StatusOK
		schema.ErrorReporting(ctx)
	})
	rtr.Put("/seller_profiles/stripe_update_all", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Status = http.StatusOK
		ctx.Err = seller_profile.StripeUpdateSellerProfiles(db)
		ctx.Body = nil
		schema.ErrorReporting(ctx)
	})

	// NOTE: DELETEs
	rtr.Delete("/seller_profiles/{id}", auth.Authenticator, func(ctx *router.APIGContext) {
		ctx.Body, ctx.Err = sp.Destroy(db, ctx.Path["id"])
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

func paginatedFilterVars(ctx *router.APIGContext) (uint64, uint64, seller_profile.FilterTerms) {
	var (
		offset, _ = strconv.ParseUint(ctx.QryStr["offset"], 10, 32)
		limit, _  = strconv.ParseUint(ctx.QryStr["limit"], 10, 32)
		ft        = seller_profile.FilterTerms{
			SortString: ctx.QryStr["sort_string"],
			Desc:       ctx.QryStr["sort_order"],
		}
	)

	if ctx.QryStr["states"] != "" {
		ft.States = strings.Split(ctx.QryStr["states"], "+")
	}

	if ctx.QryStr["stripe"] != "" {
		if strings.Contains(ctx.QryStr["stripe"], "empty") {
			ft.EmptyStripe = true
		}
		ft.StripeStatus = strings.Split(ctx.QryStr["stripe"], "+")
	}

	return offset, limit, ft
}
