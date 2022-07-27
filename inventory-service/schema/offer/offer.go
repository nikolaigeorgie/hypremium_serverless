package offer

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema/listing"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Offer is remade in the entity specific schema in order to add methods
type Offer struct {
	schema.Offer
}

// Accept takes an Offer and ListingId and creates an order with it
func (o *Offer) Accept(db *gorm.DB, idString string, jsonb []byte) (response []byte, err error) {
	var (
		id uint64

		l = &listing.Listing{}
	)

	if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err
	}

	tx := db.Begin()

	if err = tx.Error; err != nil {
		tx.Rollback()
		return response, err

	} else if err = tx.Set("gorm:query_option", "FOR UPDATE").First(o, id).Error; err != nil {
		tx.Rollback()
		return response, err

	} else if o.Accepted {
		tx.Rollback()
		return response, fmt.Errorf("offer accept error: offer has already been accepted")
	}

	if jsonb, err = l.CreateFromOfferAndPurchase(tx, id, jsonb); err != nil {
		tx.Rollback()
		return response, err
	}

	// add necessary info to newly accepted offer
	o.OrderNumber = l.OrderNumber
	o.Accepted = true
	if err = tx.Save(o).Error; err != nil {
		tx.Rollback()
		return response, err
	} else if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		return response, err
	}

	o.setProductHighest(db, o.ProductID)

	if err = o.sendOfferAcceptanceEmail(db, o.UserID, o.ID); err != nil {
		return response, err
	}

	oJsonb, _ := json.Marshal(o)
	response = []byte(fmt.Sprintf(`{"offer":%v,"listing":%v}`, string(oJsonb), string(jsonb)))
	return response, err
}

// AcceptWithListing takes an Offer and Listing and creates an order for the it
func (o *Offer) AcceptWithListing(db *gorm.DB, oidString string, lidString string) (response []byte, err error) {
	var (
		oid uint64
		lid uint64

		l = &listing.Listing{}
	)

	if oid, err = strconv.ParseUint(oidString, 10, 32); err != nil {
		return response, err
	} else if lid, err = strconv.ParseUint(lidString, 10, 32); err != nil {
		return response, err
	}

	tx := db.Begin()

	if err = tx.Error; err != nil {
		tx.Rollback()
		return response, err

	} else if err = tx.Set("gorm:query_option", "FOR UPDATE").First(o, oid).Error; err != nil {
		tx.Rollback()
		return response, err

	} else if err = tx.Set("gorm:query_option", "FOR UPDATE").First(l, lid).Error; err != nil {
		tx.Rollback()
		return response, err
	}

	// validate that offer hasn't been accepted and that listing data matches
	if o.Accepted {
		tx.Rollback()
		return response, fmt.Errorf("offer.AcceptWithListing error: offer has already been accepted")
	} else if l.State != "held" {
		tx.Rollback()
		return response, fmt.Errorf("offer.AcceptWithListing error: listing not in held state")
	} else if o.ProductID != l.ProductID {
		tx.Rollback()
		return response, fmt.Errorf("offer.AcceptWithListing error: offer and listing different products")
	} else if o.Size != l.Size {
		tx.Rollback()
		return response, fmt.Errorf("offer.AcceptWithListing error: offer and listing different sizes")
	}

	// initiate purchase of listing
	l.AskingPrice = o.ChargeAmount / 100
	if err = tx.Save(l).Error; err != nil {
		tx.Rollback()
		return response, err

	}

	if _, err = l.TriggerEvent(tx, lidString, "purchase"); err != nil {
		tx.Rollback()
		return response, err
	}

	// add necessary info to newly accepted offer
	o.Accepted = true
	o.OrderNumber = l.OrderNumber
	if err = tx.Save(o).Error; err != nil {
		tx.Rollback()
		return response, err

	} else if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		return response, err

	}

	// publish order creation to shipping-service
	input := listing.PublishOrderCreationInput{
		AddressID:    o.AddressID,
		UserID:       o.UserID,
		ChargeAmount: l.AskingPrice * 100,
		OrderNumber:  l.OrderNumber,
		FromOffer:    true,
	}

	if err = l.PublishOrderCreation(input); err != nil {
		return nil, err
	}

	o.setProductHighest(db, o.ProductID)

	o.sendOfferAcceptanceEmail(db, o.UserID, o.ID)

	ojson, _ := json.Marshal(o)
	ljson, _ := json.Marshal(l)
	response = []byte(fmt.Sprintf(`{"offer":%v,"listing":%v}`, string(ojson), string(ljson)))
	return response, err
}

