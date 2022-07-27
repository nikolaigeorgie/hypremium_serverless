package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/static-service/lib/store"
)

func handler() (events.APIGatewayProxyResponse, error) {
	var str struct {
		Content string
	}

	resultS3, err := store.FetchS3("policies/terms-of-service.json")
	if err != nil {
		fmt.Println(err)
	}

	out, err := ioutil.ReadAll(resultS3.Body)
	if err != nil {
		fmt.Println(err)
	}

	err = json.Unmarshal(out, &str)
	if err != nil {
		fmt.Println(err)
	}

	return events.APIGatewayProxyResponse{
		Body:       string(str.Content),
		StatusCode: 200,
		Headers: map[string]string{
			"Content-Type": "text/html",
		},
	}, nil
}

func main() {
	lambda.Start(handler)
}
