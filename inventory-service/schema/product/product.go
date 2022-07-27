package product

import (
	"bytes"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/impression"
	"github.com/qor/transition"
)

// Product is remade in the entity specific schema in order to add methods
type Product struct {
	schema.Product
}

// UncategorizedFix fixes products of the Uncategorized subcategory
func (p *Product) UncategorizedFix(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error

		body struct {
			SubcategoryID uint `json:"subcategory_id"`
		}
	)

	err = json.Unmarshal(jsonb, &body)
	if err != nil {
		return nil, err
	}

	err = db.Preload("Subcategory").Where("id = ?", idString).First(p).Error
	if err != nil {
		return nil, err
	}

	if p.Subcategory.Name != "Uncategorized" {
		return nil, errors.New("product is not uncategorized")
	}

	p.SubcategoryID = body.SubcategoryID
	p.Subcategory = nil
	if err = db.Save(p).Error; err != nil {
		return nil, err
	}

	if err = db.Preload("Subcategory").First(p).Error; err != nil {
		return nil, err
	}

	return json.Marshal(p)
}

// BulkCreate is used to create a Product record in the database
func (p *Product) BulkCreate(db *gorm.DB, jsonb []byte) ([]byte, error) {
	type bulkBody struct {
		Products []Product `json:"products"`
	}
	var bb bulkBody
	if err := json.Unmarshal(jsonb, &bb); err != nil {
		return nil, err
	}
	notAlnum := regexp.MustCompile(`[^0-9A-Za-z\s]+`)

	for _, tp := range bb.Products {

		tp.SetState("approved")

		if db.NewRecord(&tp) {
			if err := db.Create(&tp).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf("the product with id=%v already exists", tp.ID)
		}

		db.Preload("Listings").Preload("Brand").Preload("Subcategory.Category").Find(&tp)

		tsVector := strings.ToLower(tp.Name) + " " + strings.ToLower(tp.Brand.Name) + " " + strings.ToLower(tp.Subcategory.Name) + " " + strings.ToLower(tp.Subcategory.Category.Name) + " " + strings.ToLower(tp.Color) + " " + strings.ToLower(tp.SKU)
		tsVector = notAlnum.ReplaceAllString(tsVector, "")

		tp.SearchVector = tsVector
		tp.Handle = schema.GenerateHandle(tp.Brand.Name + " " + tp.Name + " " + tp.Color)
		if err := db.Save(&tp).Error; err != nil {
			return nil, err
		}
	}

	resp := map[string]string{
		"message": "successfully batch created",
	}
	jsonb, _ = json.Marshal(resp)

	return jsonb, nil
}

// CheapestListings returns the cheapest listing for a product for each size from the database or cache
func (p *Product) CheapestListings(cache *schema.ElastiCache, pidString string) ([]byte, error) {
	var (
		err      error
		response string
		riJSON   []byte

		ri = CheapestListingsCacheInput{PIDString: pidString}
	)

	if response, err = cache.GetListingsByProductID(pidString); err != nil && err.Error() != schema.NilResponse {
		log.Printf("ElasiCache.Retrieval error: %v", err)
	} else if response != "" {
		if riJSON, err = json.Marshal(ri); err != nil {
			return nil, err
		}
		err = schema.QueueCacheReadThrough("cheapest_listings", riJSON, false)
	} else {
		response, err = CheapestListingsCacheReadThrough(ri)
	}

	return []byte(response), err
}

// CheapestListingsCacheInput ...
type CheapestListingsCacheInput struct {
	PIDString string
}

// CheapestListingsCacheReadThrough retrieves the cheapest listing for a product for each size from the database or cache,
// puts them in the cache, and returns them.
func CheapestListingsCacheReadThrough(in CheapestListingsCacheInput) (response string, err error) {
	var (
		ls       []schema.Listing
		lsJSON   []byte
		cheapest = map[string]schema.Listing{}
		db       = schema.ConnectDB()
		ec       = schema.NewElastiCache(false)
	)
	defer db.Close()
	defer ec.Close()

	if err = db.Where("product_id = ? AND state = ?", in.PIDString, "listed").
		Order("asking_price").
		Order("action_deadline").
		Find(&ls).Error; err != nil {
		return response, err
	}

	for _, l := range ls {
		if cheapest[l.Size].ID == 0 {
			cheapest[l.Size] = l
		}
	}

	ls = []schema.Listing{}
	for _, l := range cheapest {
		ls = append(ls, l)
	}

	if lsJSON, err = json.Marshal(&ls); err != nil {
		return response, err

	} else if err = ec.PutListingsByProductID(in.PIDString, string(lsJSON)); err != nil {
		log.Printf("ElastiCache.PutListingsByProductID error: %v", err)
	}

	return string(lsJSON), nil
}