// Hide hides the given offer from the given user
func (o *Offer) Hide(db *gorm.DB, idString string, uid string) ([]byte, error) {
	if id, err := strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(o, id).Error; err != nil {
		return nil, err
	}

	o.HiddenUserIDs = append(o.HiddenUserIDs, uid)
	if err := db.Save(o).Error; err != nil {
		return nil, err
	}

	hideFields(o)
	jsonb, _ := json.Marshal(o)
	return jsonb, nil
}

// Highest returns the highest offer for the given product and size
func (o *Offer) Highest(db *gorm.DB, pidString string, size string) ([]byte, error) {
	size = strings.Replace(size, "%20", " ", -1)
	if err := db.Order("charge_amount desc").Where("accepted = ? AND product_id = ? AND size = ?", false, pidString, size).First(o).Error; err != nil {
		return nil, err
	}

	hideFields(o)
	jsonb, _ := json.Marshal(o)
	return jsonb, nil
}

// ListHighestInput defines the input for ListOffers
type ListHighestInput struct {
	DB     *gorm.DB
	UID    string
	Offset int
	Limit  int
}

// ListHighest returns the highest offers for each product_id and size listed with the given SellerProfileID
func (o *Offer) ListHighest(in ListHighestInput) ([]byte, error) {
	var (
		ls []*schema.Listing

		db       = in.DB
		os       = []Offer{}
		uniqueLs = map[uint]map[string]*schema.Listing{}
	)

	db.Table("listings").Preload("Product").Order("asking_price").
		Where("state = ? AND user_id = ?", "listed", in.UID).Find(&ls)

	for _, l := range ls {
		if uniqueLs[l.ProductID] == nil {
			uniqueLs[l.ProductID] = map[string]*schema.Listing{l.Size: l}
		} else if uniqueLs[l.ProductID][l.Size] == nil {
			uniqueLs[l.ProductID][l.Size] = l
		}
	}

	for pid, uniqueSizes := range uniqueLs {
		for size, listing := range uniqueSizes {
			offer := &Offer{}

			err := db.Table("offers").Order("charge_amount desc").Order("created_at").
				Where("accepted = ? AND product_id = ? AND size = ?", false, pid, size).
				Not("? = ANY (hidden_user_ids)", in.UID).First(offer).Error

			if err == nil {
				offer.Listing = listing
				os = append(os, *offer)
			} else if err != gorm.ErrRecordNotFound {
				return nil, err
			}
		}
	}

	sort.Slice(os, func(i, j int) bool { return os[i].CreatedAt.After(os[j].CreatedAt) })
	count := len(os)

	hideFieldsMultiple(os)
	resultJsonb, _ := json.Marshal(customListPagination(os, in.Offset, in.Limit))
	response := fmt.Sprintf(
		`{"offset":%v,"limit":%v,"count":%v,"results":%v}`,
		in.Offset, in.Limit, count, string(resultJsonb),
	)
	return []byte(response), nil
}

// ListOffersInput defines the input for ListOffers
type ListOffersInput struct {
	DB        *gorm.DB
	UID       string
	PidString string
	Size      string
	Offset    int
	Limit     int
}

// ListOffers returns a paginated list of offers for a given size, product_id paginated,
// along with a list of all listing ids for listings with the given seller_profile_id, size, and product_id
func (o *Offer) ListOffers(in ListOffersInput) ([]byte, error) {
	var (
		err   error
		lids  []int64
		count int

		db = in.DB
		os = []Offer{}
	)

	err = db.Table("listings").Order("asking_price").Order("created_at").
		Where("state = ? AND user_id = ? AND size = ? AND product_id = ?", "listed", in.UID, in.Size, in.PidString).
		Pluck("id", &lids).Error

	if err != nil {
		return nil, err
	}

	db = db.Table("offers").Preload("Product.Brand").Order("charge_amount desc").Order("created_at").
		Where("accepted = ? AND product_id = ? AND size = ?", false, in.PidString, in.Size).
		Not("(? = ANY (hidden_user_ids))", in.UID)

	if err = db.Find(&os).Count(&count).Error; err != nil {
		return nil, err

	} else if err = db.Offset(in.Offset).Limit(in.Limit).Find(&os).Error; err != nil {
		return nil, err
	}

	hideFieldsMultiple(os)
	resultJsonb, _ := json.Marshal(os)
	lidJsonb, _ := json.Marshal(lids)
	response := fmt.Sprintf(
		`{"offset":%v,"limit":%v,"count":%v,"listing_ids":%v,"results":%v}`,
		in.Offset, in.Limit, count, string(lidJsonb), string(resultJsonb),
	)
	return []byte(response), nil
}

