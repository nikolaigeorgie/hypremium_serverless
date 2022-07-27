package authorizer

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jinzhu/gorm"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// Authorizer is the main type exported by this package and holds the db for authorizer checks to use.
type Authorizer struct {
	dbConnect func() *gorm.DB
}

// New is used to initialize a new authorizer struct where the db is store and who's methods make up the checkers.
func New(dbConnect func() *gorm.DB) *Authorizer {
	return &Authorizer{dbConnect: dbConnect}
}

// Administrator verifies a user is a part of the Administrator group.
func (a *Authorizer) Administrator(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroup], grpAdministrator)
}

// Developer verifies a user is a part of the Developer group.
func (a *Authorizer) Developer(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroup], grpDeveloper)
}

// Authenticator verifies a user is a part of the Authenticator group.
func (a *Authorizer) Authenticator(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroup], grpAuthenticator)
}

// Seller verifies a user is a part of the Seller group.
func (a *Authorizer) Seller(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroup], grpSeller)
}

// OfferPathID checks the UID in the existing record found using the path param ID.
func (a *Authorizer) OfferPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Offer{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathInput{
		dbConnect: a.dbConnect,
		id:        ctx.Path[pathID],
		uid:       ctx.Claims[cogUID].(string),
		e:         o,
	})
}

// OfferPathLID checks the UID in the existing record found using the path param LID.
func (a *Authorizer) OfferPathLID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathInput{
		dbConnect: a.dbConnect,
		id:        ctx.Path[pathLID],
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// OfferPathUID checks the UID in the path using the path param UID.
func (a *Authorizer) OfferPathUID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Listing{}
	ctx.Status, ctx.Err = byPathUID(byPathInput{
		dbConnect: a.dbConnect,
		id:        ctx.Path[pathUID],
		uid:       ctx.Claims[cogUID].(string),
		e:         o,
	})
}

// OfferRecord checks the UID in an existing record for the given body.
func (a *Authorizer) OfferRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	o := &Offer{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		dbConnect: a.dbConnect,
		body:      string(ctx.Body),
		uid:       ctx.Claims[cogUID].(string),
		e:         o,
	})
}

// OfferBody checks the UID given in the body of the request.
func (a *Authorizer) OfferBody(ctx *router.APIGContext) {
	o := &Offer{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		dbConnect: a.dbConnect,
		body:      string(ctx.Body),
		uid:       ctx.Claims[cogUID].(string),
		e:         o,
	})
}

