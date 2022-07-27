package address

// NOTE: deprecated xrelations
// import (
// 	"encoding/json"
// 	"os"
//
// 	"github.com/aws/aws-sdk-go/aws"
// 	"github.com/aws/aws-sdk-go/aws/session"
// 	"github.com/aws/aws-sdk-go/service/sns"
// 	"github.com/jinzhu/gorm"
// )
//
// // AppendXRelations is used to append any cross-service records that belong to Address
// func (a *Address) AppendXRelations(db *gorm.DB, model string, destroy string, jsonb []byte) error {
// 	var record interface{}
// 	if err := json.Unmarshal(jsonb, &record); err != nil {
// 		return err
// 	}
//
// 	switch destroy {
// 	case "destroy":
// 		switch model {
// 		case "user":
// 			aid := record.(map[string]interface{})["address_id"].(float64)
// 			db.First(a, uint(aid))
// 			a.UserID = ""
// 			if err := db.Save(a).Error; err != nil {
// 				return err
// 			}
// 		}
// 	default:
// 		switch model {
// 		case "user":
// 			aid := record.(map[string]interface{})["address_id"].(float64)
// 			uid := record.(map[string]interface{})["id"].(string)
// 			db.First(a, uint(aid))
// 			a.UserID = uid
// 			if err := db.Save(a).Error; err != nil {
// 				return err
// 			}
// 		}
// 	}
//
// 	return nil
// }
//
// func (a *Address) publishXRelations(destroy string) error {
// 	var modelMav sns.MessageAttributeValue
// 	modelMav.SetDataType("String")
// 	modelMav.SetStringValue("address")
// 	var destroyMav sns.MessageAttributeValue
// 	destroyMav.SetDataType("String")
// 	destroyMav.SetStringValue(destroy)
// 	ma := map[string]*sns.MessageAttributeValue{
// 		"model":   &modelMav,
// 		"destroy": &destroyMav,
// 	}
//
// 	jsonb, _ := json.Marshal(a)
// 	pi := &sns.PublishInput{
// 		Message:           aws.String(string(jsonb)),
// 		MessageAttributes: ma,
// 		TopicArn:          aws.String(os.Getenv("ADDRESSES_SNS")),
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
