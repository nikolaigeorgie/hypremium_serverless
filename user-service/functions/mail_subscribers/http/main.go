package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/mail_subscriber"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// if schema.IsWarmup(request) {
	// 	return events.APIGatewayProxyResponse{}, nil
	// }
	const recaptchaURL = "https://www.google.com/recaptcha/api/siteverify"
	var (
		ms     mail_subscriber.MailSubscriber
		db     = schema.ConnectDB()
		secret = schema.GetSecret("G_RECAPTCHA_SECRET_KEY")
		rtr    = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Prefix:  "/user",
			Headers: map[string]string{
				"Access-Control-Allow-Origin":      "*",
				"Access-Control-Allow-Credentials": "true",
			},
		})
	)
	defer db.Close()

	// NOTE: POSTs
	rtr.Post("/mail_subscribers", func(ctx *router.APIGContext) {
		var err error
		var resp *http.Response
		var body []byte
		var cresp struct {
			Success bool
		}

		if resp, err = http.PostForm(recaptchaURL, url.Values{
			"secret":   {secret},
			"remoteip": {ctx.QryStr["ip"]},
			"response": {ctx.QryStr["response"]},
		}); err != nil {
			ctx.Err = err
			ctx.Status = http.StatusBadRequest
			return
		} else if body, err = ioutil.ReadAll(resp.Body); err != nil {
			ctx.Err = err
			ctx.Status = http.StatusInternalServerError
			return
		} else if err = json.Unmarshal(body, &cresp); err != nil {
			ctx.Err = err
			ctx.Status = http.StatusInternalServerError
			return
		} else if !cresp.Success {
			ctx.Err = fmt.Errorf("forbidden")
			ctx.Status = http.StatusForbidden
			return
		}

		ctx.Body, ctx.Err = ms.Create(db, ctx.Body)
		ctx.Status = http.StatusCreated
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
