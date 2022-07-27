package authorizer

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jinzhu/gorm"
	router "github.com/mitchelljfs/lambdarouter"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
)

// Authorizer is the struct that checker methods are built upon, they get access to the db through it.
type Authorizer struct {
	db *gorm.DB
}

// New is called in handler that you wish to use Authorizers in. It defines each authorizer and gives them access to the db.
func New(db *gorm.DB) *Authorizer {
	return &Authorizer{db: db}
}

// Administrator is used to verify a user is in the Administrator group.
func (a *Authorizer) Administrator(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroups], grpAdministrator)
}

// Developer is used to verify a user is in the Developer group.
func (a *Authorizer) Developer(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroups], grpDeveloper)
}

// Authenticator is used to verify a user is in the Authenticator group.
func (a *Authorizer) Authenticator(ctx *router.APIGContext) {
	ctx.Status, ctx.Err = grpauth(ctx.Claims[cogGroups], grpAuthenticator)
}

// NotificationLogPathUID is used to check an existing record found using the path UID.
func (a *Authorizer) NotificationLogPathUID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	nl := &NotificationLog{}
	ctx.Status, ctx.Err = byPathUID(byPathIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   nl,
	})
}

// NotificationLogPathID is used to check an existing record found using the path ID.
func (a *Authorizer) NotificationLogPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	nl := &NotificationLog{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   nl,
	})
}

// NotificationLogPathIDs is used to check all existing record found using the path IDs.
func (a *Authorizer) NotificationLogPathIDs(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	nl := &NotificationLog{}
	ctx.Status, ctx.Err = byMultiplePathIDRecordUIDs(byPathIDsInput{
		db:  a.db,
		ids: strings.Split(ctx.Path[pathIDs], ","),
		uid: ctx.Claims[cogUID].(string),
		e:   nl,
	})
}

// NotificationLogRecord is used to check the UID found in an existing record found using the request body.
func (a *Authorizer) NotificationLogRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	nl := &NotificationLog{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    nl,
	})
}

// SellerProfileBody is used to check the UID found in the request body in the shape of this type.
func (a *Authorizer) SellerProfileBody(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	sp := &SellerProfile{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    sp,
	})
}

// SellerProfileRecord is used to check the UID found in an existing record found using the request body.
func (a *Authorizer) SellerProfileRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	sp := &SellerProfile{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    sp,
	})
}

// SellerProfilePathID is used to check an existing record found using the path ID.
func (a *Authorizer) SellerProfilePathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	sp := &SellerProfile{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   sp,
	})
}

// TransactionLogPathUID is used to check an existing record found using the path UID.
func (a *Authorizer) TransactionLogPathUID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	tl := &TransactionLog{}
	ctx.Status, ctx.Err = byPathUID(byPathIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   tl,
	})
}

// UserRecord is used to check the UID found in an existing record found using the request body.
func (a *Authorizer) UserRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	u := &User{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    u,
	})
}

// UserPathID is used to check an existing record found using the path ID.
func (a *Authorizer) UserPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	u := &User{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   u,
	})
}

// UserSellerBodyIDs is used to check an existing record found using the path ID.
func (a *Authorizer) UserSellerBodyIDs(ctx *router.APIGContext) {
	var (
		u  = &User{}
		sp = &SellerProfile{}

		rb struct {
			BuyerUserID     string `json:"buyer_user_id"`
			SellerProfileID uint   `json:"seller_profile_id"`
		}
	)

	if err := json.Unmarshal(ctx.Body, &rb); err != nil {
		ctx.Status = http.StatusBadRequest
		ctx.Err = err
		return
	}

	ctx.Status, ctx.Err = byPathUID(byPathIDInput{
		db:  a.db,
		id:  rb.BuyerUserID,
		uid: ctx.Claims[cogUID].(string),
		e:   u,
	})

	if ctx.Err != nil {
		ctx.Status, ctx.Err = byPathIDRecordUID(byPathIDInput{
			db:  a.db,
			id:  strconv.FormatUint(uint64(rb.SellerProfileID), 10),
			uid: ctx.Claims[cogUID].(string),
			e:   sp,
		})
	}
}

