package main

import (
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/actions"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/apigateway"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/dynamodb"
)

func lambdaHandler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var (
		psc = actions.NewPurchaseService(dynamodb.NewStoreSession())
		ph  = apigateway.NewPurchaseHandler(psc)
		rtr = router.NewAPIGRouter(&router.APIGRouterConfig{
			Prefix:  "/analytics",
			Request: &request,
		})
	)

	rtr.Post("/purchases", ph.CreatePurchase)
	rtr.Get("/graph_data/{id}", ph.GetGraphData)

	return rtr.Respond(), nil
}

func main() {
	lambda.Start(lambdaHandler)
}
