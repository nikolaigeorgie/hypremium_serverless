package main

import (
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/qor/transition"
)

func handler() (events.APIGatewayProxyResponse, error) {
	var err error
	db := schema.ConnectDB()
	defer db.Close()

	result := db.AutoMigrate(
		&schema.NotificationLog{},
		&schema.TransactionLog{},
		&schema.SellerProfile{},
		&schema.UserSettings{},
		&schema.User{},
		&schema.MailSubscriber{},
		&transition.StateChangeLog{},
	)
	if result.Error != nil {
		err = result.Error
	}

	return events.APIGatewayProxyResponse{
		Body:       "db successfully migrated",
		StatusCode: 200,
	}, err
}

func main() {
	lambda.Start(handler)
}
