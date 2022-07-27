package main

import (
	"log"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/transaction_log"
)

func handler(se events.SNSEvent) error {
	var (
		err error

		tl       = &transaction_log.TransactionLog{}
		db       = schema.ConnectDB()
		m        = se.Records[0].SNS.Message
		ma       = se.Records[0].SNS.MessageAttributes
		snsTopic = se.Records[0].SNS.TopicArn
	)

	defer db.Close()
	log.Print("main.go")
	switch {
	case strings.Contains(snsTopic, "orders-update-charge"):
		switch ma["updateType"].(map[string]interface{})["Value"].(string) {
		case "refund":
			shouldApplySellerFee, err := strconv.ParseBool(ma["shouldApplySellerFee"].(map[string]interface{})["Value"].(string))
			if err != nil {
				return err
			}
			_, err = tl.RefundCharge(db, []byte(m), shouldApplySellerFee)
		case "authenticate":
			err = tl.AuthenticateCharge(db, []byte(m))
		}
	}

	return err
}

func main() {
	lambda.Start(handler)
}
