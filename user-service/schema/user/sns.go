package user

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ses"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/notification_log"
)

//EmailRequest is a helper struct for sending all user notification emails
type EmailRequest struct {
	SettingsType  string `json:"settings_type"`
	EmailSubject  string `json:"email_subject"`
	EmailHTMLBody string `json:"email_html_body"`
	EmailTextBody string `json:"email_text_body"`
	EmailUserID   string `json:"email_user_id"`
}

// NOTE: deprecated xrelations
// // AppendXRelations is used to append any cross-service records that belong to Listing
// func (u *User) AppendXRelations(db *gorm.DB, model string, destroy string, jsonb []byte) error {
// 	var record interface{}
// 	if err := json.Unmarshal(jsonb, &record); err != nil {
// 		return err
// 	}
//
// 	switch destroy {
// 	case "destroy":
// 		switch model {
// 		case "address":
// 			uid := record.(map[string]interface{})["user_id"].(string)
// 			aid := record.(map[string]interface{})["id"].(float64)
// 			db.Where("id = ?", uid).First(u)
// 			a := u.AddressIDs
// 			for p, v := range a {
// 				if v == int64(aid) {
// 					a = append(a[:p], a[p+1:]...)
// 					u.AddressIDs = a
// 					if err := db.Save(u).Error; err != nil {
// 						return err
// 					}
// 				}
// 			}
// 		}
//
// 	default:
// 		switch model {
// 		case "address":
// 			uid := record.(map[string]interface{})["user_id"].(string)
// 			aid := record.(map[string]interface{})["id"].(float64)
// 			db.Where("id = ?", uid).First(u)
// 			u.AddressIDs = append(u.AddressIDs, int64(aid))
// 			if err := db.Save(u).Error; err != nil {
// 				return err
// 			}
// 		}
// 	}
//
// 	return nil
// }

// CreateAndSendNotification creates an application platform endpoint then sends the specified message to a user via push.
func (u *User) CreateAndSendNotification(db *gorm.DB, id string, message string, typeString string, entity []byte) error {
	var (
		count   uint
		dtokens []string
		nls     []notification_log.NotificationLog

		nl   = &notification_log.NotificationLog{}
		sess = session.Must(session.NewSession())
		svc  = sns.New(sess)
	)

	db.Where("id = ?", id).First(u)

	nl.UserID = id
	nl.Type = typeString
	nl.Message = message
	nl.Entity.Scan(entity)
	if err := nl.Create(db); err != nil {
		return err
	}

	if !checkPushSettings(db, u.ID, typeString) {
		return nil
	}

	db.Where("user_id = ? AND viewed = ?", id, false).Find(&nls).Count(&count)

	messageMap := &map[string]interface{}{
		"default": "If you see this message contact support.",
		"APNS": fmt.Sprintf(`{"aps":{"alert":"%v","badge":%v,"content-available":1, "category":"%v"}}`,
			message, count, typeString),
		"APNS_SANDBOX": fmt.Sprintf(`{"aps":{"alert":"%v","badge":%v,"content-available":1, "category":"%v"}}`,
			message, count, typeString),
	}
	mba, _ := json.Marshal(messageMap)
	message = string(mba)

	jsonb, err := u.DeviceTokens.Value()
	if err != nil {
		return err
	} else if jsonb == nil {
		log.Printf("push sns error: no device tokens found")
		return nil
	}
	if err := json.Unmarshal(jsonb.([]byte), &dtokens); err != nil {
		return err
	}

	for _, tok := range dtokens {
		devResp, err := svc.CreatePlatformEndpoint(&sns.CreatePlatformEndpointInput{
			PlatformApplicationArn: aws.String(os.Getenv("DEV_PUSH_ARN")),
			Token:                  aws.String(tok),
		})
		prodResp, err2 := svc.CreatePlatformEndpoint(&sns.CreatePlatformEndpointInput{
			PlatformApplicationArn: aws.String(os.Getenv("PROD_PUSH_ARN")),
			Token:                  aws.String(tok),
		})
		if (err != nil) || (err2 != nil) {
			log.Printf("push sns error: %+v \nerror 2: %+v", err, err2)
		}

		_, err = svc.Publish(&sns.PublishInput{
			Message:          aws.String(string(message)),
			MessageStructure: aws.String("json"),
			TargetArn:        devResp.EndpointArn,
		})
		_, err2 = svc.Publish(&sns.PublishInput{
			Message:          aws.String(string(message)),
			MessageStructure: aws.String("json"),
			TargetArn:        prodResp.EndpointArn,
		})
		if (err != nil) || (err2 != nil) {
			log.Printf("push sns error: %+v \nerror 2: %+v", err, err2)
		}
	}
	return nil
}

