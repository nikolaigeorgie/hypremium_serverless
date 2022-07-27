package schema

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	secrets "github.com/aws/aws-sdk-go/service/secretsmanager"
	bugsnag "github.com/bugsnag/bugsnag-go"
	"github.com/disintegration/imaging"
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
	"github.com/lib/pq"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/qor/transition"
	"github.com/tidwall/sjson"
)

// NotificationLog is the definition of the entity to be used in functions and the database
type NotificationLog struct {
	ID        uint           `json:"id" gorm:"primary_key"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt *time.Time     `json:"deleted_at"`
	Type      string         `json:"type"`
	Message   string         `json:"message"`
	UserID    string         `json:"user_id" gorm:"index"`
	Entity    postgres.Jsonb `json:"entity"`
	Viewed    bool           `json:"viewed"`
	Touched   bool           `json:"touched"`
}

// SellerProfile is the definition of the entity to be used in functions and the database
type SellerProfile struct {
	ID                        uint                        `json:"id" gorm:"primary_key"`
	CreatedAt                 time.Time                   `json:"created_at"`
	UpdatedAt                 time.Time                   `json:"updated_at"`
	DeletedAt                 *time.Time                  `json:"deleted_at"`
	ListingIDs                pq.Int64Array               `json:"listing_ids" gorm:"type:integer[]"`
	User                      *User                       `json:"user" valid:"-"`
	UserID                    string                      `json:"user_id" gorm:"unique;index"`
	AddressID                 uint                        `json:"address_id" valid:"required" gorm:"index"`
	AutoAllow                 bool                        `json:"auto_allow"`
	BusinessName              string                      `json:"business_name"`
	LegalName                 string                      `json:"legal_name" valid:"required"`
	Points                    int                         `json:"points" gorm:"DEFAULT:0"`
	Gender                    uint                        `json:"gender" valid:"required"`
	RefreshedTokens           bool                        `json:"refreshed_tokens"`
	StripeUserID              string                      `json:"stripe_user_id,omitempty" gorm:"index"`
	StripeVerificationStatus  string                      `json:"stripe_verification_status" gorm:"index"`
	StripeVerificationDetails string                      `json:"stripe_verification_details"`
	StripeProvidedLast4SSN    bool                        `json:"stripe_provided_last4_ssn"`
	StripeProvidedFullSSN     bool                        `json:"stripe_provided_full_ssn"`
	StripeProvidedIDFront     bool                        `json:"stripe_provided_id_front"`
	StripeProvidedIDBack      bool                        `json:"stripe_provided_id_back"`
	StripeProvidedTaxID       bool                        `json:"stripe_provided_tax_id"`
	StripeFieldsNeeded        pq.StringArray              `json:"stripe_fields_needed" gorm:"type:text[]"`
	StripeFieldsDueBy         time.Time                   `json:"stripe_fields_due_by"`
	AuthenticatedBalance      int                         `json:"authenticated_balance" gorm:"DEFAULT:0"`
	UnauthenticatedBalance    int                         `json:"unauthenticated_balance" gorm:"DEFAULT:0"`
	TopPlatform               string                      `json:"top_platform"`
	TopPlatformUsername       string                      `json:"top_platform_username"`
	State                     string                      `json:"state" gorm:"index"`
	StateChangeLogs           []transition.StateChangeLog `json:"state_change_logs" sql:"-"`
	SearchVector              string                      `json:"-" gorm:"type:tsvector"`
	VacationMode              bool                        `json:"vacation_mode"`
}

// TransactionLog is the definition of the entity to be used in functions and the database
type TransactionLog struct {
	ID                           uint           `json:"id" gorm:"primary_key"`
	CreatedAt                    time.Time      `json:"created_at"`
	UpdatedAt                    time.Time      `json:"updated_at"`
	DeletedAt                    *time.Time     `json:"deleted_at"`
	Authenticated                bool           `json:"authenticated"`
	StripeAvailable              bool           `json:"stripe_available"`
	Refunded                     bool           `json:"refunded"`
	Rejected                     bool           `json:"rejected"`
	FeeApplied                   bool           `json:"fee_applied"`
	Cancelled                    bool           `json:"cancelled"`
	FeeAmount                    uint           `json:"fee_amount"`
	OrderNumber                  string         `json:"order_number" gorm:"index"`
	UserID                       string         `json:"user_id" gorm:"index"`
	Type                         string         `json:"type"`
	Amount                       int            `json:"amount"`
	StripeChargeID               string         `json:"stripe_charge_id"`
	DestinationID                string         `json:"destination_id"`
	RefundedAt                   *time.Time     `json:"refunded_at"`
	AuthenticatedAt              *time.Time     `json:"authenticated_at"`
	AvailableAt                  *time.Time     `json:"available_at"`
	RejectedAt                   *time.Time     `json:"rejected_at"`
	FeeAppliedAt                 *time.Time     `json:"fee_applied_at"`
	CancelledAt                  *time.Time     `json:"cancelled_at"`
	BeforeAuthAndAvailableAuth   int            `json:"before_available_auth"`
	BeforeAuthAndAvailableUnauth int            `json:"before_available_unauth"`
	AfterAuthAndAvailableAuth    int            `json:"after_available_auth"`
	AfterAuthAndAvailableUnauth  int            `json:"after_available_unauth"`
	BeforeRefundedAuth           int            `json:"before_refunded_auth"`
	BeforeRefundedUnauth         int            `json:"before_refunded_unauth"`
	AfterRefundedAuth            int            `json:"after_refunded_auth"`
	AfterRefundedUnauth          int            `json:"after_refunded_unauth"`
	BeforeSaleUnauth             int            `json:"before_sale_unauth"`
	AfterSaleUnauth              int            `json:"after_sale_unauth"`
	BeforePayoutAuth             int            `json:"before_payout_auth"`
	AfterPayoutAuth              int            `json:"after_payout_auth"`
	BeforeFeeAuth                int            `json:"before_fee_auth"`
	AfterFeeAuth                 int            `json:"after_fee_auth"`
	Listing                      postgres.Jsonb `json:"listing"`
}

// User is the definition of the entity to be used in functions and the database
type User struct {
	ID                string            `json:"id" gorm:"primary_key"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	DeletedAt         *time.Time        `json:"deleted_at"`
	Avatar            string            `json:"avatar"`
	AvatarOriginal    string            `json:"avatar_original"`
	AvatarThumb       string            `json:"avatar_thumb"`
	AddressIDs        pq.Int64Array     `json:"address_ids" gorm:"type:integer[]"` // NOTE: deprecated cycle
	DefaultAddressID  uint              `json:"default_address_id" gorm:"index"`
	FavoriteIDs       pq.Int64Array     `json:"favorite_ids" gorm:"type:integer[]"`
	BrandIDs          pq.Int64Array     `json:"brand_ids" gorm:"type:integer[]"`
	UserSettings      *UserSettings     `json:"user_settings" valid:"-"`
	SellerProfile     *SellerProfile    `json:"seller_profile" valid:"-"`
	NotificationLogs  []NotificationLog `json:"notification_logs"`
	DOB               time.Time         `json:"dob,omitempty"`
	Email             string            `json:"email" valid:"required"`
	PhoneNumber       string            `json:"phone_number"`
	FullName          string            `json:"full_name"`
	PreferredUsername string            `json:"preferred_username"`
	ClothingSize      string            `json:"clothing_size"`
	PantSize          string            `json:"pant_size"`
	ShoeSize          string            `json:"shoe_size"`
	StripeCustomerID  string            `json:"stripe_customer_id" gorm:"index"`
	DefaultCardID     string            `json:"default_card_id"`
	DeviceTokens      postgres.Jsonb    `json:"device_tokens,omitempty"`
	SearchVector      string            `json:"-" gorm:"type:tsvector"`
}

