package offer

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

func (o *Offer) publishOfferUpdateEmailRequest(input schema.PublishEmailRequestInput) error {
	jsonb, _ := json.Marshal(input)
	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("OFFER_EMAIL_UPDATE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (o *Offer) publishPushNotification(message string, toSeller bool, spid uint) error {
	var (
		idMav   sns.MessageAttributeValue
		typeMav sns.MessageAttributeValue
		objMav  sns.MessageAttributeValue
		jsonb   []byte
		err     error

		receiverID     = o.UserID
		receiverString = "user_id"
		topicString    = "USERS_PUSH_SNS"
		typeString     = "offer-buyer"
		ma             = map[string]*sns.MessageAttributeValue{}
		pi             = &sns.PublishInput{}

		sess = session.Must(session.NewSession(&aws.Config{
			Region: aws.String("us-west-2"),
		}))
	)

	if toSeller {
		receiverID = fmt.Sprint(spid)
		receiverString = "seller_profile_id"
		topicString = "SP_PUSH_SNS"
		typeString = "offer-seller"
	}

	jsonb, err = json.Marshal(o)
	if err != nil {
		return err
	}

	idMav.SetDataType("String")
	idMav.SetStringValue(receiverID)

	typeMav.SetDataType("String")
	typeMav.SetStringValue(typeString)

	objMav.SetDataType("String")
	objMav.SetStringValue(string(jsonb))

	ma[receiverString] = &idMav
	ma["type"] = &typeMav
	ma["object"] = &objMav

	pi.Message = aws.String(message)
	pi.MessageAttributes = ma
	pi.TopicArn = aws.String(os.Getenv(topicString))

	svc := sns.New(sess)
	_, err = svc.Publish(pi)

	return err
}