type publishChargeToListingInput struct {
	ListingID       uint   `json:"listing_id"`
	OrderNumber     string `json:"order_number"`
	Price           uint   `json:"price"`
	SellerProfileID uint   `json:"seller_profile_id"`
}

func (u *User) publishChargeToListing(input *publishChargeToListingInput) {
	jsonb, _ := json.Marshal(input)
	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("USERS_PUBLISH_CHARGE_LISTING_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)

	if _, err := svc.Publish(pi); err != nil {
		log.Printf("publishUserPurchaseToListing sns error: %+v", err)
	}
}

type publishChargeToOrderInput struct {
	OrderNumber string `json:"order_number"`
	BuyerUserID string `json:"buyer_user_id"`
}

func (u *User) publishChargeToOrder(input *publishChargeToOrderInput) {
	jsonb, _ := json.Marshal(input)
	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("USERS_PUBLISH_CHARGE_ORDER_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)

	if _, err := svc.Publish(pi); err != nil {
		log.Printf("publishUserPurchaseToListing sns error: %+v", err)
	}
}

// NOTE: deprecated xrelations
// func (u *User) publishXRelations(destroy string) error {
// 	var modelMav sns.MessageAttributeValue
// 	modelMav.SetDataType("String")
// 	modelMav.SetStringValue("user")
// 	var destroyMav sns.MessageAttributeValue
// 	destroyMav.SetDataType("String")
// 	destroyMav.SetStringValue(destroy)
// 	ma := map[string]*sns.MessageAttributeValue{
// 		"model":   &modelMav,
// 		"destroy": &destroyMav,
// 	}
//
// 	jsonb, _ := json.Marshal(u)
// 	pi := &sns.PublishInput{
// 		Message:           aws.String(string(jsonb)),
// 		MessageAttributes: ma,
// 		TopicArn:          aws.String(os.Getenv("USERS_SNS")),
// 	}
//
// 	sess := session.Must(session.NewSession(&aws.Config{
// 		Region: aws.String("us-west-2"),
// 	}))
// 	svc := sns.New(sess)
// 	_, err := svc.Publish(pi)
//
// 	return err
// }

//SendEmailFromJSON Takes in an email HTML, email type, and UserID, and checks that user's settings to ensure that they have chosen to receive that type of email
func (u *User) SendEmailFromJSON(db *gorm.DB, jsonb []byte) error {
	var request EmailRequest
	if err := json.Unmarshal(jsonb, &request); err != nil {
		return err
	}
	db.Where("id = ?", request.EmailUserID).First(u)

	if !checkEmailSettings(db, u.ID, request.SettingsType) {
		return nil
	}

	var Sender = "noreply@hypremium.com"

	var Recipient = u.Email
	var Subject = request.EmailSubject
	var HTMLBody = request.EmailHTMLBody
	var TextBody = request.EmailTextBody
	var CharSet = "UTF-8"

	sess, err := session.NewSession(&aws.Config{
		Region: aws.String("us-west-2")},
	)
	svc := ses.New(sess)

	// Assemble the email.
	input := &ses.SendEmailInput{
		Destination: &ses.Destination{
			CcAddresses: []*string{},
			ToAddresses: []*string{
				aws.String(Recipient),
			},
		},
		Message: &ses.Message{
			Body: &ses.Body{
				Html: &ses.Content{
					Charset: aws.String(CharSet),
					Data:    aws.String(HTMLBody),
				},
				Text: &ses.Content{
					Charset: aws.String(CharSet),
					Data:    aws.String(TextBody),
				},
			},
			Subject: &ses.Content{
				Charset: aws.String(CharSet),
				Data:    aws.String(Subject),
			},
		},
		Source: aws.String(Sender),
	}

	_, err = svc.SendEmail(input)

	if err != nil {
		if aerr, ok := err.(awserr.Error); ok {
			switch aerr.Code() {
			case ses.ErrCodeMessageRejected:
				log.Println(ses.ErrCodeMessageRejected, aerr.Error())
			case ses.ErrCodeMailFromDomainNotVerifiedException:
				log.Println(ses.ErrCodeMailFromDomainNotVerifiedException, aerr.Error())
			case ses.ErrCodeConfigurationSetDoesNotExistException:
				log.Println(ses.ErrCodeConfigurationSetDoesNotExistException, aerr.Error())
			default:
				log.Println(aerr.Error())
			}
		} else {
			log.Println(err.Error())
		}

		return err
	}
	return nil
}

//SendEmail Takes in an email HTML, email type, and UserID, and checks that user's settings to ensure that they have chosen to receive that type of email
func (u *User) SendEmail(db *gorm.DB, request EmailRequest, skipSettingsCheck bool) error {
	db.Where("id = ?", request.EmailUserID).First(u)

	if !skipSettingsCheck {
		if !checkEmailSettings(db, u.ID, request.SettingsType) {
			return nil
		}
	}

	var Sender = "noreply@hypremium.com"

	var Recipient = u.Email
	var Subject = request.EmailSubject
	var HTMLBody = request.EmailHTMLBody
	var TextBody = request.EmailTextBody
	var CharSet = "UTF-8"

	sess, err := session.NewSession(&aws.Config{
		Region: aws.String("us-west-2")},
	)
	svc := ses.New(sess)

	// Assemble the email.
	input := &ses.SendEmailInput{
		Destination: &ses.Destination{
			CcAddresses: []*string{},
			ToAddresses: []*string{
				aws.String(Recipient),
			},
		},
		Message: &ses.Message{
			Body: &ses.Body{
				Html: &ses.Content{
					Charset: aws.String(CharSet),
					Data:    aws.String(HTMLBody),
				},
				Text: &ses.Content{
					Charset: aws.String(CharSet),
					Data:    aws.String(TextBody),
				},
			},
			Subject: &ses.Content{
				Charset: aws.String(CharSet),
				Data:    aws.String(Subject),
			},
		},
		Source: aws.String(Sender),
	}

	_, err = svc.SendEmail(input)

	if err != nil {
		if aerr, ok := err.(awserr.Error); ok {
			switch aerr.Code() {
			case ses.ErrCodeMessageRejected:
				log.Println(ses.ErrCodeMessageRejected, aerr.Error())
			case ses.ErrCodeMailFromDomainNotVerifiedException:
				log.Println(ses.ErrCodeMailFromDomainNotVerifiedException, aerr.Error())
			case ses.ErrCodeConfigurationSetDoesNotExistException:
				log.Println(ses.ErrCodeConfigurationSetDoesNotExistException, aerr.Error())
			default:
				log.Println(aerr.Error())
			}
		} else {
			log.Println(err.Error())
		}

		return err
	}
	return nil
}

func checkEmailSettings(db *gorm.DB, uid string, category string) bool {
	var us schema.UserSettings
	db.Where("user_id = ?", uid).First(&us)

	switch category {
	case "order":
		return us.EmailOrderStatus
	case "seller":
		return us.EmailSellerStatus
	case "wishlist":
		return us.EmailWishlistStatus
	case "listing":
		return us.EmailListingStatus
	case "marketing":
		return us.EmailMarketingStatus
	}

	return false
}

func checkPushSettings(db *gorm.DB, uid string, category string) bool {
	var us schema.UserSettings
	db.Where("user_id = ?", uid).First(&us)

	if !us.PushEnabled {
		return false
	}

	switch category {
	case "listing":
		return us.PushListingStatus
	case "in-stock":
		return us.PushInStockListingStatus
	case "order":
		return us.PushOrderStatus
	case "marketing":
		return us.PushMarketingStatus
	case "wishlist":
		return us.PushWishlistStatus
	case "seller_profile":
		return us.PushSellerStatus
	}
	return false
}
