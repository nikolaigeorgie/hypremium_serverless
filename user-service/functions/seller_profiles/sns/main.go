package main

import (
	"log"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/seller_profile"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/user"
)

func handler(se events.SNSEvent) error {
	var (
		err  error
		u    user.User
		spID uint64

		db       = schema.ConnectDB()
		m        = se.Records[0].SNS.Message
		ma       = se.Records[0].SNS.MessageAttributes
		snsTopic = se.Records[0].SNS.TopicArn
		sp       = &seller_profile.SellerProfile{}
	)

	defer db.Close()

	switch {
	// NOTE: deprecated xrelations
	// case strings.Contains(snsTopic, "listings-xrelations"):
	// 	err = sp.AppendXRelations(
	// 		db,
	// 		ma["model"].(map[string]interface{})["Value"].(string),
	// 		ma["destroy"].(map[string]interface{})["Value"].(string),
	// 		[]byte(m),
	// 	)

	case strings.Contains(snsTopic, "seller-profiles-publish-push"):
		if spID, err = strconv.ParseUint(ma["seller_profile_id"].(map[string]interface{})["Value"].(string), 10, 32); err != nil {
			return err
		}

		t := ma["type"].(map[string]interface{})["Value"].(string)
		oStr := ma["object"].(map[string]interface{})["Value"].(string)
		o := []byte(oStr)

		sp.ID = uint(spID)
		if err = db.First(sp).Error; err != nil {
			return err
		}

		db.Model(sp).Related(&u)

		if err = u.CreateAndSendNotification(db, u.ID, m, t, o); err != nil {
			log.Printf("push sns error: %v", err)
		}

	case strings.Contains(snsTopic, "seller-profiles-publish-points"):
		if spID, err = strconv.ParseUint(ma["seller_profile_id"].(map[string]interface{})["Value"].(string), 10, 32); err != nil {
			return err
		}

		var newPoints int64
		if newPoints, err = strconv.ParseInt(m, 10, 32); err != nil {
			return err
		}

		sp.ID = uint(spID)
		if err = db.First(sp).Error; err != nil {
			return err
		}

		sp.Points += int(newPoints)
		if err = db.Save(sp).Error; err != nil {
			return err
		}
	}

	return err
}

func main() {
	lambda.Start(handler)
}
