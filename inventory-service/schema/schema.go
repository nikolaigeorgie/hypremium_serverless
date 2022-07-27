package schema

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	secrets "github.com/aws/aws-sdk-go/service/secretsmanager"
	bugsnag "github.com/bugsnag/bugsnag-go"
	"github.com/disintegration/imaging"
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres" // this blank import is for the postgres gorm dialect
	"github.com/lib/pq"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/qor/transition"
	"github.com/tidwall/sjson"
)

// Model is a base struct to be used for basic attributes
type Model struct {
	ID        uint       `json:"id" gorm:"primary_key"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-"`
}

// Brand is the definition of the entity to be used in functions and the database
type Brand struct {
	Model
	Active           bool         `json:"active" gorm:"DEFAULT:true"`
	ColorHex         string       `json:"color_hex" valid:"required"`
	Impressions      []Impression `json:"impressions"`
	Logo             string       `json:"logo" valid:"required,url"`
	LogoBadge        string       `json:"logo_badge" valid:"required,url"`
	LogoBlack        string       `json:"logo_black" valid:"required,url"`
	LogoWhite        string       `json:"logo_white" valid:"required,url"`
	LogoCircle       string       `json:"logo_circle" valid:"required,url"`
	Name             string       `json:"name" valid:"required"`
	ProductPhoto     string       `json:"product_photo" valid:"url"`
	Products         []Product    `json:"products"`
	Position         uint         `json:"position"`
	TotalNewListings uint         `json:"total_new_listings" gorm:"DEFAULT:0"`
	TotalViews       uint         `json:"total_views" gorm:"DEFAULT:0"`
	DailyViews       uint         `json:"daily_views" gorm:"DEFAULT:0"`
	WeeklyViews      uint         `json:"weekly_views" gorm:"DEFAULT:0"`
}

// Category is the definition of the entity to be used in functions and the database
type Category struct {
	Model
	Impressions      []Impression  `json:"impressions"`
	Name             string        `json:"name" valid:"required"`
	Photo            string        `json:"photo" valid:"required,url"`
	PhotoOriginal    string        `json:"photo_original" valid:"required,url"`
	PhotoThumb       string        `json:"photo_thumb" valid:"required,url"`
	Position         uint          `json:"position"`
	Subcategories    []Subcategory `json:"subcategories"`
	TotalNewListings uint          `json:"total_new_listings" gorm:"DEFAULT:0"`
	TotalViews       uint          `json:"total_views" gorm:"DEFAULT:0"`
	DailyViews       uint          `json:"daily_views" gorm:"DEFAULT:0"`
	WeeklyViews      uint          `json:"weekly_views" gorm:"DEFAULT:0"`
}

// Feature is the definition of the entity to be used in functions and the database
type Feature struct {
	Model
	BackgroundImage         string         `json:"background_image" valid:"required,url"`
	BackgroundImageIphone   string         `json:"background_image_iphone" valid:"url"`
	BackgroundImageThumb    string         `json:"background_image_thumb" valid:"url"`
	BackgroundImageOriginal string         `json:"background_image_original" valid:"url"`
	BackgroundImageTitle    string         `json:"background_image_title"`
	Images                  postgres.Jsonb `json:"images" valid:"photoarray"`
	ImagesIphone            postgres.Jsonb `json:"images_iphone" valid:"photoarray"`
	ImagesThumb             postgres.Jsonb `json:"images_thumb" valid:"photoarray"`
	ImagesOriginal          postgres.Jsonb `json:"images_original" valid:"photoarray"`
	Logo                    string         `json:"logo" valid:"required,url"`
	Position                uint           `json:"position" valid:"required"`
	Subcategory             *Subcategory   `json:"subcategory"`
	SubcategoryID           uint           `json:"subcategory_id" gorm:"index"`
	Title                   string         `json:"title" valid:"required"`
	Description             string         `json:"description"`
	ProductsIDs             postgres.Jsonb `json:"product_ids" valid:"required,idarray"`
}

// Listing is the definition of the entity to be used in functions and the database
type Listing struct {
	Model
	ActionDeadline  time.Time                   `json:"action_deadline"`
	AskingPrice     uint                        `json:"asking_price" valid:"required,range(20|99999)" gorm:"index"`
	Defects         postgres.Jsonb              `json:"defects"`
	New             bool                        `json:"is_new"`
	OrderNumber     string                      `json:"order_number" gorm:"index"`
	Packaging       string                      `json:"packaging" valid:"required"`
	Photos          postgres.Jsonb              `json:"photos" valid:"photoobjectarray"`
	PhotosOriginal  postgres.Jsonb              `json:"photos_original" valid:"photoobjectarray"`
	PhotosThumb     postgres.Jsonb              `json:"photos_thumb" valid:"photoobjectarray"`
	Product         *Product                    `json:"product"`
	ProductID       uint                        `json:"product_id" valid:"required" gorm:"index"`
	SearchVector    string                      `json:"-" gorm:"type:tsvector"`
	SellerAddressID uint                        `json:"seller_address_id" valid:"required"`
	SellerProfileID uint                        `json:"seller_profile_id" valid:"required"`
	Size            string                      `json:"size" valid:"required" gorm:"index"`
	State           string                      `json:"state" gorm:"index"`
	StateChangeLogs []transition.StateChangeLog `json:"state_change_logs" sql:"-"`
	Tags            bool                        `json:"tags"`
	UserID          string                      `json:"user_id" valid:"required" gorm:"index"`
}

