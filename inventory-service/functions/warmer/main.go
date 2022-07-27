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
		svcname = "inventory-service-" + os.Getenv("STAGE") + "-"
		lns     = [...]string{
			"brands_http",
			"categories_http",
			"impressions_http",
			"listings_http",
			"products_http",
			"subcategories_http",
			"features_http",
			"releases_http",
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
