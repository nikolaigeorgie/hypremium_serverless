package main

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/order"
)

func handler(se events.SNSEvent) error {
	var (
		err error
		o   order.Order

		db       = schema.ConnectDB()
		m        = se.Records[0].SNS.Message
		ma       = se.Records[0].SNS.MessageAttributes
		snsTopic = se.Records[0].SNS.TopicArn
	)

	defer db.Close()

	switch {
	case strings.Contains(snsTopic, "listings-state"):
		err = o.SetStateByListingState(
			db,
			ma["order_number"].(map[string]interface{})["Value"].(string),
			m,
		)

	case strings.Contains(snsTopic, "users-publish-charge-order"):
		err = o.ValidateCharge(db, []byte(m))

	case strings.Contains(snsTopic, "listings-create-order"):
		_, err = o.Create(
			db,
			[]byte(m),
			[]byte(ma["listing"].(map[string]interface{})["Value"].(string)),
			[]byte(ma["category"].(map[string]interface{})["Value"].(string)),
		)
	}

	return err
}

func main() {
	lambda.Start(handler)
}
