package main

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/listing"
)

func handler(se events.SNSEvent) error {
	var (
		err error
		l   listing.Listing

		db       = schema.ConnectDB()
		m        = se.Records[0].SNS.Message
		ma       = se.Records[0].SNS.MessageAttributes
		snsTopic = se.Records[0].SNS.TopicArn
	)

	defer db.Close()

	switch {
	case strings.Contains(snsTopic, "orders-state"):
		err = l.SetStateByOrderState(
			db,
			ma["order_number"].(map[string]interface{})["Value"].(string),
			m,
		)

	case strings.Contains(snsTopic, "users-publish-charge-listing"):
		err = l.ValidateCharge(
			db,
			[]byte(m),
		)
	}

	return err
}

func main() {
	lambda.Start(handler)
}