// FilterInput ...
type FilterInput struct {
	Cache        *schema.ElastiCache
	Terms        schema.ProductFilterTerms
	QueryString  string
	Offset       int
	Limit        int
	ApprovedOnly bool
}

// Filter returns all Product records that match the given filter and pagination from the database or cache
func (p *Product) Filter(in FilterInput) ([]byte, error) {
	var (
		err      error
		count    int
		results  string
		response string
		riJSON   []byte

		ri = FilterCacheInput{
			Terms:        &in.Terms,
			Offset:       in.Offset,
			Limit:        in.Limit,
			QueryString:  in.QueryString,
			ApprovedOnly: in.ApprovedOnly,
		}
	)

	if in.ApprovedOnly {
		in.Terms.States = []string{"approved"}
	}

	if count, results, err = in.Cache.GetProductFilterResultsByTerms(in.Terms, in.QueryString, in.Limit, in.Offset); err != nil {
		log.Printf("ElasiCache.GetProductFilterResultsByTerms error: %v", err)
	} else if results != "" {
		if riJSON, err = json.Marshal(ri); err != nil {
			return nil, err
		}

		err = schema.QueueCacheReadThrough("products_filter", riJSON, false)
		response = fmt.Sprintf(
			`{"offset":%v,"limit":%v,"count":%v,"results":%v}`,
			in.Offset, in.Limit, count, results,
		)
	} else {
		response, err = FilterCacheReadThrough(ri)
	}

	return []byte(response), err
}

// FilterCacheInput ...
type FilterCacheInput struct {
	Terms        *schema.ProductFilterTerms
	QueryString  string
	Offset       int
	Limit        int
	ApprovedOnly bool
}

// FilterCacheReadThrough finds and paginates all Product records in the databse that match the given filter,
// puts them in the cache, and returns them.
func FilterCacheReadThrough(in FilterCacheInput) (string, error) {
	var (
		err         error
		count       int
		queryString string
		response    string
		spsJSON     []byte

		s    = &schema.Subcategory{}
		db   = schema.ConnectDB()
		ec   = schema.NewElastiCache(false)
		ps   = []Product{}
		sps  = []schema.Product{}
		sfdb = db
	)
	defer db.Close()
	defer ec.Close()

	// set restrictions, since this is used with FilterApproved only
	if in.ApprovedOnly {
		in.Terms.States = []string{"approved"}
		if err = db.Where("name = ?", "Uncategorized").First(s).Error; err != nil {
			return response, err
		}
		sfdb = sfdb.Where("subcategory_id != ?", strconv.FormatUint(uint64(s.ID), 10))
	}

	if in.QueryString != "" {
		qlist := strings.Fields(in.QueryString)
		for i := range qlist {
			qlist[i] = strings.ToLower(qlist[i])
			qlist[i] = qlist[i] + ":*"
			queryString = strings.Join(qlist[:], "|")
		}

		sfdb = sfdb.Where("search_vector @@ to_tsquery(?)", queryString).
			Order("ts_rank(search_vector, to_tsquery('" + queryString + "')) DESC")
	}

	sfdb = SortAndFilter(sfdb, db, *in.Terms)
	if err = sfdb.Table("products").Where("deleted_at IS NULL").Count(&count).Error; err != nil {

		return response, err
	}

	sfdb = sfdb.Preload("Brand").Preload("Subcategory.Category").Offset(in.Offset).Limit(in.Limit)
	if err = sfdb.Find(&ps).Error; err != nil {

		return response, err
	}

	for _, p := range ps {
		sps = append(sps, p.Product)
	}

	if in.ApprovedOnly {
		if err = ec.PutProductFilterResultsByTerms(sps, in.QueryString, *in.Terms, in.Limit, in.Offset, count); err != nil {
			log.Printf("ElastiCache.PutProductFilterResultsByTerms error: %v", err.Error())
		}
	}

	if spsJSON, err = json.Marshal(&sps); err != nil {
		return response, err
	}

	response = fmt.Sprintf(
		`{"offset":%v,"limit":%v,"count":%v,"results":%v}`,
		in.Offset, in.Limit, count, string(spsJSON),
	)

	return response, nil
}

