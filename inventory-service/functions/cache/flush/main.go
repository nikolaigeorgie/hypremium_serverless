package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

func main() {
	ec := schema.NewElastiCache(false)
	lambda.Start(ec.Flush)
}
