package main

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/actions"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/dynamodb"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

func handler(se events.SNSEvent) error {
	var (
		err error

		psc      = actions.NewPurchaseService(dynamodb.NewStoreSession())
		m        = se.Records[0].SNS.Message
		snsTopic = se.Records[0].SNS.TopicArn
	)

	switch {
	case strings.Contains(snsTopic, "purchases-price"):
		p := &types.Purchase{}
		type message struct {
			ProductID   uint
			OrderNumber string
			Price       uint
		}

		msg := message{}
		err = json.Unmarshal([]byte(m), &msg)
		if err != nil {
			return err
		}

		p.ProductID = uint64(msg.ProductID)
		p.OrderNumber = msg.OrderNumber
		p.Price = uint64(msg.Price)
		p.Time = time.Now()

		err = psc.Create(p)
		if err != nil {
			return err
		}
	}

	return err
}

func main() {
	lambda.Start(handler)
}
