package main

import (
	"io/ioutil"
	"net/http"
	"net/url"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
)

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	const recaptchaURL = "https://www.google.com/recaptcha/api/siteverify"
	secret := schema.GetSecret("G_RECAPTCHA_SECRET_KEY")
	rtr := router.NewAPIGRouter(&router.APIGRouterConfig{
		Request: &request,
		Prefix:  "/user",
		Headers: map[string]string{
			"Access-Control-Allow-Origin":      "*",
			"Access-Control-Allow-Credentials": "true",
		},
	})

	rtr.Post("/recaptcha/{response}", func(ctx *router.APIGContext) {
		var err error
		var resp *http.Response
		ctx.Status = http.StatusOK

		if resp, err = http.PostForm(recaptchaURL, url.Values{
			"secret":   {secret},
			"remoteip": {ctx.QryStr["ip"]},
			"response": {ctx.Path["response"]},
		}); err != nil {
			ctx.Err = err
			ctx.Status = http.StatusBadRequest
		} else if ctx.Body, err = ioutil.ReadAll(resp.Body); err != nil {
			ctx.Err = err
			ctx.Status = http.StatusInternalServerError
		}
	})

	return rtr.Respond(), nil
}

func main() {
	lambda.Start(handler)
}
