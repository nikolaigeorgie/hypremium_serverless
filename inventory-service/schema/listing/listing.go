package listing

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/brand"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/category"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/product"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/subcategory"
)

// Listing is remade in the entity specific schema in order to add methods
type Listing struct {
	schema.Listing
}

//FilterTerms is a helper struct for the filtering of listings
type FilterTerms struct {
	States     []string
	Sizes      []string
	SortString string
	Desc       string
	ProductID  uint
}

//addressUpdate is used in the UpdateListingsWithNewAddress function to hold the request values
type addressUpdate struct {
	SellerAddressID uint `json:"seller_address_id"`
	SellerProfileID uint `json:"seller_profile_id"`
}

//ApproveProductAndListings is used after a product is approved, to then approve any listings that are associated
func (l *Listing) ApproveProductAndListings(db *gorm.DB, idString string) (err error) {
	var (
		ls  []Listing
		ldb = db
		p   product.Product
	)

	db = db.Where("id = ?", idString).First(&p)

	if _, err := p.TriggerEvent(db, idString, "approve"); err != nil {
		return err
	}

	ldb = ldb.Where("product_id = ?", idString).Find(&ls)

	for _, v := range ls {
		switch v.State {
		case "pending_product":
			if _, err := v.TriggerEvent(ldb, fmt.Sprint(v.ID), "approve"); err != nil {
				return err
			}
		case "pending_product_draft":
			if _, err := v.TriggerEvent(ldb, fmt.Sprint(v.ID), "approve_draft"); err != nil {
				return err
			}
		}
	}

	return nil
}

// ByIDSorted gets all listings associated with a SellerProfile ID and specified State
func (l *Listing) ByIDSorted(db *gorm.DB, idString string, terms FilterTerms, offset int, limit int) (jsonb []byte, err error) {
	var ls []Listing
	var priceInfo map[uint]map[string]LowestAndHighest

	preDB := db.Where("seller_profile_id = ?", idString).Where("state IN (?)", terms.States).Preload("Product.Subcategory.Category")

	switch terms.SortString {
	case "created":
		preDB = preDB.Order(fmt.Sprintf("created_at %v", terms.Desc))
	case "price":
		preDB = preDB.Order(fmt.Sprintf("asking_price %v", terms.Desc))
	}

	paginator := &schema.Paginator{DB: preDB, Offset: offset, Limit: limit}
	results := paginator.Query(&ls)
	rls := results["results"].(*[]Listing)
	ls = *rls
	for i, r := range ls {
		r.preloadStateLog(db)
		ls[i] = r
	}
	results["results"] = ls

	if priceInfo, err = l.GetProductSizePriceInfo(db, ls); err != nil {
		return jsonb, err
	}
	results["price_info"] = priceInfo

	jsonb, err = json.Marshal(results)

	return jsonb, err
}

// ByState querys the database to receive all Listings with a given State
func (l *Listing) ByState(db *gorm.DB, state string, offset int, limit int) ([]byte, error) {
	var ls []Listing
	var jsonb []byte
	db = db.Where("state = ?", state)

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&ls)
	jsonb, err := json.Marshal(results)

	return jsonb, err
}

// CreateFromOfferAndPurchase is used to create a Listing record in the database
// using some data held in an offer, and then purcahse it
func (l *Listing) CreateFromOfferAndPurchase(db *gorm.DB, oid uint64, jsonb []byte) ([]byte, error) {
	var (
		err error

		o = &schema.Offer{}
	)

	if err = json.Unmarshal(jsonb, l); err != nil {
		return nil, err

	} else if err = db.Set("gorm:query_option", "FOR UPDATE").First(o, oid).Error; err != nil {
		return nil, err
	}

	l.ProductID = o.ProductID
	l.Size = o.Size
	l.AskingPrice = o.ChargeAmount / 100
	l.SetState("held")

	if db.NewRecord(l) {
		if err = db.Create(l).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("the listing with id=%v already exists", l.ID)
	}

	// NOTE: deprecated xrelations
	// db.Preload("Product.Brand").Find(l)
	// if err = l.publishXRelations("false"); err != nil {
	// 	return nil, err
	// }

	db.Preload("Product.Brand").Preload("Product.Subcategory.Category").Find(l)
	tsVector := fmt.Sprintf("%v %v %v %v %v", l.ID, l.Size, l.SellerProfileID, l.Product.Name, l.Product.Brand.Name)
	db.Model(l).Update("search_vector", tsVector)

	// listing creation ends, purchase begins

	if jsonb, err = l.TriggerEvent(db, fmt.Sprint(l.ID), "purchase"); err != nil {
		return nil, err
	}

	input := PublishOrderCreationInput{
		AddressID:    o.AddressID,
		UserID:       o.UserID,
		ChargeAmount: o.ChargeAmount,
		OrderNumber:  l.OrderNumber,
		FromOffer:    true,
	}

	err = l.PublishOrderCreation(input)
	return jsonb, err
}

