package main

import (
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/actions"
	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/apigateway"
	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/dynamodb"
)

func lambdaHandler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	rtr := router.NewAPIGRouter(&router.APIGRouterConfig{
		Prefix:  "/integration",
		Request: &request,
	})

	ipts := dynamodb.NewIntegrationProfilesTableSession()
	ips := actions.IntegrationProfileService{IntegrationProfileStorer: ipts}
	iph := apigateway.IntegrationProfileHandler{IntegrationProfileActions: &ips}

	rtr.Post("/integration-profiles", iph.CreateIntegrationProfile)
	rtr.Get("/integration-profiles/{id}", iph.GetIntegrationProfile)
	rtr.Put("/integration-profiles", iph.PutIntegrationProfile)
	rtr.Delete("/integration-profiles/{id}", iph.DeleteIntegrationProfile)

	return rtr.Respond(), nil
}

func main() {
	lambda.Start(lambdaHandler)
}