// FindMultiple returns a paginated list of the products given by the ids
func (p *Product) FindMultiple(db *gorm.DB, idsString string, offset, limit int) ([]byte, error) {
	var jsonb []byte
	var ps []Product
	var idStrings = strings.Split(idsString, "+")

	ids := make([]uint64, len(idStrings))
	for i, value := range idStrings {
		id, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}

	db = db.Preload("Brand").Preload("Subcategory.Category").Order("name").Where("id in (?)", ids)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	finalResults := paginator.Query(&ps)

	jsonb, _ = json.Marshal(finalResults)

	return jsonb, nil
}

// GetArbitraryViews returns the number of impressions the given Product has within the given timespan in days
func (p *Product) GetArbitraryViews(db *gorm.DB, idString string, timeSpanString string) ([]byte, error) {
	timeSpan, err := strconv.ParseUint(timeSpanString, 10, 32)
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}
	var i *impression.Impression
	count := i.GetCount(db, "products", uint(id), uint(timeSpan))

	jsonb, err := json.Marshal(count)

	return jsonb, err
}

// GetLowestListings gets a list of products with the highest outstanding offers
func (p *Product) GetLowestListings(db *gorm.DB, offset, limit int) ([]byte, error) {
	var (
		err   error
		jsonb []byte
		ps    []Product
	)

	db = db.Table("products").
		Order("lowest_listing ASC").
		Where("lowest_listing > 0")

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&ps)
	jsonb, err = json.Marshal(results)
	return jsonb, err
}

// GetNewListingsCount gets the number of new listings (within 14 days old) for a given product
func (p *Product) GetNewListingsCount(db *gorm.DB, id uint, countOffset int) uint {
	var ls []schema.Listing
	var count uint

	db.Table("listings").
		Where("product_id = ?", id).
		Where("listings.state = ?", "listed").
		Where(fmt.Sprint("listings.action_deadline::date > now()::date + interval '76 days'")).
		Find(&ls).Count(&count)

	if int(count)+countOffset < 0 {
		return count
	}
	return uint(int(count) + countOffset)
}

// HighestOffers returns a paginated list of Product records with the highest outstanding offers from the database or cache
func (p *Product) HighestOffers(cache *schema.ElastiCache, offset, limit int) ([]byte, error) {
	var (
		err      error
		response string
		riJSON   []byte

		ri = HighestOffersReadThroughInput{Offset: offset, Limit: limit}
	)

	if response, err = cache.GetHighestOffers(limit, offset); err != nil && err.Error() != schema.NilResponse {
		log.Printf("ElasiCache.Retrieval error: %v", err)
	} else if response != "" {
		if riJSON, err = json.Marshal(ri); err != nil {
			return nil, err
		}
		err = schema.QueueCacheReadThrough("highest_offers", riJSON, false)
	} else {
		response, err = HighestOffersReadThrough(ri)
	}
	return []byte(response), err
}

// HighestOffersReadThroughInput ...
type HighestOffersReadThroughInput struct {
	Limit  int
	Offset int
}

// HighestOffersReadThrough retrieves a paginated list of Product records with the highest outstanding offers,
// puts them in the cache, and returns them.
func HighestOffersReadThrough(in HighestOffersReadThroughInput) (string, error) {
	var (
		err error
		ps  []Product

		db = schema.ConnectDB()
		ec = schema.NewElastiCache(false)
	)
	defer db.Close()
	defer ec.Close()

	db = db.Table("products").
		Order("highest_offer DESC").
		Where("highest_offer > 0").
		Preload("Subcategory.Category").
		Preload("Brand")

	paginator := &schema.Paginator{DB: db, Offset: in.Offset, Limit: in.Limit}
	results := paginator.Query(&ps)
	jsonb, err := json.Marshal(results)

	if err = ec.PutHighestOffers(string(jsonb), in.Limit, in.Offset); err != nil {
		log.Printf("ElastiCache.PutHighestOffers error: %v", err.Error())
	}

	return string(jsonb), err
}

