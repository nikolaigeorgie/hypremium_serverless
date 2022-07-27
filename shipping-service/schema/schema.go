package schema

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
	"github.com/qor/transition"
	"github.com/tidwall/sjson"

	secrets "github.com/aws/aws-sdk-go/service/secretsmanager"
	"github.com/aws/aws-sdk-go/service/sns"
	bugsnag "github.com/bugsnag/bugsnag-go"
	router "github.com/mitchelljfs/lambdarouter"
)

// Model is a base struct to be used for basic attributes
type Model struct {
	ID        uint       `json:"id" gorm:"primary_key"`
	CreatedAt time.Time  `json:"-"`
	UpdatedAt time.Time  `json:"-"`
	DeletedAt *time.Time `json:"-"`
}

// Address is the definition of the entity to be used in functions and the database
type Address struct {
	Model
	UserID           string `json:"user_id" gorm:"index"`
	Addressee        string `json:"addressee" valid:"required"`
	Email            string `json:"email" valid:"email"`
	PhoneNumber      string `json:"phone_number"`
	City             string `json:"city" valid:"required"`
	Country          string `json:"country" valid:"required"`
	Label            string `json:"label"`
	SecondaryAddress string `json:"secondary_address"`
	State            string `json:"state" gorm:"size:2" valid:"required"`
	StreetAddress    string `json:"street_address" valid:"required"`
	Zip              string `json:"zip" valid:"required"`
}

// InboundShipment is the definition of the entity to be used in functions and the database
type InboundShipment struct {
	Model
	Order               *Order  `json:"order" valid:"-"`
	OrderNumber         string  `json:"order_number" gorm:"unique;index" valid:"required"`
	OrderID             uint    `json:"order_id" gorm:"unique"` // NOTE: deprecated
	Address             Address `json:"address" valid:"-"`
	AddressID           uint    `json:"address_id" valid:"required" gorm:"index"`
	Height              float64 `json:"height"`
	Length              float64 `json:"length"`
	Width               float64 `json:"width"`
	Weight              float64 `json:"weight"`
	LabelURL            string  `json:"label_url"`
	ShippingCost        float64 `json:"shipping_cost"`
	ShippoMessage       string  `json:"shippo_messages"`
	ShippoShipmentID    string  `json:"shippo_shipment_id"`
	ShippoStatus        string  `json:"shippo_status"`
	ShippoTransactionID string  `json:"shippo_transaction_id"`
	TrackingNumber      string  `json:"tracking_number" gorm:"index"`
	TrackingURLProvider string  `json:"tracking_url_provider"`
}

// Order is the definition of the entity to be used in functions and the database
type Order struct {
	ID               uint                        `json:"id" gorm:"primary_key"` // NOTE: deprecated
	CreatedAt        time.Time                   `json:"created_at"`
	UpdatedAt        time.Time                   `json:"updated_at"`
	DeletedAt        *time.Time                  `json:"-"`
	FromOffer        bool                        `json:"from_offer"`
	OutboundShipment *OutboundShipment           `json:"outbound_shipment" valid:"-"`
	InboundShipment  *InboundShipment            `json:"inbound_shipment" valid:"-"`
	UserID           string                      `json:"user_id" valid:"required" gorm:"index"`
	Listing          postgres.Jsonb              `json:"listing"`
	OrderNumber      string                      `json:"order_number"  valid:"required" gorm:"index"`
	ChargeAmount     uint                        `json:"charge_amount" valid:"required"`
	State            string                      `json:"state"`
	StateChangeLogs  []transition.StateChangeLog `json:"state_change_logs" sql:"-"`
	SearchVector     string                      `json:"-" gorm:"type:tsvector"`
	RejectionNotes   string                      `json:"rejection_notes"`
	RejectionReason  string                      `json:"rejection_reason"`
	RejectionPhotos  postgres.Jsonb              `json:"rejection_photos" valid:"photoobjectarray"`
}

// OutboundShipment is the definition of the entity to be used in functions and the database
type OutboundShipment struct {
	Model
	Order               *Order  `json:"order" valid:"-"`
	OrderNumber         string  `json:"order_number" gorm:"unique;index" valid:"required"`
	OrderID             uint    `json:"order_id" gorm:"unique"` // NOTE: deprecated
	Address             Address `json:"address" valid:"-"`
	AddressID           uint    `json:"address_id" gorm:"index"`
	Height              float64 `json:"height"`
	Length              float64 `json:"length"`
	Width               float64 `json:"width"`
	Weight              float64 `json:"weight"`
	LabelURL            string  `json:"label_url"`
	ShippingCost        float64 `json:"shipping_cost"`
	ShippoMessage       string  `json:"shippo_messages"`
	ShippoShipmentID    string  `json:"shippo_shipment_id"`
	ShippoStatus        string  `json:"shippo_status"`
	ShippoTransactionID string  `json:"shippo_transaction_id"`
	TrackingNumber      string  `json:"tracking_number" gorm:"index"`
	TrackingURLProvider string  `json:"tracking_url_provider"`
}

// Paginator is a helper struct for paginating a given db query
type Paginator struct {
	DB     *gorm.DB
	Offset uint64
	Limit  uint64
}

