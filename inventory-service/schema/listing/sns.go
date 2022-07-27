package listing

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// ValidateCharge validates and error handles a charge for a purchase
func (l *Listing) ValidateCharge(db *gorm.DB, jsonb []byte) error {
	var (
		err error
		rb  struct {
			ListingID       uint   `json:"listing_id"`
			OrderNumber     string `json:"order_number"`
			Price           uint   `json:"price"`
			SellerProfileID uint   `json:"seller_profile_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return err

	} else if err = db.Where("order_number = ?", rb.OrderNumber).First(l, rb.ListingID).Error; err != nil {
		return err

	} else if rb.Price == 0 {
		if _, err = l.TriggerEvent(db, strconv.FormatUint(uint64(l.ID), 10), "charge_failed"); err != nil {
			return err
		}

	} else if l.AskingPrice != rb.Price || l.SellerProfileID != rb.SellerProfileID {
		customErr := fmt.Errorf("Error with listing.ValidateCharge: the listing used for a charge doesn't match the listing in the database")
		if _, err = l.TriggerEvent(db, string(l.ID), "charge_invalid"); err != nil {
			return err
		}
		return customErr
	}

	return nil
}

func (l *Listing) publishListingUpdateEmailRequest(input schema.PublishEmailRequestInput) error {
	jsonb, _ := json.Marshal(input)
	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("LISTINGS_EMAIL_UPDATE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (l *Listing) publishDealsUpdate() error {
	var (
		err     error
		jsonb   []byte
		message struct {
			ProductID uint
			Price     uint
			Product   *schema.Product
		}
	)

	message.ProductID = l.ProductID
	message.Price = l.AskingPrice
	message.Product = l.Product

	jsonb, err = json.Marshal(message)
	if err != nil {
		return err
	}

	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("DEALS_UPDATE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))

	svc := sns.New(sess)
	_, err = svc.Publish(pi)

	return err
}

// PublishOrderCreationInput is the input for PublishOrderCreation.
// AddressID is the id of the buyers address. UserID is the user id of the buyer.
// ChargeAmount is the amount to be charge and then verified with the order and
// listing. OrderNumber is the order number generated from the listing that was
// purchased. FromOffer determines the value of the bool FromOffer on the order.
type PublishOrderCreationInput struct {
	AddressID    uint   `json:"address_id"`
	UserID       string `json:"user_id"`
	ChargeAmount uint   `json:"charge_amount"`
	OrderNumber  string `json:"order_number"`
	FromOffer    bool   `json:"from_offer"`
}

// PublishOrderCreation will take the input provided and create a new order in
// the shipping-service with that information. The parameter in is a
// PublishOrderCreationInput.
func (l *Listing) PublishOrderCreation(in PublishOrderCreationInput) error {
	var listingMAV sns.MessageAttributeValue
	var categoryMAV sns.MessageAttributeValue
	var sizeInfo struct {
		Category    string `json:"category"`
		Subcategory string `json:"subcategory"`
		Size        string `json:"size"`
	}

	sizeInfo.Category = l.Product.Subcategory.Category.Name
	sizeInfo.Subcategory = l.Product.Subcategory.Name
	sizeInfo.Size = l.Size

	listingMAV.SetDataType("String")
	categoryMAV.SetDataType("String")
	ljsonb, _ := json.Marshal(l)
	cjsonb, _ := json.Marshal(&sizeInfo)
	categoryMAV.SetStringValue(string(cjsonb))
	listingMAV.SetStringValue(string(ljsonb))

	ma := map[string]*sns.MessageAttributeValue{
		"listing":  &listingMAV,
		"category": &categoryMAV,
	}

	jsonb, _ := json.Marshal(in)
	pi := &sns.PublishInput{
		Message:           aws.String(string(jsonb)),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv("LISTINGS_CREATE_ORDER_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))

	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (l *Listing) publishPointChange(points int) error {
	var spidMav sns.MessageAttributeValue
	spidMav.SetDataType("String")
	spidMav.SetStringValue(strconv.FormatUint(uint64(l.SellerProfileID), 10))

	message := strconv.Itoa(points)
	ma := map[string]*sns.MessageAttributeValue{
		"seller_profile_id": &spidMav,
	}

	pi := &sns.PublishInput{
		Message:           aws.String(message),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv("SP_POINT_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (l *Listing) publishPushNotification(message string, toUser bool, userID string) error {
	receiverID := strconv.FormatUint(uint64(l.SellerProfileID), 10)
	notificationType := "listing"
	receiverType := "seller_profile_id"
	TopicType := "SP_PUSH_SNS"
	if toUser {
		receiverID = userID
		notificationType = "in-stock"
		receiverType = "user_id"
		TopicType = "USERS_PUSH_SNS"
	}

	var idMav sns.MessageAttributeValue
	idMav.SetDataType("String")
	idMav.SetStringValue(receiverID)
	var typeMav sns.MessageAttributeValue
	typeMav.SetDataType("String")
	typeMav.SetStringValue(notificationType)
	var objMav sns.MessageAttributeValue
	objMav.SetDataType("String")

	ljb, _ := json.Marshal(l)
	objMav.SetStringValue(string(ljb))

	ma := map[string]*sns.MessageAttributeValue{
		receiverType: &idMav,
		"type":       &typeMav,
		"object":     &objMav,
	}

	pi := &sns.PublishInput{
		Message:           aws.String(message),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv(TopicType)),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (l *Listing) publishStateChange(orderNumber string, state string) error {
	var oidMAV sns.MessageAttributeValue
	oidMAV.SetDataType("String")
	oidMAV.SetStringValue(orderNumber)
	ma := map[string]*sns.MessageAttributeValue{
		"order_number": &oidMAV,
	}

	pi := &sns.PublishInput{
		Message:           aws.String(state),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv("LISTINGS_STATE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

// NOTE: deprecated xrelations
// func (l *Listing) publishXRelations(destroy string) error {
// 	var modelMav sns.MessageAttributeValue
// 	modelMav.SetDataType("String")
// 	modelMav.SetStringValue("listing")
// 	var destroyMav sns.MessageAttributeValue
// 	destroyMav.SetDataType("String")
// 	destroyMav.SetStringValue(destroy)
// 	ma := map[string]*sns.MessageAttributeValue{
// 		"model":   &modelMav,
// 		"destroy": &destroyMav,
// 	}
//
// 	jsonb, _ := json.Marshal(l)
// 	pi := &sns.PublishInput{
// 		Message:           aws.String(string(jsonb)),
// 		MessageAttributes: ma,
// 		TopicArn:          aws.String(os.Getenv("LISTINGS_SNS")),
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