// UserSettings is the definition of the entity to be used in functions and the database
type UserSettings struct {
	ID                       uint       `json:"id" gorm:"primary_key"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
	DeletedAt                *time.Time `json:"deleted_at"`
	User                     *User      `json:"user" valid:"-"`
	UserID                   string     `json:"user_id" valid:"required" gorm:"index"`
	EmailOrderStatus         bool       `json:"email_order_status"`
	EmailSellerStatus        bool       `json:"email_seller_status"`
	EmailWishlistStatus      bool       `json:"email_wishlist_status"`
	EmailMarketingStatus     bool       `json:"email_marketing_status"`
	EmailListingStatus       bool       `json:"email_listing_status"`
	PushEnabled              bool       `json:"push_enabled"`
	PushOrderStatus          bool       `json:"push_order_status"`
	PushSellerStatus         bool       `json:"push_seller_status"`
	PushWishlistStatus       bool       `json:"push_wishlist_status"`
	PushMarketingStatus      bool       `json:"push_marketing_status"`
	PushListingStatus        bool       `json:"push_listing_status"`
	PushInStockListingStatus bool       `json:"push_in_stock_listing_status"`
}

// MailSubscriber ...
type MailSubscriber struct {
	ID        uint       `json:"id" gorm:"primary_key"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
	Email     string     `json:"email" gorm:"unique"`
}

// Paginator is a helper struct for paginating a given db query
type Paginator struct {
	DB     *gorm.DB
	Offset uint64
	Limit  uint64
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

// OptimizeImage is used to create the optimized photos, which will be uploaded individually in the UploadImage function its called in.
func OptimizeImage(img image.Image) map[string]image.Image {
	formats := map[string]int{
		"iphone": 500,
		"thumb":  200,
	}

	optimized := map[string]image.Image{
		"original": img,
	}

	for k, v := range formats {
		optimized[k] = imaging.Resize(img, v, 0, imaging.Lanczos)
	}

	return optimized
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

// HideFields will hide a seller profiles fields.
func (sp *SellerProfile) HideFields() {
	sp.StripeUserID = ""
}

// HideFields will hide a users fields.
func (u *User) HideFields() {
	u.DefaultCardID = ""
	u.StripeCustomerID = ""
}