//SetAllNewOrdersCount sets the NewOrderCount for the past 14 days for every product
func (p *Product) SetAllNewOrdersCount(db *gorm.DB) {
	var lids []string
	db.Model(p).UpdateColumn("total_new_orders", 0)
	db.Table("state_change_logs").Where("refer_table = 'listings' AND state_change_logs.to = 'sold' AND created_at > now()::date - interval '14 days'").Pluck("refer_id", &lids)

	for _, v := range lids {
		if v != "" {
			var l schema.Listing
			db.Table("listings").Preload("Product").Find(&l, v)
			p := l.Product
			p.TotalNewOrders++
			if err := db.Save(p).Error; err != nil {
				log.Printf("error occured with SetAllNewOrdersCount: %v", err.Error())
			}
		}
	}
}

// SortAndFilter sets the where and order clauses for the Product based on provided sort and filtering parameters
func SortAndFilter(db, cleanDB *gorm.DB, terms schema.ProductFilterTerms) *gorm.DB {
	pids := make(map[int]int)

	if terms.PriceFloor != -1 || terms.PriceCeiling != -1 {
		var tempPids []int
		ldb := cleanDB.Table("listings").Where("asking_price between (?) and (?)", terms.PriceFloor, terms.PriceCeiling).Where("state in (?)", "listed")
		ldb.Pluck("DISTINCT(product_id)", &tempPids)

		if len(tempPids) == 0 {
			db = db.Where("id = -1")
			return db
		}

		for _, v := range tempPids {
			pids[v] = v
		}
	}

	if len(terms.Sizes) > 0 {
		var tempPids []int
		ldb := cleanDB.Table("listings").Where("size in (?)", terms.Sizes).Where("state in (?)", "listed")
		ldb.Pluck("DISTINCT(product_id)", &tempPids)

		if len(tempPids) == 0 {
			db = db.Where("id = -1")
			return db
		}

		if len(pids) == 0 {
			for _, v := range tempPids {
				pids[v] = v
			}
		} else {
			pids = getIntersection(pids, tempPids)

			if len(pids) == 0 {
				db = db.Where("id = -1")
				return db
			}
		}
	}

	if terms.Availability != "" {
		switch terms.Availability {
		case "available":
			db = db.Where("sold_out = ?", false)
		case "sold_out":
			db = db.Where("sold_out = ?", true)
		case "all":
			db = db.Order("sold_out")
		}
	}

	if len(terms.Subcategories) > 0 {
		db = db.Where("subcategory_id in (?)", terms.Subcategories)
	}

	if len(terms.Brands) > 0 {
		db = db.Where("brand_id in (?)", terms.Brands)
	}

	if len(terms.States) == 1 {
		db = db.Where("state = ?", terms.States[0])
	} else if len(terms.States) > 1 {
		db = db.Where("state in (?)", terms.States)
	}

	switch terms.SortString {
	case "popular":
		db = db.Order(fmt.Sprintf("weekly_views %v", terms.Desc))
	case "new":
		db = db.Order(fmt.Sprintf("created_at %v", terms.Desc))
	case "id":
		db = db.Order(fmt.Sprintf("id %v", terms.Desc))
	case "name":
		db = db.Order(fmt.Sprintf("name %v", terms.Desc))
	case "total_views":
		db = db.Order(fmt.Sprintf("total_views %v", terms.Desc))
	case "new_orders":
		db = db.Order(fmt.Sprintf("total_new_orders %v", terms.Desc))
	case "lowest_price":
		db = db.Order(fmt.Sprintf("lowest_listing asc"))
	case "highest_price":
		db = db.Order(fmt.Sprintf("lowest_listing desc"))
	case "latest_listing":
		db = db.Order(fmt.Sprintf("latest_listing %v", terms.Desc))
	}
	if len(pids) > 0 {
		keys := make([]int, 0, len(pids))
		for i := range pids {
			keys = append(keys, i)
		}
		db = db.Where("id in (?)", keys)
	}

	return db
}

//getIntersection is a helper function to get the intersection of the provided product ID map and product ID array.
func getIntersection(inputPids map[int]int, newPids []int) map[int]int {
	results := make(map[int]int)

	for _, v := range newPids {
		if inputPids[v] != 0 {
			results[v] = v
		}
	}

	return results

}

