package main

import (
	"encoding/json"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/actions"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/dynamodb"
)

func handler(se events.SNSEvent) error {
	var (
		err      error
		ss       = dynamodb.NewStoreSession()
		dsc      = actions.NewDealService(ss, ss)
		m        = se.Records[0].SNS.Message
		snsTopic = se.Records[0].SNS.TopicArn
	)

	switch {
	case strings.Contains(snsTopic, "deals-update"):
		var msg struct {
			ProductID uint
			Price     uint
			Product   map[string]interface{}
		}

		err = json.Unmarshal([]byte(m), &msg)
		if err != nil {
			return err
		}

		err = dsc.Calculate(msg.ProductID, msg.Price, msg.Product)
		return err
	}

	return nil
}

func main() {
	lambda.Start(handler)
}