// Offer is the definition of the netity to be used in functions and the database
type Offer struct {
	Model
	Product       *Product       `json:"product"`
	ProductID     uint           `json:"product_id" valid:"required" gorm:"index"`
	Size          string         `json:"size" valid:"required"`
	ChargeAmount  uint           `json:"charge_amount" valid:"required,range(2000|9999900)" gorm:"index"`
	CardID        string         `json:"card_id,omitempty" valid:"required"`
	UserID        string         `json:"user_id" valid:"required" gorm:"index"`
	AddressID     uint           `json:"address_id" valid:"required"`
	HiddenUserIDs pq.StringArray `json:"-" gorm:"type:text[]" gorm:"DEFAULT:{}"`
	Accepted      bool           `json:"accepted"`
	Listing       *Listing       `json:"listing"`
	OrderNumber   string         `json:"order_number" gorm:"index"`
}

// Product is the definition of the entity to be used in functions and the database
type Product struct {
	ID                uint                        `json:"id" gorm:"primary_key"`
	CreatedAt         time.Time                   `json:"created_at" gorm:"index"`
	UpdatedAt         time.Time                   `json:"updated_at"`
	DeletedAt         *time.Time                  `json:"-"`
	HighestOffer      uint                        `json:"highest_offer" gorm:"index"`
	LowestListing     uint                        `json:"lowest_listing"`
	LatestListing     time.Time                   `json:"latest_listing" gorm:"index"`
	Brand             *Brand                      `json:"brand"`
	BrandID           uint                        `json:"brand_id" valid:"required" gorm:"index"`
	Color             string                      `json:"color"`
	Colors            postgres.Jsonb              `json:"colors"`
	Description       string                      `json:"description"`
	GivenCategory     string                      `json:"given_category"`
	Impressions       []Impression                `json:"impressions"`
	LastSoldAt        uint                        `json:"last_sold_at"`
	Listings          []Listing                   `json:"listings"`
	Name              string                      `json:"name" valid:"required"`
	ReferenceURL      string                      `json:"reference_url" valid:"url"`
	ReleaseDate       string                      `json:"release_date"`
	RetailPrice       string                      `json:"retail_price"`
	PhotographyCredit string                      `json:"photography_credit"`
	Photos            postgres.Jsonb              `json:"photos" valid:"required,photoarray"`
	PhotosOriginal    postgres.Jsonb              `json:"photos_original" valid:"required,photoarray"`
	PhotosIphone      postgres.Jsonb              `json:"photos_iphone" valid:"required,photoarray"`
	PhotosThumb       postgres.Jsonb              `json:"photos_thumb" valid:"required,photoarray"`
	Sizes             postgres.Jsonb              `json:"sizes"`
	Handle            string                      `json:"handle"`
	SKU               string                      `json:"sku"`
	SoldOut           bool                        `json:"sold_out" gorm:"DEFAULT:true;index"`
	State             string                      `json:"state" gorm:"index"`
	StateChangeLogs   []transition.StateChangeLog `json:"state_change_logs" sql:"-"`
	SearchVector      string                      `json:"-" gorm:"type:tsvector"`
	Season            string                      `json:"season"`
	Subcategory       *Subcategory                `json:"subcategory"`
	SubcategoryID     uint                        `json:"subcategory_id" valid:"required" gorm:"index"`
	ToNotify          postgres.Jsonb              `json:"to_notify"`
	TotalNewListings  uint                        `json:"total_new_listings" gorm:"DEFAULT:0;index"`
	TotalNewOrders    uint                        `json:"total_new_orders" gorm:"DEFAULT:0"`
	TotalViews        uint                        `json:"total_views" gorm:"DEFAULT:0"`
	DailyViews        uint                        `json:"daily_views" gorm:"DEFAULT:0"`
	WeeklyViews       uint                        `json:"weekly_views" gorm:"DEFAULT:0;index"`
}

