package main

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/listing"
)

func handler(schedule events.CloudWatchEvent) error {
	var (
		err error
		l   listing.Listing

		db = schema.ConnectDB()
	)

	defer db.Close()

	switch {
	case strings.Contains(schedule.Resources[0], "minutely"):
		l.TimeoutReleaseHold(db)

	case strings.Contains(schedule.Resources[0], "hourly"):
		l.TimeoutShipment(db)

	case strings.Contains(schedule.Resources[0], "daily"):
		l.SetAllNewListingsCounts(db)
		l.TimeoutExpired(db)
	}

	return err
}

func main() {
	lambda.Start(handler)
}
