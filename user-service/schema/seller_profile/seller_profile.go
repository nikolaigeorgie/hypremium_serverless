package seller_profile

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres" // this blank import is required to use gorm with postgres
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/transaction_log"
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/account"
	"github.com/stripe/stripe-go/balance"
	"github.com/stripe/stripe-go/bankaccount"
	"github.com/stripe/stripe-go/card"
	"github.com/stripe/stripe-go/file"
	"github.com/stripe/stripe-go/payout"
	"github.com/stripe/stripe-go/webhook"
)

// SellerProfile is remade in the entity specific schema in order to add methods
type SellerProfile struct {
	schema.SellerProfile
}

//FilterTerms is a helper struct for sorting and filtering
type FilterTerms struct {
	States       []string
	SortString   string
	Desc         string
	StripeStatus []string
	EmptyStripe  bool
}

//Filter finds all records of this type
func (sp *SellerProfile) Filter(db *gorm.DB, offset uint64, limit uint64, terms FilterTerms) []byte {
	var sps []SellerProfile
	var jsonb []byte

	db = db.Joins("LEFT JOIN users ON seller_profiles.user_id = users.id")
	db = SortAndFilter(db, terms)

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}

	finalResults := paginator.Query(&sps)

	hideFieldsMultiple(sps)

	jsonb, _ = json.Marshal(finalResults)
	return jsonb
}

//GetTransactionList gets a seller's transaction list
func (sp *SellerProfile) GetTransactionList(db *gorm.DB, idString string) ([]byte, error) {
	var (
		err error
		id  uint64
	)
	if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err
	}

	if err = db.First(sp, id).Error; err != nil {
		return nil, err
	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	var params stripe.BalanceTransactionListParams
	txs := make([]stripe.BalanceTransaction, 0)
	params.StripeAccount = &sp.StripeUserID
	params.Filters.AddFilter("limit", "", "3")
	i := balance.List(&params)
	for i.Next() {
		txs = append(txs, *i.BalanceTransaction())
	}

	jsonb, _ := json.Marshal(txs)

	return jsonb, nil
}

// ProcessWebhook receives Stripe events and acts accordingly.
func ProcessWebhook(db *gorm.DB, body []byte, header string) (err error) {
	const eventTypeAccountUpdated = "account.updated"
	var (
		providedIDFront bool
		providedIDBack  bool
		e               stripe.Event
		a               = &stripe.Account{}
		secret          = schema.GetSecret("STRIPE_ACCOUNT_UPDATED_SECRET")
	)
	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")

	if e, err = webhook.ConstructEvent(body, header, secret); err != nil {
		return err
	} else if e.Type != eventTypeAccountUpdated {
		return fmt.Errorf("unsupported event type: %v", e.Type)
	} else if err = json.Unmarshal(e.Data.Raw, a); err != nil {
		return err
	}

	if a.LegalEntity.Verification.Document != nil && a.LegalEntity.Verification.Document.ID != "" {
		providedIDFront = true
	}
	if a.LegalEntity.Verification.DocumentBack != nil && a.LegalEntity.Verification.DocumentBack.ID != "" {
		providedIDBack = true
	}

	err = db.Table("seller_profiles").Where("stripe_user_id = ? ", a.ID).
		Updates(schema.SellerProfile{
			StripeVerificationStatus:  string(a.LegalEntity.Verification.Status),
			StripeVerificationDetails: a.LegalEntity.Verification.Details,
			StripeProvidedLast4SSN:    a.LegalEntity.SSNLast4Provided,
			StripeProvidedFullSSN:     a.LegalEntity.PersonalIDNumberProvided,
			StripeProvidedIDFront:     providedIDFront,
			StripeProvidedIDBack:      providedIDBack,
			StripeProvidedTaxID:       a.LegalEntity.BusinessTaxIDProvided,
			StripeFieldsNeeded:        a.Verification.FieldsNeeded,
			StripeFieldsDueBy:         time.Unix(a.Verification.DueBy, 0),
		}).Error

	return err
}

