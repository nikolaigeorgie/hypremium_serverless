package category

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

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/impression"
)

// Category is remade in the entity specific schema in order to add methods
type Category struct {
	schema.Category
}

// GetArbitraryViews returns the number of impressions the given Category has within the given timespan in days
func (c *Category) GetArbitraryViews(db *gorm.DB, idString string, timeSpanString string) ([]byte, error) {
	timeSpan, err := strconv.ParseUint(timeSpanString, 10, 32)
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}
	var i *impression.Impression
	count := i.GetCount(db, "categories", uint(id), uint(timeSpan))

	jsonb, err := json.Marshal(count)

	return jsonb, err
}

// GetNewListingsCount gets the number of new listings (within 14 days old) for a given category
func (c *Category) GetNewListingsCount(db *gorm.DB, id uint, countOffset int) uint {
	var ls []schema.Listing
	var count uint

	db.Table("listings").
		Joins("JOIN products on products.id = listings.product_id").
		Joins("JOIN subcategories on subcategories.id = products.subcategory_id").
		Where("subcategories.category_id = ?", id).
		Where("listings.state = ?", "listed").
		Where(fmt.Sprintf("listings.action_deadline::date > now()::date + interval '76 days'")).
		Find(&ls).Count(&count)

	if int(count)+countOffset < 0 {
		return count
	}
	return uint(int(count) + countOffset)
}

// UploadImage is used to upload images attached to the entity into s3 and append to the photos array
func (c *Category) UploadImage(jsonb []byte) ([]byte, error) {
	const (
		entity     = "categories"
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