// notifySellers is used to notify sellers when a new highest offer is created that fits their listing
func (o *Offer) notifySellers(db *gorm.DB, p *schema.Product) {
	var ls []schema.Listing
	toNotify := map[uint]schema.Listing{}
	o.Product = p

	if err := db.Where(
		"state = ? AND product_id = ? AND size = ?",
		listing.Listed, o.ProductID, o.Size,
	).Find(&ls).Error; err != nil {
		log.Printf("Offer.notifySellers:1 error: %v \n", err)
		return
	}

	for _, l := range ls {
		toNotify[l.SellerProfileID] = l
	}

	for id, l := range toNotify {
		o.Listing = &l
		if err := o.publishPushNotification("An offer has been made on a product you have listed.", true, id); err != nil {
			log.Printf("Offer.notifySellers:2 error: %v \n", err)
		}
	}
}

// UserOffersInput defines the input for ListOffers
type UserOffersInput struct {
	DB       *gorm.DB
	IDString string
	Offset   int
	Limit    int
}

// UserOffers gets all Offers associated with a User ID
func (o *Offer) UserOffers(in UserOffersInput) ([]byte, error) {
	var (
		err       error
		priceInfo map[uint]map[string]listing.LowestAndHighest
		l         listing.Listing
		os        []Offer
		ls        []listing.Listing
		count     int
		cleanDB   = in.DB
	)

	db := in.DB.Preload("Product").Where("accepted = ? AND user_id = ?", false, in.IDString)
	if err = db.Find(&os).Count(&count).Error; err != nil {
		return nil, err

	} else if err = db.Offset(in.Offset).Limit(in.Limit).Find(&os).Error; err != nil {
		return nil, err
	}

	for _, o := range os {
		l = listing.Listing{}
		l.ProductID = o.ProductID
		l.Size = o.Size
		ls = append(ls, l)
	}
	if priceInfo, err = l.GetProductSizePriceInfo(cleanDB, ls); err != nil {
		return nil, err
	}
	priceInfoJSON, _ := json.Marshal(priceInfo)

	hideFieldsMultiple(os)
	resultJsonb, _ := json.Marshal(os)
	response := fmt.Sprintf(
		`{"offset":%v,"limit":%v,"count":%v,"results":%v,"price_info":%v}`,
		in.Offset, in.Limit, count, string(resultJsonb), string(priceInfoJSON),
	)

	return []byte(response), nil
}

func (o *Offer) sendOfferAcceptanceEmail(db *gorm.DB, uidString string, oid uint) error {
	var (
		email  schema.PublishEmailRequestInput
		err    error
		cdb    = db
		photos []string
		value  driver.Value
	)

	cdb = cdb.Preload("Product").Find(o, oid)

	email.SettingsType = "order"
	email.EmailUserID = o.UserID

	p := message.NewPrinter(language.English)
	price := p.Sprintf("%d", o.ChargeAmount/100)

	if o.Product.SKU == "" {
		o.Product.SKU = "N/A"
	}

	value, err = o.Product.Photos.Value()
	if err != nil {
		return err
	}

	err = json.Unmarshal(value.([]byte), &photos)
	if err != nil {
		return err
	}

	email.EmailHTMLBody = fmt.Sprintf(offerAccepted, o.OrderNumber, o.OrderNumber, time.Now().Format("02-Jan-2006"), photos[0], o.Product.Name, o.Product.SKU, price, price)
	email.EmailSubject = "Your offer has been accepted by a seller"

	err = o.publishOfferUpdateEmailRequest(email)

	return err
}

func (o *Offer) setProductHighest(db *gorm.DB, pid uint) {
	err := db.Preload("Product").
		Order("charge_amount desc").
		Where("accepted = ? AND product_id = ?", false, pid).
		First(o).Error
	if err == gorm.ErrRecordNotFound {
		p := &schema.Product{}
		p.ID = pid

		if err = db.First(p).Error; err != nil {
			log.Printf("Offer.setProductHighest:1 error: %v", err)
			return
		} else if err = db.Model(p).Update("highest_offer", 0).Error; err != nil {
			log.Printf("Offer.setProductHighest:2 error: %v", err)
			return
		}

		return
	} else if err != nil {
		log.Printf("Offer.setProductHighest:3 error: %v", err)
		return
	}

	if err = db.Model(o.Product).Update("highest_offer", o.ChargeAmount).Error; err != nil {
		log.Printf("Offer.setProductHighest:4 error: %v", err)
		return
	}
}

func (o *Offer) updateProductHighest(db *gorm.DB, p *schema.Product) {
	if err := db.Model(p).Update("highest_offer", o.ChargeAmount).Error; err != nil {
		log.Printf("Offer.updateProductHighest:1 error: %v", err)
	}
}

func customListPagination(os []Offer, offset, limit int) []Offer {
	if offset > len(os) {
		return []Offer{}

	} else if offset+limit > len(os) {
		return os[offset:]
	}

	return os[offset : offset+limit]
}

func hideFields(o *Offer) {
	o.CardID = ""
}

func hideFieldsMultiple(os []Offer) {
	for i := range os {
		os[i].CardID = ""
	}
}
