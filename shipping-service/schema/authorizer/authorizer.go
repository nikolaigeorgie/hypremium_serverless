package authorizer

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/jinzhu/gorm"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/shipping-service/schema"
)

// Authorizer is the struct that holds the db for the checker methods referred to in handlers.
type Authorizer struct {
	db *gorm.DB
}

// SellerID is a struct for the seller's user ID
type SellerID struct {
	UserID string `json:"user_id"`
}

// New is called in handler that you wish to use Authorizers in. It defines each authorizer and gives them access to the db.
func New(db *gorm.DB) *Authorizer {
	return &Authorizer{db: db}
}

// Administrator verifies the user is in the Administrator group.
func (a *Authorizer) Administrator(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroups], grpAdministrator)
}

// Developer verifies the user is in the Developer group.
func (a *Authorizer) Developer(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroups], grpDeveloper)
}

// Authenticator verifies the user is in the Authenticator group.
func (a *Authorizer) Authenticator(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroups], grpAuthenticator)
}

// AddressBody checks the UID found in the request body.
func (a *Authorizer) AddressBody(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	ad := &Address{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    ad,
	})
}

// AddressRecord checks the UID found in an existing record of this type.
func (a *Authorizer) AddressRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	ad := &Address{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    ad,
	})
}

// AddressPathID checks the UID found in an existing record found using the path ID.
func (a *Authorizer) AddressPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	ad := &Address{}
	ctx.Status, ctx.Err = byIDRecordUID(byIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   ad,
	})
}

// AddressPathUID checks the UID found in an existing record found using the path UID.
func (a *Authorizer) AddressPathUID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	ad := &Address{}
	ctx.Status, ctx.Err = byPathUID(byIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   ad,
	})
}

