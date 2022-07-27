package brand

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/impression"
)

// Brand is remade in the entity specific schema in order to add methods
type Brand struct {
	schema.Brand
}

//FilterTerms is a helper struct for the filtering of listings
type FilterTerms struct {
	IsActive   string
	SortString string
	Desc       string
}

// Filter finds and paginates all Brand records that match the given filter
func (b *Brand) Filter(db *gorm.DB, offset, limit int, terms FilterTerms) []byte {
	var bs []Brand
	var jsonb []byte

	db = SortAndFilter(db, terms)

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}

	finalResults := paginator.Query(&bs)
	jsonb, _ = json.Marshal(finalResults)
	return jsonb
}

// FindMultiple finds multiple Brand records by id
func (b *Brand) FindMultiple(db *gorm.DB, idsString string) ([]byte, error) {
	var jsonb []byte
	idStrings := strings.Split(idsString, "+")

	db.Where("id in (?)", idStrings).Find(&b)
	jsonb, _ = json.Marshal(b)

	return jsonb, nil
}

// GetArbitraryViews returns the number of impressions the given Brand has within the given timespan in days
func (b *Brand) GetArbitraryViews(db *gorm.DB, idString string, timeSpanString string) ([]byte, error) {
	timeSpan, err := strconv.ParseUint(timeSpanString, 10, 32)
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}
	var i *impression.Impression
	count := i.GetCount(db, "brands", uint(id), uint(timeSpan))

	jsonb, err := json.Marshal(count)

	return jsonb, err
}

// GetNewListingsCount gets the number of new listings (within 14 days old) for a given brand
func (b *Brand) GetNewListingsCount(db *gorm.DB, id uint, countOffset int) uint {
	var ls []schema.Listing
	var count uint

	db.Table("listings").
		Joins("JOIN products on products.id = listings.product_id").
		Where("products.brand_id = ?", id).
		Where("listings.state = ?", "listed").
		Where(fmt.Sprintf("listings.action_deadline::date > now()::date + interval '76 days'")).
		Find(&ls).Count(&count)

	if int(count)+countOffset < 0 {
		return count
	}
	return uint(int(count) + countOffset)
}

// Search returns a paginated list of Brand entites matching the provided search query, and filtered by the given terms
func (b *Brand) Search(db *gorm.DB, queryString string, offset, limit int, ft FilterTerms) ([]byte, error) {
	var bs []Brand
	var jsonb []byte
	query := fmt.Sprintf("%%(%v)%%", strings.ToLower(queryString))

	db = db.Where("id::varchar SIMILAR TO ? OR lower(name) SIMILAR TO ?", query, query)

	// db = SortAndFilter(db, ft)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&bs)

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

// SortAndFilter sets the where and order clauses for the Product based on provided sort and filtering parameters
func SortAndFilter(db *gorm.DB, terms FilterTerms) *gorm.DB {

	if terms.IsActive != "" {
		db = db.Where("active is ?", terms.IsActive)
	}

	switch terms.SortString {
	case "id":
		db = db.Order(fmt.Sprintf("id %v", terms.Desc))
	case "name":
		db = db.Order(fmt.Sprintf("name %v", terms.Desc))
	}

	return db
}

// UploadImage is used to upload images attached to the entity into s3 and append to the photos array
func (b *Brand) UploadImage(jsonb []byte) ([]byte, error) {
	const (
		entity     = "brands"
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
