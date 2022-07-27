package main

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/transaction_log"
)

func handler(schedule events.CloudWatchEvent) error {
	var (
		err error
		tl  = transaction_log.TransactionLog{}
		db  = schema.ConnectDB()
	)
	defer db.Close()

	switch {
	case strings.Contains(schedule.Resources[0], "daily"):
		err = tl.ProcessAllPendingLogs(db)
	}

	return err
}

func main() {
	lambda.Start(handler)
}