// ResetAllBalances will reset the balances of all seller profiles who have
// more than 0 transaction logs.
func ResetAllBalances(db *gorm.DB) (err error) {
	uids := []string{}
	spids := []uint{}

	err = db.Table("transaction_logs").Pluck("user_id", &uids).Error
	if err != nil {
		return err
	}

	uids = uniqueStrings(uids)

	err = db.Table("seller_profiles").
		Where("user_id in (?)", uids).
		Pluck("id", &spids).Error
	if err != nil {
		return err
	}

	for _, spid := range spids {
		idstr := strconv.FormatUint(uint64(spid), 10)

		var sp SellerProfile
		if err = sp.ResetBalances(db, idstr); err != nil {
			return err
		}
	}

	return err
}

// ResetBalances will reset the balances of a seller profile based on the
// transaction logs that belong to it. The input db is the gorm DB connection
// to use. The input idstr is the string that represents the seller profile's
// id (uint). The output err returns an error if one occurs.
func (sp *SellerProfile) ResetBalances(db *gorm.DB, idstr string) (err error) {
	var (
		auth   int
		unauth int
		tls    = []schema.TransactionLog{}
	)

	if err = db.Where("id = ?", idstr).First(sp).Error; err != nil {
		return err
	}

	err = db.Where("user_id = ?", sp.UserID).Order("id").Find(&tls).Error
	if err != nil {
		return err
	}

	for _, tl := range tls {
		switch tl.Type {
		case "sale":
			if !tl.Refunded {
				if tl.Authenticated && tl.StripeAvailable {
					auth += tl.Amount
				} else {
					unauth += tl.Amount
				}
			}

		case "payout":
			auth -= tl.Amount

		default:
			return fmt.Errorf(
				"sellerprofile resetbalances: unsupported transaction log type: %v",
				tl.Type,
			)

		}
	}

	sp.AuthenticatedBalance = auth
	sp.UnauthenticatedBalance = unauth
	err = db.Save(sp).Error

	return err
}

// Search returns a list of the matching listings for the provided search query
func (sp *SellerProfile) Search(db *gorm.DB, queryString string, offset uint64, limit uint64, ft FilterTerms) ([]byte, error) {
	var sps []SellerProfile
	var jsonb []byte
	query := fmt.Sprintf("%%(%v)%%", strings.ToLower(queryString))

	//JOIN WITH USER
	db = db.Table("seller_profiles").Joins("LEFT JOIN users ON seller_profiles.user_id = users.id")
	db = db.Where("seller_profiles.id::varchar SIMILAR TO ? OR lower(seller_profiles.legal_name) SIMILAR TO ? OR lower(users.full_name) SIMILAR TO ? OR lower(users.preferred_username) SIMILAR TO ? OR lower(users.email) SIMILAR TO ?", query, query, query, query, query)

	db = SortAndFilter(db, ft)
	db = db.Preload("User")
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&sps)

	hideFieldsMultiple(sps)

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

// SortAndFilter sets the where and order clauses for the Product based on provided sort and filtering parameters
func SortAndFilter(db *gorm.DB, terms FilterTerms) *gorm.DB {
	if len(terms.States) > 0 {
		db = db.Where("seller_profiles.state in (?)", terms.States)
	}

	if len(terms.StripeStatus) > 0 {
		if !terms.EmptyStripe {
			db = db.Where("seller_profiles.stripe_verification_status in (?)", terms.StripeStatus)
		} else {
			db = db.Where("seller_profiles.stripe_user_id = ''")
		}
	}

	switch terms.SortString {
	case "id":
		db = db.Order(fmt.Sprintf("seller_profiles.id %v", terms.Desc))
	case "points":
		db = db.Order(fmt.Sprintf("seller_profiles.points %v", terms.Desc))
	case "email":
		db = db.Order(fmt.Sprintf("users.email %v", terms.Desc))
	case "dob":
		db = db.Order(fmt.Sprintf("users.dob %v", terms.Desc))
	}

	return db
}

