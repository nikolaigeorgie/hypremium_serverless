package main

import (
	"fmt"
	"io/ioutil"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/static-service/lib/store"
)

func handler() (events.APIGatewayProxyResponse, error) {
	resultS3, err := store.FetchS3("settings/notification-settings.json")
	if err != nil {
		fmt.Println(err)
	}

	out, err := ioutil.ReadAll(resultS3.Body)
	if err != nil {
		fmt.Println(err)
	}

	return events.APIGatewayProxyResponse{
		Body:       string(out),
		StatusCode: 200,
	}, nil
}

func main() {
	lambda.Start(handler)
}
