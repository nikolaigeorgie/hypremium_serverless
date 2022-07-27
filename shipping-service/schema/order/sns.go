package order

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/jinzhu/gorm"
)

// ValidateCharge is used to validate the buyer_user_id used for the charge for the given order
func (o *Order) ValidateCharge(db *gorm.DB, jsonb []byte) error {
	var (
		err error
		v   interface{}

		m  = make(map[string]interface{})
		rb struct {
			OrderNumber string `json:"order_number"`
			BuyerUserID string `json:"buyer_user_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return err

	} else if err = db.Where("order_number = ?", rb.OrderNumber).First(o).Error; err != nil {
		return err

	} else if o.UserID != rb.BuyerUserID {
		customErr := fmt.Errorf("Error with listing.ValidateCharge: the listing used for a charge doesn't match the listing in the database")
		if _, err = o.TriggerEvent(db, o.OrderNumber, "charge_invalid"); err != nil {
			return err
		}
		return customErr

	} else if v, err = o.Listing.Value(); err != nil || v == nil {
		return err

	} else if err = json.Unmarshal(v.([]byte), &m); err != nil {
		return err

	} else if err = o.publishPurchasePrice(uint(m["product_id"].(float64))); err != nil {
		return err
	}

	return nil
}

func (o *Order) issueChargeUpdate(updateType string, shouldApplySellerFee bool) error {
	var typeMav sns.MessageAttributeValue
	typeMav.SetDataType("String")
	typeMav.SetStringValue(updateType)

	var applyFeeMav sns.MessageAttributeValue
	applyFeeMav.SetDataType("String")
	applyFeeMav.SetStringValue(strconv.FormatBool(shouldApplySellerFee))


	ma := map[string]*sns.MessageAttributeValue{
		"updateType": &typeMav,
		"shouldApplySellerFee": &applyFeeMav,
	}

	jsonb, _ := json.Marshal(o)

	pi := &sns.PublishInput{
		Message:           aws.String(string(jsonb)),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv("ORDERS_UPDATE_CHARGE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (o *Order) publishPushNotification(db *gorm.DB, message string) error {
	var idMav sns.MessageAttributeValue
	idMav.SetDataType("String")
	idMav.SetStringValue(o.UserID)
	var typeMav sns.MessageAttributeValue
	typeMav.SetDataType("String")
	typeMav.SetStringValue("order")
	var objMav sns.MessageAttributeValue
	objMav.SetDataType("String")
	ojb, _ := json.Marshal(o)
	objMav.SetStringValue(string(ojb))

	ma := map[string]*sns.MessageAttributeValue{
		"user_id": &idMav,
		"type":    &typeMav,
		"object":  &objMav,
	}

	pi := &sns.PublishInput{
		Message:           aws.String(message),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv("USERS_PUSH_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (o *Order) publishStateChange(orderNumber string, state string) error {
	var lidMAV sns.MessageAttributeValue
	lidMAV.SetDataType("String")
	lidMAV.SetStringValue(orderNumber)
	ma := map[string]*sns.MessageAttributeValue{
		"order_number": &lidMAV,
	}

	pi := &sns.PublishInput{
		Message:           aws.String(state),
		MessageAttributes: ma,
		TopicArn:          aws.String(os.Getenv("ORDERS_STATE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}

func (o *Order) publishPurchasePrice(productID uint) error {
	type message struct {
		ProductID   uint
		OrderNumber string
		Price       uint
	}

	m := message{}
	m.ProductID = productID
	m.OrderNumber = o.OrderNumber
	m.Price = o.ChargeAmount

	jsonb, err := json.Marshal(&m)
	if err != nil {
		return err
	}

	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("PURCHASES_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))

	svc := sns.New(sess)
	_, err = svc.Publish(pi)

	return err
}