// StripeAddPayoutMethod adds a payout method to a given stripe account
func (sp *SellerProfile) StripeAddPayoutMethod(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err             error
		id              uint64
		externalAccount *stripe.Card

		rb struct {
			ExternalAccountToken string `json:"external_account_token"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err

	} else if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(sp, id).Error; err != nil {
		return nil, err

	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	}

	// stripe says "Card", but really means Card or BankAccount
	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	params := &stripe.CardParams{Account: &sp.StripeUserID, Token: &rb.ExternalAccountToken}
	if externalAccount, err = card.New(params); err != nil {
		return nil, err
	}

	jsonb, err = json.Marshal(externalAccount)

	return jsonb, err
}

// StripePayout creates a stripe payout for the SellerProfile
func (sp *SellerProfile) StripePayout(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error
		id  uint64
		p   *stripe.Payout

		rb struct {
			Amount      int64  `json:"amount"`
			Destination string `json:"destination"`
		}
	)

	if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err
	} else if err = db.First(sp, id).Error; err != nil {
		return nil, err
	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	} else if sp.AuthenticatedBalance < int(rb.Amount) {
		return nil, errors.New("SellerProfile does not have the specified amount avaialable to payout")
	}

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	params := &stripe.PayoutParams{
		Amount:      stripe.Int64(rb.Amount),
		Destination: stripe.String(rb.Destination),
		Currency:    stripe.String("usd"),
	}
	params.SetStripeAccount(sp.StripeUserID)

	if strings.HasPrefix(rb.Destination, "card") {
		var c *stripe.Card
		var canInstant bool
		cp := &stripe.CardParams{
			Account: &sp.StripeUserID,
		}

		if c, err = card.Get(rb.Destination, cp); err != nil {
			return nil, err
		}

		for _, m := range c.AvailablePayoutMethods {
			if m == "instant" {
				canInstant = true
			}
		}

		if canInstant {
			params.Method = stripe.String("instant")
		}
	}

	if p, err = payout.New(params); err != nil {
		return nil, err
	}

	tl := &transaction_log.TransactionLog{
		TransactionLog: schema.TransactionLog{
			Amount:        int(rb.Amount),
			DestinationID: rb.Destination,
			Type:          "payout",
			UserID:        sp.UserID,
		},
	}

	tl.BeforePayoutAuth = sp.AuthenticatedBalance
	sp.AuthenticatedBalance = sp.AuthenticatedBalance - int(rb.Amount)
	tl.AfterPayoutAuth = sp.AuthenticatedBalance

	if err = tl.Create(db); err != nil {
		return nil, err
	} else if err = db.Save(sp).Error; err != nil {
		return nil, err
	}

	jsonb, err = json.Marshal(p)

	return jsonb, err
}

// StripeCustomSetup creates a new stripe connect custom account for a given seller profile
func (sp *SellerProfile) StripeCustomSetup(db *gorm.DB, ip string, idString string, jsonb []byte) ([]byte, error) {
	var (
		err error
		id  uint64
		a   *stripe.Account

		rb struct {
			LegalEntity   stripe.LegalEntityParams   `json:"legal_entity"`
			TOSAcceptance stripe.TOSAcceptanceParams `json:"tos_acceptance"`
		}
	)

	if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err
	} else if err = db.First(sp, id).Error; err != nil {
		return nil, err
	} else if sp.StripeUserID != "" {
		return nil, errors.New("seller profile already has a stripe user id")
	}

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err
	}

	rb.TOSAcceptance.IP = stripe.String(ip)
	rb.TOSAcceptance.Date = stripe.Int64(time.Now().Unix())

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	params := &stripe.AccountParams{
		Country:       stripe.String("US"),
		Type:          stripe.String("custom"),
		LegalEntity:   &rb.LegalEntity,
		TOSAcceptance: &rb.TOSAcceptance,
		PayoutSchedule: &stripe.PayoutScheduleParams{
			Interval: stripe.String("manual"),
		},
	}

	if a, err = account.New(params); err != nil {
		return nil, err
	}

	sp.StripeUserID = a.ID
	sp.StripeVerificationStatus = string(a.LegalEntity.Verification.Status)
	sp.StripeVerificationDetails = a.LegalEntity.Verification.Details
	sp.StripeProvidedLast4SSN = a.LegalEntity.SSNLast4Provided
	sp.StripeProvidedFullSSN = a.LegalEntity.PersonalIDNumberProvided
	sp.StripeProvidedTaxID = a.LegalEntity.BusinessTaxIDProvided
	sp.StripeFieldsNeeded = a.Verification.FieldsNeeded
	sp.StripeFieldsDueBy = time.Unix(a.Verification.DueBy, 0)
	if err = db.Save(sp).Error; err != nil {
		return nil, err
	}

	jsonb, err = json.Marshal(a)

	return jsonb, err
}

// StripeDeletePayoutMethod removes the given payout method from a seller profile
func (sp *SellerProfile) StripeDeletePayoutMethod(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err             error
		id              uint64
		externalAccount *stripe.Card

		rb struct {
			ExternalAccountID string `json:"external_account_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err

	} else if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(sp, id).Error; err != nil {
		return nil, err

	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	}

	// stripe says "Card", but really means Card or BankAccount
	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	externalAccountParams := &stripe.CardParams{Account: &sp.StripeUserID}
	if externalAccount, err = card.Get(rb.ExternalAccountID, externalAccountParams); err != nil {
		return nil, err
	}

	if externalAccount.DefaultForCurrency {
		if _, err = sp.StripeSetDefaultPayoutMethod(db, idString, []byte("{}")); err != nil {
			if err.Error() == "No other external accounts to default to" {
				return nil, errors.New("Cannot delete only external account")
			}
			return nil, err
		}
	}

	if externalAccount, err = card.Del(rb.ExternalAccountID, externalAccountParams); err != nil {
		return nil, err
	}

	jsonb, err = json.Marshal(externalAccount)

	return jsonb, err
}

