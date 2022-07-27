package user

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws/session"
	cidp "github.com/aws/aws-sdk-go/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/transaction_log"
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/card"
	"github.com/stripe/stripe-go/charge"
	"github.com/stripe/stripe-go/customer"
	"github.com/stripe/stripe-go/refund"
)

// User is remade in the entity specific schema in order to add methods
type User struct {
	schema.User
}

//FilterTerms is a helper struct for sorting and filtering
type FilterTerms struct {
	SortString string
	Desc       string
}

// AddCardToUser creates a Stripe Customer and adds a card to the Customer if it's their first time; if not, it adds a new card to an existing Customer
func (u *User) AddCardToUser(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error
		cus *stripe.Customer
		c   *stripe.Card

		rb struct {
			Email     string `json:"email"`
			CardToken string `json:"card_token"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err
	}

	if err = db.Where("id = ?", idString).First(u).Error; err != nil {
		return nil, err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	if u.StripeCustomerID == "" {
		customerParams := &stripe.CustomerParams{
			Email: stripe.String(rb.Email),
		}

		if cus, err = customer.New(customerParams); err != nil {
			return nil, err
		}

		u.StripeCustomerID = cus.ID
	}

	params := &stripe.CardParams{
		Customer: stripe.String(u.StripeCustomerID),
		Token:    stripe.String(rb.CardToken),
	}
	if c, err = card.New(params); err != nil {
		return nil, err
	}
	u.DefaultCardID = c.ID
	if err = db.Save(u).Error; err != nil {
		return nil, err
	}

	u.HideFields()
	jsonb, err = json.Marshal(u)
	return jsonb, err
}

// hyprFlatFee is in cents, percent fee is calculated based on points
const (
	hyprFlatFee       float64 = 0
	buyerShippingFee  float64 = 1500
	sellerShippingFee float64 = 750
	stripePercentFee  float64 = 0.029
	stripeFlatFee     float64 = 30
)

// ChargeUser uses the given orderDetails within the jsonb to create a charge and
// send a topic back to the shipping and inventory services
func (u *User) ChargeUser(db *gorm.DB, jsonb []byte, authHeader string) (response []byte, err error) {
	var (
		spid         uint
		orderNumber  string
		uid          string
		cardID       string
		pricePennies float64
		ch           *stripe.Charge
		ljson        []byte
		ojson        []byte
		l            map[string]interface{}
		o            map[string]interface{}
		r            map[string]interface{}

		sp     = &schema.SellerProfile{}
		tl     = &transaction_log.TransactionLog{}
		invurl = os.Getenv("INVENTORY_SERVICE_URL")
		c      = &jsonAPIClient{
			client: &http.Client{
				Timeout: time.Second * 10,
			},
			buf:       bytes.NewBuffer(nil),
			authToken: authHeader,
		}

		rb struct {
			CardID          string                 `json:"card_id"`
			BuyerUserID     string                 `json:"buyer_user_id"`
			BuyerAddressID  uint64                 `json:"buyer_address_id"`
			SellerProfileID uint64                 `json:"seller_profile_id"`
			ListingID       uint64                 `json:"listing_id"`
			OfferID         uint64                 `json:"offer_id"`
			Listing         map[string]interface{} `json:"listing"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return response, err

	}
	lidstr := strconv.FormatUint(rb.ListingID, 10)
	oidstr := strconv.FormatUint(rb.OfferID, 10)

	// Set uid, spid, pricePennies, and cardID based on provided input and validate values when necessary.
	switch {
	case rb.ListingID != 0 && rb.BuyerUserID != "" && rb.CardID != "" && rb.BuyerAddressID != 0:
		if l, err = c.doRequest(http.MethodPut, invurl+"/listings/"+lidstr+"/hold", nil); err != nil {
			return response, err
		} else if l["asking_price"] == nil || l["seller_profile_id"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", l)
		}

		uid = rb.BuyerUserID
		spid = uint(l["seller_profile_id"].(float64))
		pricePennies = l["asking_price"].(float64) * 100.0
		cardID = rb.CardID
	case rb.OfferID != 0 && rb.Listing != nil && rb.SellerProfileID != 0:
		if o, err = c.doRequest(http.MethodGet, invurl+"/offers/"+oidstr, nil); err != nil {
			return response, err
		} else if o["charge_amount"] == nil || o["card_id"] == nil || o["user_id"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", o)
		}

		uid = o["user_id"].(string)
		spid = uint(rb.Listing["seller_profile_id"].(float64))
		pricePennies = o["charge_amount"].(float64)
		cardID = o["card_id"].(string)

		if uint64(spid) != rb.SellerProfileID {
			return response, fmt.Errorf("user chargeuser error: seller_profile_id on listing is not equal to provided seller_profile_id")
		}
	case rb.SellerProfileID != 0 && rb.ListingID != 0 && rb.OfferID != 0:
		if l, err = c.doRequest(http.MethodPut, invurl+"/listings/"+lidstr+"/hold", nil); err != nil {
			return response, err
		} else if l["seller_profile_id"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", l)
		} else if o, err = c.doRequest(http.MethodGet, invurl+"/offers/"+oidstr, nil); err != nil {
			return response, err
		} else if o["charge_amount"] == nil || o["card_id"] == nil || o["user_id"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", o)
		}

		uid = o["user_id"].(string)
		spid = uint(l["seller_profile_id"].(float64))
		pricePennies = o["charge_amount"].(float64)
		cardID = o["card_id"].(string)

		if uint64(spid) != rb.SellerProfileID {
			return response, fmt.Errorf("user chargeuser error: seller_profile_id on listing is not equal to provided seller_profile_id")
		}
	default:
		return response, fmt.Errorf("user chargeuser error: not enough information found in request body")
	}

	// Fetch specified seller_profile and user.
	if err = db.Where("id = ?", uid).First(u).Error; err != nil {
		return response, err
	} else if err = db.First(sp, spid).Error; err != nil {
		return response, err
	}

	// Create card token and attempt charge via Stripe.
	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")

	hyprPercentFee := getFeeFromPoints(sp.Points)

	amount := pricePennies + (buyerShippingFee / (1 - stripePercentFee))
	transfer := pricePennies -
		math.Round((pricePennies*hyprPercentFee)+
			sellerShippingFee+
			hyprFlatFee+
			(pricePennies*stripePercentFee)+
			stripeFlatFee)

	chargeParams := &stripe.ChargeParams{
		Amount:   stripe.Int64(int64(math.Round(amount))),
		Capture:  stripe.Bool(false),
		Currency: stripe.String("usd"),
		Customer: stripe.String(u.StripeCustomerID),
		Destination: &stripe.DestinationParams{
			Account: stripe.String(sp.StripeUserID),
			Amount:  stripe.Int64(int64(transfer)),
		},
	}
	chargeParams.SetSource(cardID)

	if ch, err = charge.New(chargeParams); err != nil {
		return response, err
	}

	// Setup defer to check err and if it is not nil then refund then refund/release the charge.
	defer func() {
		if err != nil {
			rparams := &stripe.RefundParams{
				Charge:          &ch.ID,
				ReverseTransfer: stripe.Bool(true),
			}
			if _, rerr := refund.New(rparams); rerr != nil {
				err = rerr
			}
		}
	}()

	// Peform final steps in inventory-service and map return to orderNumber, o, and l.
	switch {
	case rb.ListingID != 0 && rb.BuyerUserID != "" && rb.CardID != "" && rb.BuyerAddressID != 0:
		purchaseListingBody := map[string]interface{}{}
		purchaseListingBody["user_id"] = rb.BuyerUserID
		purchaseListingBody["address_id"] = rb.BuyerAddressID

		if l, err = c.doRequest(
			http.MethodPut,
			invurl+"/listings/"+lidstr+"/purchase",
			purchaseListingBody,
		); err != nil {
			return response, err
		} else if l["order_number"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", l)
		}

		orderNumber = l["order_number"].(string)
	case rb.OfferID != 0 && rb.Listing != nil && rb.SellerProfileID != 0:
		rb.Listing["asking_price"] = pricePennies

		if r, err = c.doRequest(
			http.MethodPut,
			invurl+"/offers/"+oidstr+"/accept",
			rb.Listing,
		); err != nil {
			return response, err
		} else if r["offer"] == nil || r["offer"].(map[string]interface{})["order_number"] == nil || r["listing"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", l)
		}

		orderNumber = r["offer"].(map[string]interface{})["order_number"].(string)
		o = r["offer"].(map[string]interface{})
		l = r["listing"].(map[string]interface{})
	case rb.SellerProfileID != 0 && rb.ListingID != 0 && rb.OfferID != 0:
		if r, err = c.doRequest(http.MethodPut, invurl+"/offers/"+oidstr+"/accept_listing/"+lidstr, nil); err != nil {
			return response, err
		} else if r["offer"] == nil || r["offer"].(map[string]interface{})["order_number"] == nil || r["listing"] == nil {
			return response, fmt.Errorf("user chargeuser error: %+v", l)
		}

		orderNumber = r["offer"].(map[string]interface{})["order_number"].(string)
		o = r["offer"].(map[string]interface{})
		l = r["listing"].(map[string]interface{})
	default:
		return response, fmt.Errorf("user chargeuser error: not enough information found in request body")
	}

	// Capture the previously made charge.
	cparams := &stripe.CaptureParams{}
	cparams.AddExpand("transfer.balance_transaction")

	if ch, err = charge.Capture(ch.ID, cparams); err != nil {
		return response, err
	}

	// Populate and create transaction_log with the information from previous steps.
	tl.Amount = int(-ch.Transfer.BalanceTransaction.Net)
	tl.Type = "sale"
	tl.StripeChargeID = ch.ID
	tl.UserID = sp.UserID
	tl.OrderNumber = orderNumber
	tl.BeforeSaleUnauth = sp.UnauthenticatedBalance
	tl.AfterSaleUnauth = sp.UnauthenticatedBalance + tl.Amount
	tl.FeeAmount = uint(math.Round(pricePennies * 0.15))

	if ljson, err = json.Marshal(l); err != nil {
		return response, err
	}
	tl.Listing = postgres.Jsonb{
		RawMessage: json.RawMessage(ljson),
	}

	if _, err = tl.CreateSale(db); err != nil {
		return response, err
	}

	// Setup return of this function depending available values.
	if o != nil {
		o["card_id"] = nil
		if ojson, err = json.Marshal(o); err != nil {
			return response, err
		}
		response = []byte(fmt.Sprintf(`{"listing":%v,"offer":%v}`, string(ljson), string(ojson)))
	} else {
		response = ljson
	}

	return response, err
}

