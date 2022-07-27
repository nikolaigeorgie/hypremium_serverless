package main

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/actions"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/dynamodb"
)

func handler(schedule events.CloudWatchEvent) (err error) {
	var event int
	psc := actions.NewPurchaseService(dynamodb.NewStoreSession())

	switch {
	case strings.Contains(schedule.Resources[0], "weekly"):
		event = actions.Weekly
	case strings.Contains(schedule.Resources[0], "hourly"):
		event = actions.Hourly
	case strings.Contains(schedule.Resources[0], "daily"):
		event = actions.Daily
	}

	err = psc.IncrementAverages(event)

	return err
}

func main() {
	lambda.Start(handler)
}