// StripeListAllPayoutMethods lists all seller bankaccounts and cards in two seperate lists
func (sp *SellerProfile) StripeListAllPayoutMethods(db *gorm.DB, idString string) ([]byte, error) {
	var (
		err error
		id  uint64

		list = payoutMethodList{DebitCards: []debitCardStripped{}, BankAccounts: []bankAccountStripped{}}
	)

	if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err
	} else if err = db.First(sp, id).Error; err != nil {
		return nil, err
	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	bankAccountListParams := &stripe.BankAccountListParams{Account: &sp.StripeUserID}
	bas := bankaccount.List(bankAccountListParams)
	for bas.Next() {
		ba := bas.BankAccount()
		bankAccount := bankAccountStripped{
			ExternalAccountID: ba.ID,
			LastFour:          ba.Last4,
			Brand:             ba.BankName,
			IsDefault:         ba.DefaultForCurrency,
		}
		list.BankAccounts = append(list.BankAccounts, bankAccount)
	}

	// For some reason, stripe lists out all external accounts instead of just cards in the following
	// snippet (only cards have accurate info), so we use a condition to only add cards to the list.
	externalAccountListParams := &stripe.CardListParams{Account: &sp.StripeUserID}
	eas := card.List(externalAccountListParams)
	for eas.Next() {
		ea := eas.Card()
		if strings.Contains(ea.ID, "card_") {
			debitCard := debitCardStripped{
				ExternalAccountID: ea.ID,
				LastFour:          ea.Last4,
				Brand:             ea.Brand,
				IsDefault:         ea.DefaultForCurrency,
			}
			list.DebitCards = append(list.DebitCards, debitCard)
		}
	}

	jsonb, err := json.Marshal(list)

	return jsonb, err
}