// ListingAddress checks the UID in an existing record found using the path param SPID.
func (a *Authorizer) ListingAddress(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}

	bmap := map[string]interface{}{}
	if err := json.Unmarshal(ctx.Body, bmap); err != nil {
		ctx.Err = errors.New("unexpected body; expected seller_profile_id and seller_address_id")
		ctx.Status = http.StatusBadRequest
		return
	}

	l := &Listing{}
	ctx.Status, ctx.Err = bySPIDRecordUID(byPathInput{
		dbConnect: a.dbConnect,
		id:        bmap["seller_profile_id"].(string),
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// ListingBody checks the UID given in the body of the request.
func (a *Authorizer) ListingBody(ctx *router.APIGContext) {
	if a.Seller(ctx); ctx.Err != nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		dbConnect: a.dbConnect,
		body:      string(ctx.Body),
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// ListingPathID checks the UID in the existing record found using the path param ID.
func (a *Authorizer) ListingPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathInput{
		dbConnect: a.dbConnect,
		id:        ctx.Path[pathID],
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// ListingPathIDs does same as above for multiple.
func (a *Authorizer) ListingPathIDs(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = byMultiplePathIDRecordUIDs(byMultiplePathIDsInput{
		dbConnect: a.dbConnect,
		ids:       strings.Split(ctx.Path[pathIDs], "+"),
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// ListingPathSPID checks the UID in an existing record found using the path param SPID.
func (a *Authorizer) ListingPathSPID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = bySPIDRecordUID(byPathInput{
		dbConnect: a.dbConnect,
		id:        ctx.Path[pathID],
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// ListingRecord checks the UID in an existing record for the given body.
func (a *Authorizer) ListingRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		dbConnect: a.dbConnect,
		body:      string(ctx.Body),
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// BodyUID checks the UID in an existing record found using the path param SPID.
func (a *Authorizer) BodyUID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	l := &Listing{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		dbConnect: a.dbConnect,
		body:      string(ctx.Body),
		uid:       ctx.Claims[cogUID].(string),
		e:         l,
	})
}

// NOTE: Begin authorizer helpers.

const (
	grpAdministrator = "Administrator"
	grpDeveloper     = "Developer"
	grpAuthenticator = "Authenticator"
	grpSeller        = "Seller"
	cogUID           = "cognito:username"
	cogGroup         = "cognito:groups"
	pathID           = "id"
	pathIDs          = "ids"
	pathLID          = "lid"
	pathUID          = "uid"
)

type byBodyInput struct {
	dbConnect func() *gorm.DB
	body      string
	uid       string
	e         entity
}

type byMultiplePathIDsInput struct {
	dbConnect func() *gorm.DB
	ids       []string
	uid       string
	e         entity
}

type byPathInput struct {
	dbConnect func() *gorm.DB
	id        string
	uid       string
	e         entity
}

type entity interface {
	getUserID() string
}

// Offer is redefined here to allow the addition of methods.
type Offer struct {
	schema.Offer
}

// Listing is redefined here to allow the addition of methods.
type Listing struct {
	schema.Listing
}

// Authorization helper functions start.
func arrincl(arr []string, inc string) bool {
	for _, v := range arr {
		if v == inc {
			return true
		}
	}
	return false
}

// primarily for POST requests
func byBodyUID(p byBodyInput) (int, error) {
	if p.body != "" {
		if err := json.Unmarshal([]byte(p.body), p.e); err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("invalid User ID in JSON body")
}

// used for most requests
func byMultiplePathIDRecordUIDs(p byMultiplePathIDsInput) (int, error) {
	db := p.dbConnect()
	defer db.Close()
	if p.ids[0] != "" {
		for _, v := range p.ids {
			if err := db.Where("id = ?", v).First(p.e).Error; err != nil {
				return http.StatusBadRequest, err
			} else if p.e.getUserID() != p.uid {
				return http.StatusForbidden, errors.New("forbidden")
			}
		}
		return http.StatusOK, nil
	}
	return http.StatusBadRequest, errors.New("no ids specified")
}

// used for most requests
func byPathIDRecordUID(p byPathInput) (int, error) {
	db := p.dbConnect()
	defer db.Close()
	if p.id != "" {
		if err := db.Where("id = ?", p.id).First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// special for get_seller_profile_id requests
func bySPIDRecordUID(p byPathInput) (int, error) {
	db := p.dbConnect()
	defer db.Close()
	if p.id != "" {
		if err := db.Where("seller_profile_id = ?", p.id).First(p.e).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return http.StatusOK, nil
			}
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// special for get_user_id requests
func byPathUID(p byPathInput) (int, error) {
	if p.id != "" {
		if p.id == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// primarily for PUT requests
func byRecordUID(p byBodyInput) (int, error) {
	db := p.dbConnect()
	defer db.Close()
	if p.body != "" {
		if err := json.Unmarshal([]byte(p.body), p.e); err != nil {
			return http.StatusBadRequest, err
		} else if err := db.First(p.e).Error; err != nil {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("invalid JSON body")
}

func (o Offer) getUserID() string {
	return o.UserID
}

func (l Listing) getUserID() string {
	return l.UserID
}

func grpauth(grpclaim interface{}, grp string) (int, error) {
	if grpclaim == nil {
		return http.StatusForbidden, errors.New("forbidden")
	}

	groups := strings.Split(grpclaim.(string), ",")
	switch grp {
	case grpSeller:
		if arrincl(groups, grpSeller) {
			return http.StatusOK, nil
		}
		fallthrough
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
