package main

import (
	"context"
	"encoding/json"
	"log"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/brand"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/category"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/feature"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/product"
)

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	var uniqueEvents = map[string]bool{}
	ec := schema.NewElastiCache(false)
	defer ec.Close()

	for _, message := range sqsEvent.Records {
		var (
			payload              = message.MessageAttributes["payload"].BinaryValue
			ukey                 = message.Body + string(payload)
			ignoreRecentCheck, _ = strconv.ParseBool(*message.MessageAttributes["ignoreRecentCheck"].StringValue)
		)

		if !uniqueEvents[ukey] {
			if !ignoreRecentCheck && ec.EventWroteRecently(ukey) {
				continue
			}

			switch message.Body {
			case "brands":
				if _, err := brand.AllBrandsCacheReadThrough(); err != nil {
					log.Printf("Error with brands queued readthrough: %v", err)
				}

			case "categories":
				if _, err := category.AllCategoriesCacheReadThrough(); err != nil {
					log.Printf("Error with brands queued readthrough: %v", err)
				}

			case "features":
				if _, err := feature.AllFeaturesCacheReadThrough(); err != nil {
					log.Printf("Error with brands queued readthrough: %v", err)
				}

			case "cheapest_listings":
				var in product.CheapestListingsCacheInput
				if err := json.Unmarshal(payload, &in); err != nil {
					log.Printf("Error with cheapest_listings queued readthrough: %v", err)
				} else if _, err := product.CheapestListingsCacheReadThrough(in); err != nil {
					log.Printf("Error with cheapest_listings queued readthrough: %v", err)
				}

			case "highest_offers":
				var in product.HighestOffersReadThroughInput
				if err := json.Unmarshal(payload, &in); err != nil {
					log.Printf("Error with highest_offers queued readthrough: %v", err)
				} else if _, err := product.HighestOffersReadThrough(in); err != nil {
					log.Printf("Error with highest_offers queued readthrough: %v", err)
				}

			case "products_filter":
				var in product.FilterCacheInput
				if err := json.Unmarshal(payload, &in); err != nil {
					log.Printf("Error with product_filters queued readthrough: %v", err)
				} else if _, err := product.FilterCacheReadThrough(in); err != nil {
					log.Printf("Error with product_filters queued readthrough: %v", err)
				}
			}
		}
		uniqueEvents[ukey] = true
	}
	return nil
}

func main() {
	lambda.Start(handler)
}