//Filter finds all records of this type
func (l *Listing) Filter(db *gorm.DB, offset int, limit int, terms FilterTerms) []byte {
	var ls []Listing
	var jsonb []byte

	db = db.Joins("LEFT JOIN products on listings.product_id = products.id")
	db = SortAndFilter(db, terms)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	finalResults := paginator.Query(&ls)
	jsonb, _ = json.Marshal(finalResults)

	return jsonb
}

//FindMultiple returns multiple products in an array based on provided IDs
func (l *Listing) FindMultiple(db *gorm.DB, idsString string, offset int, limit int) ([]byte, error) {
	var jsonb []byte
	var ls []Listing
	var idStrings = strings.Split(idsString, "+")

	ids := make([]uint64, len(idStrings))
	for i, value := range idStrings {
		id, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}

	preDB := db.Preload("Product").Where("id in (?)", ids)
	paginator := &schema.Paginator{DB: preDB, Offset: offset, Limit: limit}
	finalResults := paginator.Query(&ls)

	for i, v := range ls {
		v.preloadStateLog(db)
		ls[i] = v
	}
	finalResults["results"] = ls

	jsonb, _ = json.Marshal(finalResults)

	return jsonb, nil
}

// LowestAndHighest represents the lowest and highest size for a price/size combo.
// LowestListing should contain the lowest listing price in dollrs.
// HighestOffer should contain the highest offer price in cents.
type LowestAndHighest struct {
	LowestListing uint `json:"lowest_listing"`
	HighestOffer  uint `json:"highest_offer"`
}

// GetProductSizePriceInfo retrieves the lowest listing and highest offer for
// product and size combo found in the given listings.
func (l *Listing) GetProductSizePriceInfo(db *gorm.DB, ls []Listing) (out map[uint]map[string]LowestAndHighest, err error) {
	out = map[uint]map[string]LowestAndHighest{}
	for _, l := range ls {
		if out[l.ProductID] == nil {
			out[l.ProductID] = map[string]LowestAndHighest{}
		}
		out[l.ProductID][l.Size] = LowestAndHighest{}
	}

	for pid, smap := range out {
		for size, lah := range smap {
			l = &Listing{}
			o := &schema.Offer{}
			pidstr := strconv.FormatUint(uint64(pid), 10)

			err = db.Where("product_id = ? AND size = ? AND state = ?", pidstr, size, "listed").
				Order("asking_price asc").
				First(l).Error
			if err != nil && err != gorm.ErrRecordNotFound {
				return out, err
			}
			err = db.Where("product_id = ? AND size = ? AND accepted = ?", pidstr, size, false).
				Order("charge_amount desc").
				First(o).Error
			if err != nil && err != gorm.ErrRecordNotFound {
				return out, err
			}

			lah.LowestListing = l.AskingPrice
			lah.HighestOffer = o.ChargeAmount
			out[pid][size] = lah
		}
	}

	return out, nil
}

// HoldCheapest holds the cheapest and newest listing for a given product_id and size.
// returns an error if no listings are left for that product and size.
func (l *Listing) HoldCheapest(db *gorm.DB, jsonb []byte) ([]byte, error) {
	var err error
	var rb struct {
		ProductID uint   `json:"product_id"`
		Size      string `json:"size"`
	}
	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err
	}

	tx := db.Begin()

	if err = tx.Error; err != nil {
		tx.Rollback()
		return nil, err

	} else if err = tx.Where("state = ? AND size = ? AND product_id = ?", "listed", rb.Size, rb.ProductID).
		Order("asking_price").
		Order("action_deadline").
		Set("gorm:query_option", "FOR UPDATE").
		First(l).Error; err != nil {
		tx.Rollback()
		return nil, err

	} else if jsonb, err = json.Marshal(l); err != nil {
		tx.Rollback()
		return nil, err

	} else if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err

	}

	return jsonb, nil
}