// UserSettingsBody is used to check the UID found in the request body in the shape of this type.
func (a *Authorizer) UserSettingsBody(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	us := &UserSettings{}
	ctx.Status, ctx.Err = byBodyUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    us,
	})
}

// UserSettingsRecord is used to check the UID found in an existing record found using the request body.
func (a *Authorizer) UserSettingsRecord(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	us := &UserSettings{}
	ctx.Status, ctx.Err = byRecordUID(byBodyInput{
		db:   a.db,
		body: string(ctx.Body),
		uid:  ctx.Claims[cogUID].(string),
		e:    us,
	})
}

// UserSettingsPathID is used to check an existing record found using the path ID.
func (a *Authorizer) UserSettingsPathID(ctx *router.APIGContext) {
	if a.Authenticator(ctx); ctx.Err == nil {
		return
	}
	us := &UserSettings{}
	ctx.Status, ctx.Err = byPathIDRecordUID(byPathIDInput{
		db:  a.db,
		id:  ctx.Path[pathID],
		uid: ctx.Claims[cogUID].(string),
		e:   us,
	})
}

// NOTE: Authorization helpers start.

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

// NotificationLog is redefined here to add a method.
type NotificationLog struct{ schema.NotificationLog }

// TransactionLog is redefined here to add a method.
type TransactionLog struct{ schema.TransactionLog }

// SellerProfile is redefined here to add a method.
type SellerProfile struct{ schema.SellerProfile }

// User is redefined here to add a method.
type User struct{ schema.User }

// UserSettings is redefined here to add a method.
type UserSettings struct{ schema.UserSettings }

func arrincl(arr []string, inc string) bool {
	for _, v := range arr {
		if v == inc {
			return true
		}
	}
	return false
}

type byPathIDInput struct {
	db  *gorm.DB
	id  string
	uid string
	e   entity
}

type byPathIDsInput struct {
	db  *gorm.DB
	ids []string
	uid string
	e   entity
}

type byBodyInput struct {
	db   *gorm.DB
	body string
	uid  string
	e    entity
}

// primarily for PUT requests
func byRecordUID(p byBodyInput) (int, error) {
	if p.body != "" {
		if err := json.Unmarshal([]byte(p.body), p.e); err != nil {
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
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("invalid User ID in JSON body")
}

// used for most requests
func byPathIDRecordUID(p byPathIDInput) (int, error) {
	if p.id != "" {
		if err := p.db.Where("id = ?", p.id).First(p.e).Error; err != nil && err != gorm.ErrRecordNotFound {
			return http.StatusBadRequest, err
		} else if p.e.getUserID() == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// special for get_user_id requests
func byPathUID(p byPathIDInput) (int, error) {
	if p.id != "" {
		if p.id == p.uid {
			return http.StatusOK, nil
		}
		return http.StatusForbidden, errors.New("forbidden")
	}
	return http.StatusBadRequest, errors.New("no id specified")
}

// used for most requests
func byMultiplePathIDRecordUIDs(p byPathIDsInput) (int, error) {
	if p.ids[0] != "" {
		for _, v := range p.ids {
			if err := p.db.Where("id = ?", v).First(p.e).Error; err != nil {
				return http.StatusBadRequest, err
			} else if p.e.getUserID() != p.uid {
				return http.StatusForbidden, errors.New("forbidden")
			}
		}
		return http.StatusOK, nil
	}
	return http.StatusBadRequest, errors.New("no ids specified")
}

func (u *User) getUserID() string             { return u.ID }
func (us *UserSettings) getUserID() string    { return us.UserID }
func (sp *SellerProfile) getUserID() string   { return sp.UserID }
func (nl *NotificationLog) getUserID() string { return nl.UserID }
func (tl *TransactionLog) getUserID() string  { return tl.UserID }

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
