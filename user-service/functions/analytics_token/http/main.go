package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/authorizer"
	"golang.org/x/oauth2/google"
)

var tokenJSON = []byte(fmt.Sprintf(`{
  "type": "service_account",
  "project_id": "vertical-veld-209818",
  "private_key_id": "%v",
  "private_key": "%v",
  "client_email": "server-side-auth-ga@vertical-veld-209818.iam.gserviceaccount.com",
  "client_id": "%v",
  "auth_uri": "https://accounts.google.com/o/oauth2/auth",
  "token_uri": "https://accounts.google.com/o/oauth2/token",
  "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
  "client_x509_cert_url": "https://www.googleapis.com/robot/v1/metadata/x509/server-side-auth-ga%%40vertical-veld-209818.iam.gserviceaccount.com"
}`,
	schema.GetSecret("G_ANALYTICS_PRIVATE_KEY_ID"),
	schema.GetSecret("G_ANALYTICS_PRIVATE_KEY"),
	schema.GetSecret("G_ANALYTICS_CLIENT_ID"),
))

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var (
		auth = authorizer.New(nil)
		rtr  = router.NewAPIGRouter(&router.APIGRouterConfig{
			Request: &request,
			Headers: schema.DefineCORSHeaders(),
			Prefix:  "/user",
		})
	)

	rtr.Get("/analytics_token", auth.Developer, func(ctx *router.APIGContext) {
		ctx.Status = http.StatusOK
		tknsrc, err := google.JWTAccessTokenSourceFromJSON(tokenJSON, "")
		if err != nil {
			ctx.Err = err
			ctx.Status = http.StatusInternalServerError
			return
		}

		token, err := tknsrc.Token()
		if err != nil {
			ctx.Err = err
			ctx.Status = http.StatusInternalServerError
			return
		}

		respBody, err := json.Marshal(token)
		if err != nil {
			ctx.Err = err
			ctx.Status = http.StatusInternalServerError
			return
		}

		ctx.Body = respBody
	})

	return rtr.Respond(), nil
}

func main() {
	lambda.Start(handler)
}