// StripePhotoIDUpload provides stripe with photo identification for high volume sellers
func (sp *SellerProfile) StripePhotoIDUpload(db *gorm.DB, idString string, body []byte) error {
	var (
		id        uint64
		frontFile *stripe.File
		backFile  *stripe.File
		err       error

		rb struct {
			Front string `json:"front"`
			Back  string `json:"back"`
		}
	)

	id, err = strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, &rb)
	if err != nil {
		return err
	}

	err = db.First(sp, id).Error
	if err != nil {
		return err
	}

	if sp.StripeUserID == "" {
		return errors.New("SellerProfile not associated with a Stripe Account")
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")

	buffer := bytes.NewBufferString(rb.Front)
	decFront := base64.NewDecoder(base64.StdEncoding, buffer)

	frontFile, err = stripePhotoIDHandler(decFront, fmt.Sprintf("id-%v-front", id))
	if err != nil {
		return err
	}

	buffer.WriteString(rb.Back)
	decBack := base64.NewDecoder(base64.StdEncoding, buffer)

	backFile, err = stripePhotoIDHandler(decBack, fmt.Sprintf("id-%v-front", id))
	if err != nil {
		return err
	}

	params := &stripe.AccountParams{
		LegalEntity: &stripe.LegalEntityParams{
			Verification: &stripe.IdentityVerificationParams{
				Document:     stripe.String(frontFile.ID),
				DocumentBack: stripe.String(backFile.ID),
			},
		},
	}

	_, err = account.Update(sp.StripeUserID, params)

	return err
}

