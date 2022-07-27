package order

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/coldbrewcloud/go-shippo/models"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/inbound_shipment"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema/outbound_shipment"
)

// Order is remade in the entity specific schema in order to add methods
type Order struct {
	schema.Order
}

// ShipmentRequest is used for incoming create shipment requests to hold necessary data
type ShipmentRequest struct {
	OrderNumber string  `json:"order_number"`
	AddressID   uint    `json:"address_id"`
	Height      float64 `json:"height"`
	Length      float64 `json:"length"`
	Width       float64 `json:"width"`
	Weight      float64 `json:"weight"`
}

// CreateShipments is used to create an order using an offer in a cross service call.
func (o *Order) CreateShipments(db *gorm.DB, jsonb []byte, sizeInfo []byte) error {
	var (
		err error

		isr ShipmentRequest
		osr ShipmentRequest

		listingValue []byte

		is = &inbound_shipment.InboundShipment{}
		os = &outbound_shipment.OutboundShipment{}

		address struct {
			AddressID uint `json:"seller_address_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &isr); err != nil {
		return err
	}

	if err = json.Unmarshal(jsonb, &osr); err != nil {
		return err
	}

	driverValue, _ := o.Listing.Value()
	listingValue = driverValue.([]byte)
	json.Unmarshal(listingValue, &address)
	isr.AddressID = address.AddressID

	if isr, err = populateShipmentInfo(isr, sizeInfo); err != nil {
		return err
	}

	if osr, err = populateShipmentInfo(osr, sizeInfo); err != nil {
		return err
	}

	if ijsonb, err := json.Marshal(isr); err != nil {
		return err

	} else if _, err = is.Create(db, ijsonb); err != nil {
		return err
	}

	if ojsonb, err := json.Marshal(osr); err != nil {
		return err

	} else if _, err = os.Create(db, ojsonb); err != nil {
		return err
	}

	return nil
}

// EmailOrderConfirmation sends an email to the buyer with purchase information
func (o *Order) EmailOrderConfirmation(db *gorm.DB, orderNumber string) error {
	type Product struct {
		Name   string   `json:"name"`
		Photos []string `json:"photos"`
		SKU    string   `json:"sku"`
	}
	type Listing struct {
		Product Product `json:"product"`
		UserID  string  `json:"user_id"`
		Size    string  `json:"size"`
	}

	var (
		li    Listing
		email schema.PublishOrderUpdateEmailRequestInput
	)

	if err := db.Preload("OutboundShipment.Address").Where("order_number = ?", orderNumber).First(o).Error; err != nil {
		return err
	}

	listing, _ := o.Listing.Value()

	if err := json.Unmarshal(listing.([]byte), &li); err != nil {
		return err
	}

	if li.Product.SKU == "" {
		li.Product.SKU = "N/A"
	}

	email.EmailUserID = o.UserID
	email.SettingsType = "order"
	email.EmailSubject = fmt.Sprintf("Order Confirmed #%v", o.OrderNumber)
	email.EmailHTMLBody = fmt.Sprintf(orderConfirmationToBuyer,
		o.OrderNumber,
		o.OrderNumber,
		o.CreatedAt.Format("02-Jan-2006"),
		o.OutboundShipment.Address.Addressee,
		o.OutboundShipment.Address.StreetAddress,
		o.OutboundShipment.Address.City,
		o.OutboundShipment.Address.State,
		o.OutboundShipment.Address.Zip,
		li.Product.Photos[0],
		li.Product.Name,
		li.Size,
		li.Product.SKU,
		o.ChargeAmount/100)

	schema.PublishOrderUpdateEmailRequest(email)

	return nil
}

//FilterTerms is a helper struct for the filtering of listings
type FilterTerms struct {
	States     []string
	ID         string
	SortString string
	Desc       string
}

// Filter finds all records of this type fitting the filter terms
func (o *Order) Filter(db *gorm.DB, offset uint64, limit uint64, terms FilterTerms) []byte {
	var os []Order
	var jsonb []byte

	db = db.Preload("OutboundShipment.Address")
	db = SortAndFilter(db, terms)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}

	finalResults := paginator.Query(&os)

	jsonb, _ = json.Marshal(finalResults)
	return jsonb
}

//GetOrderByTrackingNumber is used by the admin panel to go to an order detail page when provided with the tracking number
func (o *Order) GetOrderByTrackingNumber(db *gorm.DB, trackingNumber string) []byte {
	var is schema.InboundShipment
	var os schema.OutboundShipment
	var results []byte

	db.Where("TrackingNumber = ?", trackingNumber).First(is)

	if is.OrderNumber == "" {
		db.Where("TrackingNumber = ?", trackingNumber).First(os)
		results, _ = json.Marshal(os.OrderNumber)
		return results
	}

	results, _ = json.Marshal(is.OrderNumber)
	return results
}

func populateShipmentInfo(sr ShipmentRequest, sizeInfo []byte) (ShipmentRequest, error) {
	var (
		err error
		si  struct {
			Category    string `json:"category"`
			Subcategory string `json:"subcategory"`
			Size        string `json:"size"`
		}

		orderNumber = sr.OrderNumber
		addressID   = sr.AddressID

		shoes4to7 = ShipmentRequest{
			Length: 12,
			Width:  8,
			Height: 4,
			Weight: 2,
		}
		shoes7to10 = ShipmentRequest{
			Length: 12,
			Width:  8,
			Height: 4,
			Weight: 3,
		}
		shoes10to12 = ShipmentRequest{
			Length: 16,
			Width:  10,
			Height: 6,
			Weight: 4,
		}
		shoes12to14 = ShipmentRequest{
			Length: 16,
			Width:  10,
			Height: 6,
			Weight: 5,
		}
		sweaters = ShipmentRequest{
			Length: 16,
			Width:  10,
			Height: 6,
			Weight: 2,
		}
		tees = ShipmentRequest{
			Length: 14,
			Width:  10,
			Height: 2,
			Weight: 2,
		}
		shorts = ShipmentRequest{
			Length: 14,
			Width:  10,
			Height: 2,
			Weight: 2,
		}
		// pants = ShipmentRequest{
		// 	Length: 14,
		// 	Width:  10,
		// 	Height: 2,
		// 	Weight: 2,
		// }
		jackets = ShipmentRequest{
			Length: 18,
			Width:  10,
			Height: 2,
			Weight: 3,
		}
		accessories = ShipmentRequest{
			Length: 4,
			Width:  4,
			Height: 4,
			Weight: 1,
		}
		skateboards = ShipmentRequest{
			Length: 33,
			Width:  8.5,
			Height: 5,
			Weight: 5,
		}
	)

	if err = json.Unmarshal(sizeInfo, &si); err != nil {
		return sr, err
	}

	switch si.Category {
	case "Accessories":
		switch si.Subcategory {
		case "Skateboards":
			sr = skateboards
		default:
			sr = accessories
		}
	case "Footwear":
		switch si.Size {
		case "4", "4.5", "5", "5.5", "6", "6.5", "7":
			sr = shoes4to7
		case "7.5", "8", "8.5", "9", "9.5", "10":
			sr = shoes7to10
		case "10.5", "11", "11.5", "12":
			sr = shoes10to12
		case "12.5", "13", "13.5", "14", "14.5", "15", "15.5", "16":
			sr = shoes12to14
		default:
			sr = shoes12to14
		}
	case "Outerwear":
		sr = jackets
	case "Tops":
		switch si.Subcategory {
		case "T-Shirts", "Long Sleeves", "Polos", "Button Ups", "Jerseys", "Activewear":
			sr = tees
		default:
			sr = sweaters
		}
	case "Bottoms":
		sr = shorts
	}

	sr.AddressID = addressID
	sr.OrderNumber = orderNumber

	return sr, nil
}

// Search returns a list of the matching listings for the provided search query
func (o *Order) Search(db *gorm.DB, queryString string, offset uint64, limit uint64, ft FilterTerms) ([]byte, error) {
	var os []Order
	var jsonb []byte
	query := fmt.Sprintf("%%(%v)%%", strings.ToLower(queryString))

	db = db.Where("id::varchar SIMILAR TO ? OR lower(order_number) SIMILAR TO ? OR lower(user_id) SIMILAR TO ?", query, query, query)

	db = SortAndFilter(db, ft)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&os)

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

// SortAndFilter sets the where and order clauses for the Product based on provided sort and filtering parameters
func SortAndFilter(db *gorm.DB, terms FilterTerms) *gorm.DB {
	if terms.ID != "" {
		db = db.Where("user_id = ?", terms.ID)
	}

	if len(terms.States) > 0 {
		db = db.Where("state in (?)", terms.States)
	}

	switch terms.SortString {
	case "order_number":
		db = db.Order(fmt.Sprintf("order_number %v", terms.Desc))
	default:
		db = db.Order("created_at DESC")
	}

	return db
}

//UploadImage is used for uploading pictures to be attached to an Order rejection
func (o *Order) UploadImage(db *gorm.DB, jsonb []byte, idString string) ([]byte, error) {
	type imageData struct {
		Data string `json:"data"`
	}
	var newImage imageData
	var images []string

	db.First(o, idString)

	if err := json.Unmarshal(jsonb, &newImage); err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer([]byte(newImage.Data))
	f := base64.NewDecoder(base64.StdEncoding, buf)
	uuid := uuid.New()

	sess := session.Must(session.NewSession())
	uploader := s3manager.NewUploader(sess)
	result, err := uploader.Upload(&s3manager.UploadInput{
		ACL:         aws.String("public-read"),
		Bucket:      aws.String(os.Getenv("UPLOAD_BUCKET")),
		ContentType: aws.String("image/png"),
		Key:         aws.String(fmt.Sprintf("orders/%v", uuid.String())),
		Body:        f,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file, %v", err)
	}

	jmap := map[string]string{
		"url": result.Location,
	}

	value, err := o.RejectionPhotos.Value()
	if err != nil {
		return nil, err
	}

	json.Unmarshal(value.([]byte), &images)
	images = append(images, result.Location)
	imageJSON, _ := json.Marshal(images)
	o.RejectionPhotos = postgres.Jsonb{RawMessage: json.RawMessage(imageJSON)}
	db.Save(o)

	jsonb, _ = json.Marshal(jmap)
	return jsonb, nil
}

// UserOrders gets all Orders associated with a User ID
func (o *Order) UserOrders(db *gorm.DB, idString string, offset uint64, limit uint64) ([]byte, error) {
	var (
		jsonb []byte
		os    []Order
	)

	db = db.Preload("OutboundShipment").Preload("InboundShipment").Where("user_id = ?", idString)
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&os)

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

//WebhookUpdate receives the webhook updates from Shippo to update the status of a shipment automatically
func (o *Order) WebhookUpdate(db *gorm.DB, jsonb []byte) ([]byte, error) {
	type TrackingStatusLocation struct {
		City    string `json:"city,omitempty"`
		State   string `json:"state,omitempty"`
		Zip     string `json:"zip,omitempty"`
		Country string `json:"country,omitempty"`
	}

	type TrackingStatusElement struct {
		Status        string                  `json:"status,omitempty"`
		StatusDetails string                  `json:"status_details,omitempty"`
		Location      *TrackingStatusLocation `json:"location,omitempty"`
	}

	type shippoTrackingStatus struct {
		TrackingNumber  string                   `json:"tracking_number"`
		Metadata        string                   `json:"metadata,omitempty"`
		AddressFrom     *TrackingStatusLocation  `json:"address_from,omitempty"`
		AddressTo       *TrackingStatusLocation  `json:"address_to,omitempty"`
		TrackingStatus  *TrackingStatusElement   `json:"tracking_status,omitempty"`
		TrackingHistory []*TrackingStatusElement `json:"tracking_history,omitempty"`
	}

	type shippoWebhook struct {
		Carrier string               `json:"carrier"`
		Data    shippoTrackingStatus `json:"data"`
	}

	var shippoData shippoWebhook
	var is schema.InboundShipment
	var os schema.OutboundShipment

	log.Printf("Shippo webhook: " + string(jsonb))

	err := json.Unmarshal(jsonb, &shippoData)
	if err != nil {
		return nil, err
	}

	db.Table("inbound_shipments").Where("tracking_number = ?", shippoData.Data.TrackingNumber).First(&is)
	db.Table("outbound_shipments").Where("tracking_number = ?", shippoData.Data.TrackingNumber).First(&os)

	switch shippoData.Data.TrackingStatus.Status {
	case models.TrackingStatusStatusTransit:
		if is.ID != 0 {
			db.Table("orders").Where("order_number = ?", is.OrderNumber).First(o)
			if o.State == OrderSubmitted {
				_, err := o.TriggerEvent(db, o.OrderNumber, "seller_shipped")
				if err != nil {
					return nil, err
				}
			}
		} else if os.ID != 0 {
			db.Table("orders").Where("order_number = ?", is.OrderNumber).First(o)
			if o.State == WarehouseAccepted {
				_, err := o.TriggerEvent(db, o.OrderNumber, "warehouse_ship")
				if err != nil {
					return nil, err
				}
			} else if o.State == WarehouseRejected {
				_, err := o.TriggerEvent(db, o.OrderNumber, "warehouse_return")
				if err != nil {
					return nil, err
				}
			}
		}

	case models.TrackingStatusStatusDelivered:
		if is.ID != 0 {
			db.Table("orders").Where("order_number = ?", is.OrderNumber).First(o)
			if o.State == SellerShippedToWarehouse {
				_, err := o.TriggerEvent(db, o.OrderNumber, "warehouse_receive")
				if err != nil {
					return nil, err
				}
			}
		} else if os.ID != 0 {
			db.Table("orders").Where("order_number = ?", is.OrderNumber).Find(o)
			if o.State == WarehouseShippedToCustomer {
				_, err := o.TriggerEvent(db, o.OrderNumber, "deliver_to_customer")
				if err != nil {
					return nil, err
				}
			} else if o.State == WarehouseShippedToSeller {
				_, err := o.TriggerEvent(db, o.OrderNumber, "deliver_to_seller")
				if err != nil {
					return nil, err
				}
			}
		}

	}

	return jsonb, nil
}