type jsonAPIClient struct {
	client    *http.Client
	buf       *bytes.Buffer
	authToken string
}

func (c *jsonAPIClient) doRequest(method string, url string, bodyInterface interface{}) (out map[string]interface{}, err error) {
	var (
		bjson []byte
		req   *http.Request
		res   *http.Response
	)
	out = map[string]interface{}{}

	c.buf.Reset()
	if bodyInterface != nil {
		if bjson, err = json.Marshal(bodyInterface); err != nil {
			return out, err
		} else if _, err = c.buf.WriteString(string(bjson)); err != nil {
			return out, err
		}
	}

	if req, err = http.NewRequest(method, url, c.buf); err != nil {
		return out, err
	}
	req.Header.Add("Authorization", c.authToken)
	if res, err = c.client.Do(req); err != nil {
		return out, err
	}

	c.buf.Reset()
	if _, err = c.buf.ReadFrom(res.Body); err != nil {
		return out, err
	} else if err = json.Unmarshal(c.buf.Bytes(), &out); err != nil {
		return out, err
	} else if out["error"] != nil {
		return out, fmt.Errorf("user chargeuser error: %v", out["error"].(string))
	}

	return out, err
}

// DeleteCardFromUser deletes a credit card stored to a customer on stripe
func (u *User) DeleteCardFromUser(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error
		c   *stripe.Card

		rb struct {
			CardID string `json:"card_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err
	}

	if err = db.Where("id = ?", idString).First(u).Error; err != nil {
		return nil, err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	params := &stripe.CardParams{Customer: stripe.String(u.StripeCustomerID)}
	if c, err = card.Del(rb.CardID, params); err != nil {
		return nil, err
	}

	if rb.CardID == u.DefaultCardID {
		_, err = u.SetUserDefaultCard(db, string(u.ID), []byte("{}"))
	}

	jsonb, _ = json.Marshal(c)
	return jsonb, err
}

// FavoritesUpdate searches to find if the Product is already in the User's FavoriteIDs field, then removes it, if it exists, or adds it, if it does not.
func (u *User) FavoritesUpdate(db *gorm.DB, userIDString string, idString string) ([]byte, error) {
	var jsonb []byte
	uid := userIDString
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Where("id = ?", uid).First(u)
	a := u.FavoriteIDs
	i := -1
	for p, v := range a {
		if uint64(v) == id {
			i = p
		}
	}
	if i < 0 {
		u.FavoriteIDs = append(u.FavoriteIDs, int64(id))
		if err := db.Save(u).Error; err != nil {
			return nil, err
		}
	} else {
		a = append(a[:i], a[i+1:]...)
		u.FavoriteIDs = a

		if err := db.Save(u).Error; err != nil {
			return nil, err
		}
	}

	u.HideFields()
	jsonb, _ = json.Marshal(u)
	return jsonb, nil
}

//Filter finds all records of this type
func (u *User) Filter(db *gorm.DB, offset uint64, limit uint64, terms FilterTerms) []byte {
	var us []User
	var jsonb []byte

	db = SortAndFilter(db, terms)

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	finalResults := paginator.Query(&us)

	hideFieldsMultiple(us)

	jsonb, _ = json.Marshal(finalResults)

	return jsonb
}

//Helper function to decide what percentage fee to charge based on seller profile's points
func getFeeFromPoints(points int) float64 {
	switch {
	case points < 10:
		return 0.095
	case points < 50:
		return 0.09
	case points < 200:
		return 0.085
	case points < 500:
		return 0.08
	case points >= 500:
		return 0.075
	default:
		return 0.095
	}
}

// UpdateCard updates card information
func (u *User) UpdateCard(db *gorm.DB, idString string, body []byte) error {

	var (
		err error
		rb  struct {
			CardID         string `json:"card_id"`
			Address1       string `json:"address_1"`
			Address2       string `json:"address_2"`
			AddressCity    string `json:"address_city"`
			AddressState   string `json:"address_state"`
			AddressZip     string `json:"address_zip"`
			AddressCountry string `json:"address_country"`
		}
	)

	if err = json.Unmarshal(body, &rb); err != nil {
		return err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	if err = db.Where("id = ?", idString).First(u).Error; err != nil {
		return err
	} else if u.StripeCustomerID == "" {
		return fmt.Errorf("no stripe customer id found for user")
	}

	updateParams := &stripe.CardParams{
		Customer:       stripe.String(u.StripeCustomerID),
		AddressLine1:   stripe.String(rb.Address1),
		AddressLine2:   stripe.String(rb.Address2),
		AddressCity:    stripe.String(rb.AddressCity),
		AddressCountry: stripe.String(rb.AddressCountry),
		AddressState:   stripe.String(rb.AddressState),
		AddressZip:     stripe.String(rb.AddressZip),
	}

	if _, err = card.Update(rb.CardID, updateParams); err != nil {
		return err
	}

	return err
}

// ListUserCards Lists all user cards, and return cardToken, brand, and last four
func (u *User) ListUserCards(db *gorm.DB, idString string) ([]byte, error) {
	type cardInfo struct {
		CardID          string `json:"card_id"`
		LastFour        string `json:"last_four"`
		Brand           string `json:"brand"`
		IsDefault       bool   `json:"is_default"`
		ExpirationMonth uint   `json:"expiration_month"`
		ExpirationYear  uint   `json:"expiration_year"`
		AddressCity     string `json:"address_city"`
		AddressCountry  string `json:"address_country"`
		AddressLine1    string `json:"address_line1"`
		AddressLine2    string `json:"address_line2"`
		AddressZip      string `json:"address_state"`
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	if err := db.Where("id = ?", idString).First(u).Error; err != nil {
		return nil, err

	} else if u.StripeCustomerID == "" {
		return []byte("[]"), nil
	}

	params := &stripe.CardListParams{Customer: &u.StripeCustomerID}
	params.Filters.AddFilter("limit", "", "50")
	i := card.List(params)

	ca := make([]cardInfo, 0)
	for i.Next() {
		c := i.Card()
		ci := cardInfo{
			CardID:          c.ID,
			LastFour:        c.Last4,
			Brand:           string(c.Brand),
			IsDefault:       c.ID == u.DefaultCardID,
			ExpirationYear:  uint(c.ExpYear),
			ExpirationMonth: uint(c.ExpMonth),
			AddressCity:     string(c.AddressCity),
			AddressCountry:  string(c.AddressCountry),
			AddressLine1:    string(c.AddressLine1),
			AddressLine2:    string(c.AddressLine2),
			AddressZip:      string(c.AddressZip),
		}
		ca = append(ca, ci)
	}

	jsonb, err := json.Marshal(ca)
	return jsonb, err
}

// RefundOrder refunds the charge on the transaction_log with the given orderNumber
func (u *User) RefundOrder(db *gorm.DB, idstring string) ([]byte, error) {
	var (
		tl = transaction_log.TransactionLog{}

		rb struct {
			OrderNumber string `json:"order_number"`
		}
	)

	rb.OrderNumber = idstring
	jsonb, _ := json.Marshal(rb)
	return tl.RefundCharge(db, jsonb, false)
}

// Search returns a list of the matching listings for the provided search query
func (u *User) Search(db *gorm.DB, queryString string, offset uint64, limit uint64, ft FilterTerms) ([]byte, error) {
	var (
		err   error
		us    []User
		jsonb []byte

		query = fmt.Sprintf("%%(%v)%%", strings.ToLower(queryString))
	)

	db = db.Where("id::varchar SIMILAR TO ? OR lower(preferred_username) SIMILAR TO ? OR lower(full_name) SIMILAR TO ? OR lower(email) SIMILAR TO ? OR lower(phone_number) SIMILAR TO ?", query, query, query, query, query)

	db = SortAndFilter(db, ft)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&us)

	hideFieldsMultiple(us)
	jsonb, err = json.Marshal(results)
	return jsonb, err
}

// SetUserDefaultCard sets the user's cards to be their default
func (u *User) SetUserDefaultCard(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error

		rb struct {
			CardID string `json:"card_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err
	}

	if err = db.Where("id = ?", idString).First(u).Error; err != nil {
		return nil, err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	if rb.CardID != "" {
		if _, err = card.Get(rb.CardID, &stripe.CardParams{Customer: stripe.String(u.StripeCustomerID)}); err != nil {
			return nil, err
		}
		u.DefaultCardID = rb.CardID

	} else {
		params := &stripe.CardListParams{Customer: stripe.String(u.StripeCustomerID)}
		i := card.List(params)
		if i.Next() {
			c := i.Card()
			u.DefaultCardID = c.ID
		} else {
			u.DefaultCardID = ""
		}
	}

	if err = db.Save(u).Error; err != nil {
		return nil, err
	}

	jsonb, err = u.ListUserCards(db, idString)

	return jsonb, err
}

// SortAndFilter sets the where and order clauses for the Product based on provided sort and filtering parameters
func SortAndFilter(db *gorm.DB, terms FilterTerms) *gorm.DB {

	switch terms.SortString {
	case "preferred_username":
		db = db.Order(fmt.Sprintf("preferred_username %v", terms.Desc))
	case "full_name":
		db = db.Order(fmt.Sprintf("full_name %v", terms.Desc))
	case "email":
		db = db.Order(fmt.Sprintf("email %v", terms.Desc))
	case "dob":
		db = db.Order(fmt.Sprintf("dob %v", terms.Desc))
	}

	return db
}

// UploadImage is used to upload images attached to the entity into s3 and append to the photos array
func (u *User) UploadImage(jsonb []byte) ([]byte, error) {
	const (
		entity     = "users"
		staging    = "staging"
		production = "production"
	)
	var (
		err     error
		imgfile io.Reader
		img     image.Image
		optimgs map[string]image.Image
		imgdata struct {
			Data string `json:"data"`
		}

		uuid4       = uuid.New()
		contentType = "image/png"
		acl         = "public-read"
		bkt         = os.Getenv("UPLOAD_BUCKET")
		stage       = os.Getenv("STAGE")
		stagingURL  = os.Getenv("IMAGE_CLOUDFRONT_STAGING")
		prodURL     = os.Getenv("IMAGE_CLOUDFRONT_PROD")
		buf         = bytes.NewBuffer(nil)
		response    = map[string]string{}
		sess        = session.Must(session.NewSession())
		uploader    = s3manager.NewUploader(sess)
	)

	if err = json.Unmarshal(jsonb, &imgdata); err != nil {
		return nil, err
	}

	buf.Write([]byte(imgdata.Data))
	imgfile = base64.NewDecoder(base64.StdEncoding, buf)
	if img, _, err = image.Decode(imgfile); err != nil {
		return nil, err
	}

	optimgs = schema.OptimizeImage(img)

	for k, v := range optimgs {
		var (
			result *s3manager.UploadOutput

			key = fmt.Sprintf("%v/%v-%v", entity, uuid4.String(), k)
		)
		buf.Reset()

		if err = png.Encode(buf, v); err != nil {
			return nil, err
		}

		if result, err = uploader.Upload(&s3manager.UploadInput{
			ACL:         &acl,
			Bucket:      &bkt,
			ContentType: &contentType,
			Key:         &key,
			Body:        buf,
		}); err != nil {
			return nil, fmt.Errorf("failed to upload file, %v", err)
		}

		if stage == staging {
			response[k] = stagingURL + "/" + key
		} else if stage == production {
			response[k] = prodURL + "/" + key
		} else {
			response[k] = result.Location
		}
	}

	jsonb, _ = json.Marshal(response)
	return jsonb, nil
}

func (u *User) setCognitoOnboardingStatus(status string) (err error) {
	var (
		attr = "custom:onboarding_status"
		upid = os.Getenv("USERPOOL_ID")
		sess = session.Must(session.NewSession())
		svc  = cidp.New(sess)
	)

	_, err = svc.AdminUpdateUserAttributes(&cidp.AdminUpdateUserAttributesInput{
		Username:   &u.ID,
		UserPoolId: &upid,
		UserAttributes: []*cidp.AttributeType{
			{
				Name:  &attr,
				Value: &status,
			},
		},
	})

	return err
}

func hideFields(u *User) {
	u.DefaultCardID = ""
	u.StripeCustomerID = ""
}

func hideFieldsMultiple(us []User) {
	for i := range us {
		us[i].DefaultCardID = ""
		us[i].StripeCustomerID = ""
	}
}