// StripeSetDefaultPayoutMethod sets the given card or bankAccount to be the default payout method, or
// selects the first possible external account to be the new default
func (sp *SellerProfile) StripeSetDefaultPayoutMethod(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var (
		err             error
		id              uint64
		externalAccount *stripe.Card
		pml             payoutMethodList

		rb struct {
			ExternalAccountID string `json:"external_account_id"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err

	} else if id, err = strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.First(sp, id).Error; err != nil {
		return nil, err

	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	}

	if jsonb, err = sp.StripeListAllPayoutMethods(db, idString); err != nil {
		return nil, err
	}

	// stripe says "Card", but really means Card or BankAccount
	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	externalAccountParams := &stripe.CardParams{Account: stripe.String(sp.StripeUserID), DefaultForCurrency: stripe.Bool(true)}
	if strings.Contains(rb.ExternalAccountID, "_") {
		if externalAccount, err = card.Update(rb.ExternalAccountID, externalAccountParams); err != nil {
			return nil, err
		}

		jsonb, err = json.Marshal(externalAccount)
		return jsonb, err
	}

	// If a specific id isn't given, we default to the first debitCard or BankAccount available
	if err = json.Unmarshal(jsonb, &pml); err != nil {
		return nil, err
	}

	for _, debitCard := range pml.DebitCards {
		if !debitCard.IsDefault {
			if externalAccount, err = card.Update(debitCard.ExternalAccountID, externalAccountParams); err != nil {
				return nil, err
			}

			jsonb, err = json.Marshal(externalAccount)
			return jsonb, err
		}
	}

	for _, bankAccount := range pml.BankAccounts {
		if !bankAccount.IsDefault {
			if externalAccount, err = card.Update(bankAccount.ExternalAccountID, externalAccountParams); err != nil {
				return nil, err
			}

			jsonb, err = json.Marshal(externalAccount)
			return jsonb, err
		}
	}

	return nil, errors.New("No other external accounts to default to")
}

// StripeUpdateAccount updates the SellerProfile with the appropriate Stripe info
func (sp *SellerProfile) StripeUpdateAccount(db *gorm.DB, idString string, jsonb []byte) ([]byte, error) {
	var rb struct {
		LegalEntity   *stripe.LegalEntityParams   `json:"legal_entity"`
		TOSAcceptance *stripe.TOSAcceptanceParams `json:"tos_acceptance"`
	}

	if err := json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err

	} else if id, err := strconv.ParseUint(idString, 10, 32); err != nil {
		return nil, err

	} else if err = db.Preload("User").First(sp, id).Error; err != nil {
		return nil, err

	} else if sp.StripeUserID == "" {
		return nil, errors.New("SellerProfile not associated with a Stripe Account")
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	params := &stripe.AccountParams{
		LegalEntity:   rb.LegalEntity,
		TOSAcceptance: rb.TOSAcceptance,
	}
	acct, err := account.Update(sp.StripeUserID, params)

	sp.HideFields()
	if sp.User != nil {
		sp.User.HideFields()
	}
	jsonb, _ = json.Marshal(acct)
	return jsonb, err
}

// StripeUpdateSellerProfiles updates all old seller_profiles who need information added to them.
func StripeUpdateSellerProfiles(db *gorm.DB) (err error) {
	var a *stripe.Account
	sps := []SellerProfile{}

	err = db.Where("stripe_verification_status is null OR stripe_verification_status = ?", "").
		Find(&sps).Error

	if err != nil {
		return err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")

	for _, sp := range sps {
		var providedIDFront bool
		var providedIDBack bool
		if a, err = account.GetByID(sp.StripeUserID, nil); err != nil {
			log.Printf("stripeupdatesellerprofiles error: %v\n", err.Error())
			continue
		}

		if a.LegalEntity.Verification.Document != nil && a.LegalEntity.Verification.Document.ID != "" {
			providedIDFront = true
		}
		if a.LegalEntity.Verification.DocumentBack != nil && a.LegalEntity.Verification.DocumentBack.ID != "" {
			providedIDBack = true
		}

		sp.StripeVerificationStatus = string(a.LegalEntity.Verification.Status)
		sp.StripeVerificationDetails = a.LegalEntity.Verification.Details
		sp.StripeProvidedLast4SSN = a.LegalEntity.SSNLast4Provided
		sp.StripeProvidedFullSSN = a.LegalEntity.PersonalIDNumberProvided
		sp.StripeProvidedIDFront = providedIDFront
		sp.StripeProvidedIDBack = providedIDBack
		sp.StripeProvidedTaxID = a.LegalEntity.BusinessTaxIDProvided
		sp.StripeFieldsNeeded = a.Verification.FieldsNeeded
		sp.StripeFieldsDueBy = time.Unix(a.Verification.DueBy, 0)

		if err = db.Save(&sp).Error; err != nil {
			return err
		}
	}

	return err
}

func hideFields(sp *SellerProfile) {
	sp.StripeUserID = ""
}

func hideFieldsMultiple(sps []SellerProfile) {
	for i := range sps {
		sps[i].StripeUserID = ""
	}
}

func stripePhotoIDHandler(img io.Reader, filename string) (*stripe.File, error) {
	params := &stripe.FileParams{}

	params.FileReader = img
	params.Purpose = stripe.String(string(stripe.FilePurposeIdentityDocument))
	params.Filename = stripe.String(filename)

	return file.New(params)
}

func uniqueStrings(in []string) (out []string) {
	seen := map[string]bool{}

	for _, v := range in {
		if !seen[v] {
			out = append(out, v)
		}
	}

	return out
}

type bankAccountStripped struct {
	ExternalAccountID string `json:"external_account_id"`
	LastFour          string `json:"last_four"`
	Brand             string `json:"brand"`
	IsDefault         bool   `json:"is_default"`
}

type debitCardStripped struct {
	ExternalAccountID string           `json:"external_account_id"`
	LastFour          string           `json:"last_four"`
	Brand             stripe.CardBrand `json:"brand"`
	IsDefault         bool             `json:"is_default"`
}

type payoutMethodList struct {
	DebitCards   []debitCardStripped   `json:"debit_cards"`
	BankAccounts []bankAccountStripped `json:"bank_accounts"`
}
