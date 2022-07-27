package main

import (
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/qor/transition"
)

func handler() (response events.APIGatewayProxyResponse, err error) {
	db := schema.ConnectDB()
	defer db.Close()

	result := db.AutoMigrate(
		&schema.Product{},
		&schema.Listing{},
		&schema.Brand{},
		&schema.Category{},
		&schema.Feature{},
		&schema.Offer{},
		&schema.Release{},
		&schema.Subcategory{},
		&schema.Impression{},
		&transition.StateChangeLog{},
	)
	if err = result.Error; err != nil {
		return response, err
	}

	err = schema.CreateIndexes(db)

	response = events.APIGatewayProxyResponse{
		Body:       "db successfully migrated",
		StatusCode: 200,
	}
	return response, err
}

func main() {
	lambda.Start(handler)
}
