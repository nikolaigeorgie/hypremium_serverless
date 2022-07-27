package main

import (
	"log"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/user"
)

func handler(se events.SNSEvent) error {
	var (
		err error
		u   user.User

		db       = schema.ConnectDB()
		m        = se.Records[0].SNS.Message
		ma       = se.Records[0].SNS.MessageAttributes
		snsTopic = se.Records[0].SNS.TopicArn
	)

	defer db.Close()

	switch {
	case strings.Contains(snsTopic, "users-publish-push"):
		u.ID = ma["user_id"].(map[string]interface{})["Value"].(string)
		t := ma["type"].(map[string]interface{})["Value"].(string)
		oStr := ma["object"].(map[string]interface{})["Value"].(string)
		o := []byte(oStr)

		if err = u.CreateAndSendNotification(db, u.ID, m, t, o); err != nil {
			log.Printf("push sns error: %v", err.Error())
		}

	// NOTE: deprecated xrelations
	// case strings.Contains(snsTopic, "addresses-xrelations"):
	// 	err = u.AppendXRelations(
	// 		db,
	// 		ma["model"].(map[string]interface{})["Value"].(string),
	// 		ma["destroy"].(map[string]interface{})["Value"].(string),
	// 		[]byte(m),
	// 	)

	case strings.Contains(snsTopic, "users-email"):
		err = u.SendEmailFromJSON(
			db,
			[]byte(m),
		)
	}

	return err
}

func main() {
	lambda.Start(handler)
}
