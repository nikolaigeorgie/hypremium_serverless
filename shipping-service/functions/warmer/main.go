package main

import (
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	lambdaSDK "github.com/aws/aws-sdk-go/service/lambda"
)

func handler(schedule events.CloudWatchEvent) error {
	var (
		sess    = session.Must(session.NewSession())
		svc     = lambdaSDK.New(sess)
		svcname = "shipping-service-" + os.Getenv("STAGE") + "-"
		lns     = [...]string{
			"addresses_http",
			"inbound_shipments_http",
			"orders_http",
			"outbound_shipments_http",
		}
	)

	for _, v := range lns {
		out, err := svc.Invoke(&lambdaSDK.InvokeInput{
			FunctionName:   aws.String(svcname + v),
			InvocationType: aws.String("Event"),
		})
		log.Printf("warmup: %+v", *out)
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	lambda.Start(handler)
}