//PublishOrderUpdateEmailRequestInput is used to send order update emails to the User service
type PublishOrderUpdateEmailRequestInput struct {
	SettingsType  string `json:"settings_type"`
	EmailSubject  string `json:"email_subject"`
	EmailHTMLBody string `json:"email_html_body"`
	EmailTextBody string `json:"email_text_body"`
	EmailUserID   string `json:"email_user_id"`
}

// Query executes an (optional) query on a given entity
func (p *Paginator) Query(entity interface{}) map[string]interface{} {
	query := func(db *gorm.DB, e interface{}) *gorm.DB {
		return db.Find(e)
	}

	if p.Limit <= 0 {
		p.Limit = 20
	}

	var count uint
	db := p.DB.Offset(p.Offset).Limit(p.Limit)
	db = query(db, entity)
	db.Offset(-1).Count(&count)

	return map[string]interface{}{
		"count":   count,
		"offset":  p.Offset,
		"limit":   p.Limit,
		"results": entity,
	}
}

// DefineCORSHeaders is called when filling in headers necessary for CORS
func DefineCORSHeaders() map[string]string {
	const prod = "production"
	stage := os.Getenv("STAGE")

	if stage == prod {
		return map[string]string{
			"Access-Control-Allow-Origin":      "https://panel.hypremium.com",
			"Access-Control-Allow-Credentials": "true",
		}
	}

	return map[string]string{
		"Access-Control-Allow-Origin":      "*",
		"Access-Control-Allow-Credentials": "true",
	}
}

// GetConnectionDetails retrieves database connection information
func GetConnectionDetails() (string, string) {
	var (
		err    error
		result *secrets.GetSecretValueOutput
		output string

		svc   = secrets.New(session.New())
		input = &secrets.GetSecretValueInput{
			SecretId: aws.String(os.Getenv("DB_CONNECT_ID")),
		}
		secret struct {
			Username             string
			Password             string
			Engine               string
			Host                 string
			Port                 int
			DBName               string
			DBInstanceIdentifier string
		}
	)

	result, err = svc.GetSecretValue(input)
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal([]byte(*result.SecretString), &secret)
	if err != nil {
		panic(err)
	}

	output = fmt.Sprintf("host=%v port=%v user=%v dbname=%v password=%v", secret.Host, secret.Port, secret.Username, secret.DBName, secret.Password)

	return secret.Engine, output
}

// GetSecret retrieves from Secrets Manager
func GetSecret(ev string) string {
	var (
		err    error
		result *secrets.GetSecretValueOutput
		output map[string]string

		svc   = secrets.New(session.New())
		input = &secrets.GetSecretValueInput{
			SecretId: aws.String(os.Getenv(ev)),
		}
	)

	result, err = svc.GetSecretValue(input)
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal([]byte(*result.SecretString), &output)
	if err != nil {
		panic(err)
	}

	return output[os.Getenv(ev)]
}

// ConnectDB returns a db variable to be used in functions
func ConnectDB() *gorm.DB {
	db, err := gorm.Open(GetConnectionDetails())
	if err != nil {
		panic(err)
	}

	return db
}

// ConnectTestDB returns a db variable to be used in testing functions
func ConnectTestDB() *gorm.DB {
	db, err := gorm.Open("postgres", "port=5432 dbname=hp-shipping-service sslmode=disable")
	if err != nil {
		panic(err)
	}
	return db
}

//ErrorReporting sends any potential errors to bugsnag for analysis
func ErrorReporting(ctx *router.APIGContext) {
	if ctx.Err != nil {
		var userID string
		if len(ctx.Request.RequestContext.Authorizer) > 0 {
			userID = ctx.Request.RequestContext.Authorizer["claims"].(map[string]interface{})["cognito:username"].(string)
		} else {
			userID = "Public Endpoint"
		}
		jsonb, _ := json.Marshal(ctx.Request)
		bugsnag.Notify(ctx.Err,
			bugsnag.User{Id: userID},
			bugsnag.MetaData{
				"Body": {
					"Value": string(ctx.Body),
				},
				"Request": {
					"Value": string(jsonb),
				},
			})
	}
}

// IsWarmup checks to see if the invokation is that of a warmer-upper
func IsWarmup(request events.APIGatewayProxyRequest) bool {
	if request.Path == "" {
		log.Printf("warmup: %+v", request)
		return true
	}
	return false
}

// PreventChanges checks incoming request bodies to ensure that given fields remain unchanged
func PreventChanges(jsonb []byte, fields []string) ([]byte, error) {
	var (
		jsonS string
		err   error
	)

	jsonS = string(jsonb)
	for _, field := range fields {
		jsonS, err = sjson.Delete(jsonS, field)
		if err != nil {
			return nil, err
		}
	}

	return []byte(jsonS), err
}

//PublishOrderUpdateEmailRequest is used to send the sns message to trigger an email
func PublishOrderUpdateEmailRequest(input PublishOrderUpdateEmailRequestInput) error {
	jsonb, _ := json.Marshal(input)
	pi := &sns.PublishInput{
		Message:  aws.String(string(jsonb)),
		TopicArn: aws.String(os.Getenv("ORDERS_EMAIL_UPDATE_SNS")),
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-west-2"),
	}))
	svc := sns.New(sess)
	_, err := svc.Publish(pi)

	return err
}