// Release is the definition of the entity to be used in functions and the database
type Release struct {
	Model
	Images         postgres.Jsonb `json:"images" valid:"required,photoarray"`
	ImagesIphone   postgres.Jsonb `json:"images_iphone" valid:"photoarray"`
	ImagesOriginal postgres.Jsonb `json:"images_original" valid:"photoarray"`
	ImagesThumb    postgres.Jsonb `json:"images_thumb" valid:"photoarray"`
	Product        *Product       `json:"product"`
	ProductID      uint           `json:"product_id" gorm:"index"`
	ReleaseDate    time.Time      `json:"release_date" valid:"required"`
	Title          string         `json:"title" valid:"required"`
}

// Subcategory is the definition of the entity to be used in functions and the database
type Subcategory struct {
	Model
	Category         *Category    `json:"category"`
	CategoryID       uint         `json:"category_id" valid:"required" gorm:"index"`
	Impressions      []Impression `json:"impressions"`
	Name             string       `json:"name" valid:"required"`
	Photo            string       `json:"photo" valid:"url"`
	PhotoOriginal    string       `json:"photo_original" valid:"url"`
	PhotoThumb       string       `json:"photo_thumb" valid:"url"`
	Position         uint         `json:"position"`
	Products         []Product    `json:"products"`
	TotalNewListings uint         `json:"total_new_listings" gorm:"DEFAULT:0"`
	TotalViews       uint         `json:"total_views" gorm:"DEFAULT:0"`
	DailyViews       uint         `json:"daily_views" gorm:"DEFAULT:0"`
	WeeklyViews      uint         `json:"weekly_views" gorm:"DEFAULT:0"`
}

// Impression is the definition of the entity to be used in functions and the database
type Impression struct {
	Model
	Brand         *Brand       `json:"brand"`
	BrandID       uint         `json:"brand_id"`
	Category      *Category    `json:"category"`
	CategoryID    uint         `json:"category_id"`
	Product       *Product     `json:"product"`
	ProductID     uint         `json:"product_id"`
	Subcategory   *Subcategory `json:"subcategory"`
	SubcategoryID uint         `json:"subcategory_id"`
	UserID        string       `json:"user_id"`
}

// Notifee is the definition of the struct stored in a Product's ToNotify attribute
type Notifee struct {
	Size   string `json:"size"`
	UserID string `json:"user_id" gorm:"index"`
}

// ProductFilterTerms is the definition of the struct used for Products' filter method
type ProductFilterTerms struct {
	Brands        []uint64
	Subcategories []uint64
	Sizes         []string
	States        []string
	PriceFloor    int64
	PriceCeiling  int64
	SortString    string
	Availability  string
	Desc          string
}

// Paginator is a helper struct for paginating a given db query
type Paginator struct {
	DB     *gorm.DB
	Offset int
	Limit  int
}

//PublishEmailRequestInput is used to send an email request to the user service
type PublishEmailRequestInput struct {
	SettingsType  string `json:"settings_type"`
	EmailSubject  string `json:"email_subject"`
	EmailHTMLBody string `json:"email_html_body"`
	EmailTextBody string `json:"email_text_body"`
	EmailUserID   string `json:"email_user_id"`
}

// CreateIndexes creates the indexes necessary for the inventory-service.
func CreateIndexes(db *gorm.DB) (err error) {
	const productsTSVIndex = "idx_products_search_vector"
	var name string

	row := db.Table("pg_indexes").Where("indexname = ?", productsTSVIndex).Select("indexname").Row()
	row.Scan(&name)

	if name == "" {
		err = db.Exec("CREATE INDEX " + productsTSVIndex + " ON products USING GIN (search_vector)").Error
	}
	return err
}

// IsWarmup checks to see if the invokation is that of a warmer-upper
func IsWarmup(request events.APIGatewayProxyRequest) bool {
	if request.Path == "" {
		log.Printf("warmup: %+v", request)
		return true
	}
	return false
}

// Query executes an (optional) query on a given entity
func (p *Paginator) Query(entity interface{}) map[string]interface{} {
	if p.Limit <= 0 {
		p.Limit = 20
	}

	var count uint
	p.DB.Model(entity).Where("deleted_at IS NULL").Count(&count)
	db := p.DB.Offset(p.Offset).Limit(p.Limit)
	db.Find(entity)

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

// GenerateHandle provides a canonical title to handle generator for title
// comparison and human readable identifiers. First it strips all
// non-alphanumeric characters (except whitespace), then replaces all
// whitespace with hyphens.
func GenerateHandle(title string) (handle string) {
	notAlnum := regexp.MustCompile(`[^0-9A-Za-z\s]+`)
	handle = notAlnum.ReplaceAllString(title, "")

	ws := regexp.MustCompile(`\s+`)
	handle = ws.ReplaceAllString(handle, "-")

	handle = strings.ToLower(handle)

	return handle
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
	db, err := gorm.Open("postgres", "port=5432 dbname=hp-inventory-service sslmode=disable")
	if err != nil {
		panic(err)
	}

	return db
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