// ToNotifyAppend adds entries to a product's ToNotify attribute
func (p *Product) ToNotifyAppend(db *gorm.DB, idString string, requestBody []byte) error {
	var (
		new   []schema.Notifee
		out   []schema.Notifee
		n     schema.Notifee
		id    uint64
		val   driver.Value
		jsonb []byte
		err   error

		body struct {
			UserID string   `json:"user_id"`
			Sizes  []string `json:"sizes"`
		}

		outmap = map[string]bool{}
	)

	id, err = strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return err
	}

	db.First(p, id)
	json.Unmarshal(requestBody, &body)
	n.UserID = body.UserID
	val, _ = p.ToNotify.Value()
	if val != nil {
		json.Unmarshal(val.([]byte), &out)
	}

	for _, v := range body.Sizes {
		n.Size = v
		new = append(new, n)
	}

	for _, v := range out {
		if v.UserID == body.UserID {
			outmap[v.Size] = true
		}
	}

	for _, v := range new {
		if !outmap[v.Size] {
			out = append(out, v)
		}
	}

	jsonb, err = json.Marshal(out)
	if err != nil {
		return err
	}

	p.ToNotify.Scan(jsonb)
	err = db.Save(p).Error

	return err
}

// GetListingsByProduct gets all listings for a given product
func (p *Product) GetListingsByProduct(db *gorm.DB, offset, limit int, idstr string) ([]byte, error) {
	var (
		err   error
		jsonb []byte
		ps    []Product
	)

	db = db.Table("listings").
		Where("product_id = ?", idstr)

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&ps)
	jsonb, err = json.Marshal(results)
	return jsonb, err
}

// Touch increments a Products PageViews attibute when called
func (p *Product) Touch(db *gorm.DB, idString string, uuid string) ([]byte, error) {
	var jsonb []byte
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	if err = db.Preload("Subcategory.Category").First(p, id).Error; err != nil {
		return nil, err
	}

	i := &impression.Impression{}
	i.UserID = uuid
	i.ProductID = uint(id)
	i.CategoryID = uint(p.Subcategory.CategoryID)
	i.SubcategoryID = uint(p.SubcategoryID)
	i.BrandID = uint(p.BrandID)
	i.Create(db)
	i.SetCount(db, "products", uint(id))
	i.SetCount(db, "categories", uint(p.Subcategory.CategoryID))
	i.SetCount(db, "subcategories", uint(p.SubcategoryID))
	i.SetCount(db, "brands", uint(p.BrandID))

	err = db.Preload("Impressions").Preload("Subcategory.Category").Preload("Brand").First(p, id).Error

	jsonb, _ = json.Marshal(p)
	return jsonb, err
}

// UploadImage is used to upload images attached to the entity into s3 and append to the photos array
func (p *Product) UploadImage(jsonb []byte) ([]byte, error) {
	const (
		entity     = "products"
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
		b           = bytes.NewBuffer(nil)
		response    = map[string]string{}
		sess        = session.Must(session.NewSession())
		uploader    = s3manager.NewUploader(sess)
	)

	if err = json.Unmarshal(jsonb, &imgdata); err != nil {
		return nil, err
	}

	b.Write([]byte(imgdata.Data))
	imgfile = base64.NewDecoder(base64.StdEncoding, b)
	if img, _, err = image.Decode(imgfile); err != nil {
		return nil, err
	}

	optimgs = schema.OptimizeImage(img)

	for k, v := range optimgs {
		var (
			result *s3manager.UploadOutput

			key = fmt.Sprintf("%v/%v-%v", entity, uuid4.String(), k)
		)
		b.Reset()

		if err = png.Encode(b, v); err != nil {
			return nil, err
		}

		if result, err = uploader.Upload(&s3manager.UploadInput{
			ACL:         &acl,
			Bucket:      &bkt,
			ContentType: &contentType,
			Key:         &key,
			Body:        b,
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

func (p *Product) preload(db *gorm.DB) *gorm.DB {
	return db.Preload("Listings").Preload("Brand").Preload("Subcategory")
}

func (p *Product) preloadStateLog(db *gorm.DB) {
	scl := transition.GetStateChangeLogs(&p, db)
	p.StateChangeLogs = scl
}
