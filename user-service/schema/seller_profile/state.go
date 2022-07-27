package seller_profile

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/cognitoidentityprovider"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/user"
	"github.com/qor/transition"
)

// GetState get current state from
func (sp SellerProfile) GetState() string {
	return sp.State
}

// SetState set state to Stater, just set, won't save it into database
func (sp *SellerProfile) SetState(name string) {
	sp.State = name
}

// TriggerEvent is used to trigger a state machine event for this entity.
func (sp *SellerProfile) TriggerEvent(db *gorm.DB, idString string, event string) ([]byte, error) {
	spsm := initStates()
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Preload("User").First(sp, id)
	if err = spsm.Trigger(event, sp, db); err != nil {
		return nil, err
	}

	if err := db.Save(sp).Error; err != nil {
		return nil, err
	}

	sp.HideFields()
	if sp.User != nil {
		sp.User.HideFields()
	}
	jsonb, _ := json.Marshal(sp)

	return jsonb, nil
}

func initStates() *transition.StateMachine {
	spsm := transition.New(&SellerProfile{})

	spsm.Initial("pending")
	spsm.State("approved").Enter(func(sp interface{}, db *gorm.DB) error {
		var u user.User
		spi := sp.(*SellerProfile)
		if err := spi.addUserToSellerGroup(); err != nil {
			return err
		}

		spjb, _ := json.Marshal(spi)
		db.Model(spi).Related(&u)

		if err := u.CreateAndSendNotification(db, u.ID, "Congratulations, you have been approved to be a seller.", "seller_profile", spjb); err != nil {
			log.Printf("push sns error: %v", err)
		}

		return nil
	})
	spsm.State("rejected")

	spsm.Event("approve").To("approved").From("pending").
		After(sendSellerUpdateEmail())
	spsm.Event("reject").To("rejected").From("pending").
		After(sendSellerUpdateEmail())
	spsm.Event("reapply").To("pending").From("rejected")
	return spsm
}

func (sp *SellerProfile) addUserToSellerGroup() error {
	sess := session.Must(session.NewSession())
	cip := cognitoidentityprovider.New(sess)

	_, err := cip.AdminAddUserToGroup(&cognitoidentityprovider.AdminAddUserToGroupInput{
		GroupName:  aws.String("Seller"),
		UserPoolId: aws.String(os.Getenv("USERPOOL_ID")),
		Username:   aws.String(sp.UserID),
	})
	if err != nil {
		return err
	}

	return nil
}

func sendSellerUpdateEmail() func(sp interface{}, db *gorm.DB) error {
	return func(sp interface{}, db *gorm.DB) (err error) {
		var (
			email    user.EmailRequest
			body     string
			subject  string
			cleanDB1 = db
			cleanDB2 = db

			spi = sp.(*SellerProfile)
			u   user.User
			// price = float64(li.AskingPrice)
		)

		cleanDB1 = cleanDB1.Table("users").Where("id = ?", spi.UserID).First(&u)

		switch spi.State {
		case "approved":
			body = fmt.Sprintf(sellerApproved)
			subject = "You have been approved as a seller on Hypremium."

		case "rejected":
			body = fmt.Sprintf(sellerRejected, u.FullName)
			subject = "Your application to become a seller on Hypremium has been rejected"
		}

		email.EmailSubject = subject
		email.EmailUserID = spi.UserID
		email.EmailHTMLBody = body
		email.SettingsType = "seller"

		u.SendEmail(cleanDB2, email, false)
		return err
	}
}

func (sp *SellerProfile) preloadStateLog(db *gorm.DB) {
	scl := transition.GetStateChangeLogs(&sp, db)
	sp.StateChangeLogs = scl
}