// InboundShipmentBody checks the UID found in the request body.
func (a *Authorizer) InboundShipmentBody(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	is := &InboundShipment{}
	o := &Order{}

	if err := json.Unmarshal([]byte(ctx.Body), is); err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderUID(byIDInput{
		db:  a.db,
		id:  is.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// InboundShipmentRecord checks the UID found in an existing record of this type.
func (a *Authorizer) InboundShipmentRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	is := &InboundShipment{}
	o := &Order{}

	if err := json.Unmarshal([]byte(ctx.Body), is); err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderUID(byIDInput{
		db:  a.db,
		id:  is.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// InboundShipmentPathID checks the UID found in an existing record found using the path ID.
func (a *Authorizer) InboundShipmentPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	is := &InboundShipment{}
	o := &Order{}

	if err := a.db.Where("id = ?", ctx.Path["id"]).First(is).Error; err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderUID(byIDInput{
		db:  a.db,
		id:  is.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// InboundShipmentSellerPathID checks the UID found in an existing record found using the path ID.
func (a *Authorizer) InboundShipmentSellerPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	is := &InboundShipment{}
	o := &Order{}

	if err := a.db.Where("order_number = ?", ctx.Path["number"]).First(is).Error; err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderSellerUID(bySellerIDInput{
		db:  a.db,
		id:  is.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// OrderBody checks the UID found in the request body.
func (a *Authorizer) OrderBody(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Order{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    o,
	})
}

// OrderRecord checks the UID found in an existing record of this type.
func (a *Authorizer) OrderRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Order{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    o,
	})
}

// OrderPathID checks the UID found in an existing record found using the path ID.
func (a *Authorizer) OrderPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Order{}
	ctx.Status, ctx.Err = byIDRecordUID(byIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})

	if ctx.Err.Error() != "forbidden" && ctx.Err != nil {
		ctx.Status, ctx.Err = byOrderUID(byIDInput{
			db:  a.db,
			id:  ctx.Path[pathID],
			uid: ctx.Claims[cogUID].(string),
			e:   o,
		})
	}
}

// OrderPathLID checks the UID found in an existing record found using the path LID.
func (a *Authorizer) OrderPathLID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Order{}
	ctx.Status, ctx.Err = byPathLID(byIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// UserPathID checks the UID found in an existing record found using the path ID.
func (a *Authorizer) UserPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Order{}
	ctx.Status, ctx.Err = byPathUID(byIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// OutboundShipmentBody checks the UID found in the request body.
func (a *Authorizer) OutboundShipmentBody(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	os := &OutboundShipment{}
	o := &Order{}

	if err := json.Unmarshal([]byte(ctx.Body), os); err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderUID(byIDInput{
		db:  a.db,
		id:  os.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// OutboundShipmentRecord checks the UID found in an existing record of this type.
func (a *Authorizer) OutboundShipmentRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	os := &OutboundShipment{}
	o := &Order{}

	if err := json.Unmarshal([]byte(ctx.Body), os); err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderUID(byIDInput{
		db:  a.db,
		id:  os.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// OutboundShipmentPathID checks the UID found in an existing record found using the path ID.
func (a *Authorizer) OutboundShipmentPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	os := &OutboundShipment{}
	o := &Order{}

	if err := a.db.Where("id = ?", ctx.Path["id"]).First(os).Error; err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byOrderUID(byIDInput{
		db:  a.db,
		id:  os.OrderNumber,
		uid: ctx.Claims[cogUID].(string),
		e:   o,
	})
}

// NOTE: Authorizer helpers start.

const (
	grpAdministrator = "Administrator"
	grpDeveloper     = "Developer"
	grpAuthenticator = "Authenticator"
	cogGroups        = "cognito:groups"
	cogUID           = "cognito:username"
	pathID           = "id"
	pathIDs          = "ids"
)

type entity interface{ getUserID() string }

// Address is redefined here to add a method.
type Address struct{ schema.Address }

// Order is redefined here to add a method.
type Order struct{ schema.Order }

// InboundShipment is redefined here to add a method.
type InboundShipment struct{ schema.InboundShipment }

// OutboundShipment is redefined here to add a method.
type OutboundShipment struct{ schema.OutboundShipment }

func arrincl(arr []string, inc string) bool {
	for _, v := range arr {
		if v == inc {
			return true
		}
	}
	return false
}

type byBodyInput struct {
	db   *gorm.DB
	body string
	uid  string
	e    entity
}

type byIDInput struct {
	db  *gorm.DB
	id  string
	uid string
	e   entity
}

type bySellerIDInput struct {
	db  *gorm.DB
	id  string
	uid string
	e   *Order
}

// primarily for PUT requests
func byRecordUID(p byBodyInput) (int, error) {
	if p.body != "" {
		if err := json.Unmarshal([]byte(p.body), p.e); err != nil {
			if err.Error() == "json: cannot unmarshal number into Go struct field Address.zip of type string" {
				return http.StatusBadRequest, errors.New(`{"message":"There is a problem adding or updating your address, please upgrade to the latest version of Hypremium to resolve this."}`)
			}
			return http.StatusBadRequest, err
		} else if err := p.db.First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("invalid JSON body")
}

// primarily for POST requests
func byBodyUID(p byBodyInput) (int, error) {
	if p.body != "" {
		if err := json.Unmarshal([]byte(p.body), p.e); err != nil {
			if err.Error() == "json: cannot unmarshal number into Go struct field Address.zip of type string" {
				return http.StatusBadRequest, errors.New(`{"message":"There is a problem adding or updating your address, please upgrade to the latest version of Hypremium to resolve this."}`)
			}
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("invalid User ID in JSON body")
}

// used for most requests
func byIDRecordUID(p byIDInput) (int, error) {
	if p.id != "" {
		if err := p.db.Where("id = ?", p.id).First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// used for most requests
func byIDOrderUID(p byIDInput) (int, error) {
	if p.id != "" {
		if err := p.db.Where("id = ?", p.id).First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// used for most requests
func byOrderUID(p byIDInput) (int, error) {
	if p.id != "" {
		if err := p.db.Where("order_number = ?", p.id).First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

func byOrderSellerUID(p bySellerIDInput) (int, error) {
	if p.id != "" {
		if err := p.db.Where("order_number = ?", p.id).First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getSellerID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// special for get_listing_id requests
func byPathLID(p byIDInput) (int, error) {
	if p.id != "" {
		if err := p.db.Where("listing_id = ?", p.id).First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// special for get_user_id requests
func byPathUID(p byIDInput) (int, error) {
	if p.id != "" {
		if p.id == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

func (a *Address) getUserID() string { return a.UserID }

func (o *Order) getUserID() string { return o.UserID }

func (o *Order) getSellerID() string {
	var (
		results string
		err     error
		listing driver.Value
		seller  = &SellerID{}
	)

	if listing, err = o.Listing.Value(); err != nil {
		log.Printf("authorizer.go Order.getSellerID:1 error: %v \n", err)
		return results
	} else if err = json.Unmarshal(listing.([]byte), seller); err != nil {
		log.Printf("authorizer.go Order.getSellerID:2 error: %v \n", err)
		return results
	}

	results = seller.UserID
	return results
}

func grpauth(grpclaim interface{}, grp string) (int, error) {
	if grpclaim == nil {
		return http.StatusForbidden, errors.New("forbidden")
	}

	groups := strings.Split(grpclaim.(string), ",")
	switch grp {
	case grpAuthenticator:
		if arrincl(groups, grpAuthenticator) {
			return http.StatusOK, nil
		}
		fallthrough
	case grpDeveloper:
		if arrincl(groups, grpDeveloper) {
			return http.StatusOK, nil
		}
		fallthrough
	case grpAdministrator:
		if arrincl(groups, grpAdministrator) {
			return http.StatusOK, nil
		}
	}
	return http.StatusForbidden, errors.New("forbidden")
}