// lowestListingNotifier notifies the seller with the current lowest listing for a certain product/size combo
func (l *Listing) lowestListingNotifier(db *gorm.DB) error {
	var (
		lowest Listing
		err    error
	)

	err = db.Preload("Product").Order("asking_price asc").
		Where("product_id = ? AND size = ? AND state = ?", l.ProductID, l.Size, Listed).
		First(&lowest).Error
	if err != nil {
		return err
	}

	if l.AskingPrice < lowest.AskingPrice && l.SellerProfileID != lowest.SellerProfileID {
		err = lowest.publishPushNotification("Your listing is no longer the cheapest available.", false, "")
	}

	return err
}

// Purchase is used to trigger the purchase event, append purchase info, and send an sns call to create an order
func (l *Listing) Purchase(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error
		rb  struct {
			UserID    string `json:"user_id"`
			AddressID uint   `json:"address_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err

	}

	tx := db.Begin()

	if err = tx.Error; err != nil {
		tx.Rollback()
		return nil, err
	} else if _, err = l.TriggerEvent(tx, idString, "purchase"); err != nil {
		tx.Rollback()
		return nil, err
	} else if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	input := PublishOrderCreationInput{
		AddressID:    rb.AddressID,
		UserID:       rb.UserID,
		ChargeAmount: l.AskingPrice * 100,
		OrderNumber:  l.OrderNumber,
		FromOffer:    false,
	}

	if err = l.PublishOrderCreation(input); err != nil {
		return nil, err
	}

	jsonb, _ = json.Marshal(l)
	return jsonb, err
}

// SetAllNewListingsCounts manually resets the number of new listings for a product and
// it's corresponding entities to the correct number
func (l *Listing) SetAllNewListingsCounts(db *gorm.DB) {
	var (
		ps []product.Product
		bs []brand.Brand
		ss []subcategory.Subcategory
		cs []category.Category
	)

	db.Table("products").Find(&ps)
	for _, p := range ps {
		p.TotalNewListings = p.GetNewListingsCount(db, p.ID, 0)
		if err := db.Save(p).Error; err != nil {
			panic(err.Error())
		}
	}

	db.Table("brands").Find(&bs)
	for _, b := range bs {
		b.TotalNewListings = b.GetNewListingsCount(db, b.ID, 0)
		if err := db.Save(b).Error; err != nil {
			panic(err.Error())
		}
	}

	db.Table("subcategories").Find(&ss)
	for _, s := range ss {
		s.TotalNewListings = s.GetNewListingsCount(db, s.ID, 0)
		if err := db.Save(s).Error; err != nil {
			panic(err.Error())
		}
	}

	db.Table("categories").Find(&cs)
	for _, c := range cs {
		c.TotalNewListings = c.GetNewListingsCount(db, c.ID, 0)
		if err := db.Save(c).Error; err != nil {
			panic(err.Error())
		}
	}
}

// Search returns a list of the matching listings for the provided search query
func (l *Listing) Search(db *gorm.DB, queryString string, offset int, limit int, ft FilterTerms) ([]byte, error) {
	var ls []Listing
	var jsonb []byte
	query := fmt.Sprintf("%%(%v)%%", strings.ToLower(queryString))

	db = db.Preload("Product.Brand")
	db = db.Joins("LEFT JOIN products on listings.product_id = products.id")
	db = db.Joins("LEFT JOIN brands on products.brand_id = brands.id")
	db = db.Where("listings.id::varchar SIMILAR TO ? OR lower(listings.size) SIMILAR TO ? OR listings.seller_profile_id::varchar SIMILAR TO ? OR lower(products.name) SIMILAR TO ? OR lower(brands.name) SIMILAR TO ?", query, query, query, query, query)
	db = SortAndFilter(db, ft)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&ls)

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

// SellerListings gets all Listings associated with a SellerProfile ID
func (l *Listing) SellerListings(db *gorm.DB, idString string) ([]byte, error) {
	var jsonb []byte
	var ls []Listing
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.Where("seller_profile_id = ?", fmt.Sprintf("%v", id)).
		Preload("Product").
		Find(&ls)
	jsonb, _ = json.Marshal(ls)

	return jsonb, nil
}

// SortAndFilter sets the where and order clauses for the Product based on provided sort and filtering parameters
func SortAndFilter(db *gorm.DB, terms FilterTerms) *gorm.DB {
	if len(terms.Sizes) > 0 {
		db = db.Where("listings.size in (?)", terms.Sizes)
	}

	if len(terms.States) > 0 {
		db = db.Where("listings.state in (?)", terms.States)
	}

	if terms.ProductID != 0 {
		db = db.Where("listings.product_id = ?", terms.ProductID)
	}

	switch terms.SortString {
	case "id":
		db = db.Order(fmt.Sprintf("listings.id %v", terms.Desc))
	case "seller_id":
		db = db.Order(fmt.Sprintf("listings.seller_profile_id %v", terms.Desc))
	case "name":
		db = db.Order(fmt.Sprintf("products.name %v", terms.Desc))
	case "size":
		db = db.Order(fmt.Sprintf("listings.size %v", terms.Desc))
	case "asking_price":
		db = db.Order(fmt.Sprintf("listings.asking_price %v", terms.Desc))
	case "action_deadline":
		db = db.Order(fmt.Sprintf("listings.action_deadline %v", terms.Desc))
	default:
		db = db.Order("listings.id DESC")
	}

	return db
}

// TimeoutReleaseHold checks if any listings have been held for over 2 minute, and releases those
func (l *Listing) TimeoutReleaseHold(db *gorm.DB) {
	var ls []Listing

	db.Table("listings").Where("state = ?", "held").Where("updated_at < current_timestamp - interval '2 minutes'").Find(&ls)

	for _, l := range ls {
		if _, err := l.TriggerEvent(db, strconv.Itoa(int(l.ID)), "release_hold"); err != nil {
			log.Println("listing timeout release hold error: " + err.Error())
		}
	}
}

// TimeoutExpired checks if any listings have been listed for over 30 days, and deactivates those
func (l *Listing) TimeoutExpired(db *gorm.DB) {
	var ls []Listing

	db.Table("listings").Where("state = ?", "listed").Where("action_deadline < current_timestamp").Find(&ls)

	for _, l := range ls {
		if _, err := l.TriggerEvent(db, strconv.Itoa(int(l.ID)), "time_out_expire"); err != nil {
			log.Println("listing timeout expired error: " + err.Error())
		}
	}
}

// TimeoutShipment checks if any listings have been confirmed for over 2 days, and declines those
func (l *Listing) TimeoutShipment(db *gorm.DB) {
	var ls []Listing

	preDB := db.Table("listings").Preload("Product").Where("state = ?", "sold")
	messageTimeQueryMap := map[string]string{
		"Only 1 day remaining to ship this sale.":    "action_deadline BETWEEN current_timestamp + interval '24 hours' AND current_timestamp + interval '25 hours'",
		"Only 12 hours remaining to ship this sale.": "action_deadline BETWEEN current_timestamp + interval '12 hours' AND current_timestamp + interval '13 hours'",
		"Only 1 hour remaining to ship this sale.":   "action_deadline BETWEEN current_timestamp + interval '1 hours' AND current_timestamp + interval '2 hours'",
	}

	for message, timeQuery := range messageTimeQueryMap {
		preDB.Where(timeQuery).Find(&ls)
		for _, l := range ls {
			if err := l.publishPushNotification(message, false, ""); err != nil {
				log.Println("listing shipment push notification error: " + err.Error())
			}
		}
	}

	preDB.Where("action_deadline < current_timestamp").Find(&ls)
	today := time.Now().Weekday()
	if today != time.Saturday && today != time.Sunday && today != time.Monday {
		for _, l := range ls {
			if _, err := l.TriggerEvent(db, strconv.Itoa(int(l.ID)), "failed_to_ship"); err != nil {
				log.Println("listing timeout shipment error: " + err.Error())
			}
		}
	}
}

// UpdateListingsWithNewAddress is used when a seller updates their default addres to update all their listings
func (l *Listing) UpdateListingsWithNewAddress(db *gorm.DB, request []byte) ([]byte, error) {
	var jsonb []byte
	var ls []Listing
	var lvars addressUpdate

	if err := json.Unmarshal(request, &lvars); err != nil {
		return nil, err
	}

	db.Where("seller_profile_id = ?", lvars.SellerProfileID).Where("state NOT IN (?)", "sold, shipped_to_warehouse, time_out_shipment, authenticated, shipped_to_seller, shipped_to_customer, received_by_customer, received_by_seller").Find(&ls)

	for _, li := range ls {
		li.SellerAddressID = lvars.SellerAddressID
		if err := db.Save(&li).Error; err != nil {
			return nil, err
		}
	}

	return jsonb, nil
}

// UploadImage is used to upload images attached to the entity into s3 and append to the photos array
func (l *Listing) UploadImage(jsonb []byte) ([]byte, error) {
	type imageData struct {
		Data string `json:"data"`
	}
	var image imageData
	if err := json.Unmarshal(jsonb, &image); err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer([]byte(image.Data))
	f := base64.NewDecoder(base64.StdEncoding, buf)
	uuid := uuid.New()

	sess := session.Must(session.NewSession())
	uploader := s3manager.NewUploader(sess)
	result, err := uploader.Upload(&s3manager.UploadInput{
		ACL:         aws.String("public-read"),
		Bucket:      aws.String(os.Getenv("UPLOAD_BUCKET")),
		ContentType: aws.String("image/png"),
		Key:         aws.String(fmt.Sprintf("listings/%v", uuid.String())),
		Body:        f,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file, %v", err)
	}

	jmap := map[string]string{
		"url": result.Location,
	}
	jsonb, _ = json.Marshal(jmap)
	return jsonb, nil
}

// VacationToggle goes through all listings of a SellerProfile and toggles their vacation mode
func (l *Listing) VacationToggle(db *gorm.DB, id string, jsonb []byte) ([]byte, error) {
	const (
		vacation = "vacation"
		list     = "list"
		listed   = "listed"
	)

	var (
		state string
		event string
		ls    []Listing
		err   error
		body  struct {
			Enable bool
		}
	)

	err = json.Unmarshal(jsonb, &body)
	if err != nil {
		return nil, err
	}

	switch body.Enable {
	case true:
		state = listed
		event = vacation

	case false:
		state = vacation
		event = list
	}

	err = db.Where("state = ?", state).Where("seller_profile_id = ?", id).Find(&ls).Error
	if err != nil {
		return nil, err
	}

	for _, v := range ls {
		_, err = v.TriggerEvent(db, strconv.FormatUint(uint64(v.ID), 10), event)
		if err != nil {
			return nil, err
		}
	}

	return jsonb, err
}

func (l *Listing) listingProductUpdates(db *gorm.DB) {
	l.Product.LatestListing = l.UpdatedAt

	if l.Product.SoldOut {
		l.Product.LowestListing = l.AskingPrice
		l.Product.SoldOut = false

	} else if l.AskingPrice < l.Product.LowestListing {
		l.Product.LowestListing = l.AskingPrice
		if err := l.lowestListingNotifier(db); err != nil {
			log.Printf("listingProductUpdates:1 error: %v", err)
		}
	}

	if err := l.publishDealsUpdate(); err != nil {
		log.Printf("listingProductUpdates:2 error: %v", err)
	}
}

// The following codeblock randomly generates a string of length 6 containing a string from the given letterBytes string.
// Credit goes to StackOverflow user "icza" and can be found here:
// https://stackoverflow.com/questions/22892120/how-to-generate-a-random-string-of-a-fixed-length-in-golang
const (
	letterBytes   = "123456789ABCDEFGHIJKLMNPQRSTUVWXYZ"
	letterIdxBits = 6                    // 6 bits to represent a letter index
	letterIdxMask = 1<<letterIdxBits - 1 // All 1-bits, as many as letterIdxBits
	letterIdxMax  = 63 / letterIdxBits   // # of letter indices fitting in 63 bits
)

var src = rand.NewSource(time.Now().UnixNano())

// randStringBytesMaskImprSrc generates a randomized string of characters using constraints defined by the above constants
func randStringBytesMaskImprSrc() string {
	length := 6
	b := make([]byte, length)
	// A src.Int63() generates 63 random bits, enough for letterIdxMax characters!
	for i, cache, remain := length-1, src.Int63(), letterIdxMax; i >= 0; {
		if remain == 0 {
			cache, remain = src.Int63(), letterIdxMax
		}
		if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
			b[i] = letterBytes[idx]
			i--
		}
		cache >>= letterIdxBits
		remain--
	}

	return string(b)
}

func (l *Listing) setRandomOrderNumber(db *gorm.DB) {
	var (
		orderNumber string
		isUnique    bool
	)

	for !isUnique {
		li := &Listing{}
		orderNumber = randStringBytesMaskImprSrc()
		db.Where("order_number = ?", orderNumber).First(li)
		if li.ID == 0 {
			isUnique = true
		}
	}

	l.OrderNumber = orderNumber
}
