package transaction_log

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/charge"
	"github.com/stripe/stripe-go/refund"
	"github.com/stripe/stripe-go/webhook"
)

// TransactionLog is remade in the entity specific schema in order to add methods
type TransactionLog struct {
	schema.TransactionLog
}

// ByUserID returns all transaction log entries by user id
func (tl *TransactionLog) ByUserID(db *gorm.DB, uid string, offset uint64, limit uint64) ([]byte, error) {
	var tls []TransactionLog
	var jsonb []byte

	db = db.Where("user_id = ?", uid).Order("id desc")

	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&tls)

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

// CreateSale creates a transaction log for a new sale
func (tl *TransactionLog) CreateSale(db *gorm.DB) ([]byte, error) {
	if err := tl.Create(db); err != nil {
		return nil, err

	} else if err = db.Table("seller_profiles").Where("user_id = ?", tl.UserID).
		Update("unauthenticated_balance", gorm.Expr("unauthenticated_balance + ?", tl.Amount)).Error; err != nil {
		return nil, err
	}

	jsonb, err := json.Marshal(tl)
	return jsonb, err
}

// ChargeSellerAFee charges the seller our static fee of 15%
func (tl *TransactionLog) ChargeSellerAFee(sp schema.SellerProfile) (schema.SellerProfile, error) {
	var err error
	now := time.Now()
	tl.Rejected = true
	tl.RejectedAt = &now

	chargeParams := &stripe.ChargeParams{
		Amount:   stripe.Int64(int64(tl.FeeAmount)),
		Currency: stripe.String(string(stripe.CurrencyUSD)),
	}
	chargeParams.SetSource(sp.StripeUserID)

	if _, err = charge.New(chargeParams); err != nil {
		// TODO handle a failed charge to a seller.
		// For now it silently fails, and does not set the feeApplied bool to true,
		// nor does it subtract from their authenticated balance.
		return sp, nil
	}

	tl.FeeApplied = true
	tl.FeeAppliedAt = &now
	sp.AuthenticatedBalance -= int(tl.FeeAmount)
	return sp, err
}

// ProcessAllPendingLogs checks all StripeAvailable == false transaction logs
// against stripe and acts accordingly.
func (tl *TransactionLog) ProcessAllPendingLogs(db *gorm.DB) error {
	var (
		err       error
		tls       = []TransactionLog{}
		toProcess = map[string][]TransactionLog{}
		stripeKey = schema.GetSecret("STRIPE_SECRET_KEY")
	)

	err = db.Where("stripe_available = false AND refunded = false AND type = 'sale'").
		Find(&tls).Error
	if err != nil {
		return err
	}

	for _, tl := range tls {
		toProcess[tl.UserID] = append(toProcess[tl.UserID], tl)
	}

	for uid, tls := range toProcess {
		var sp schema.SellerProfile
		if err = db.Where("user_id = ?", uid).First(sp).Error; err != nil {
			return err
		}

		for _, tl := range tls {
			if sp, err = tl.checkCharge(db, sp, stripeKey); err != nil {
				return err
			}
		}

		if err = db.Save(sp).Error; err != nil {
			return err
		}
	}

	return nil
}

// ProcessWebhook receives Stripe events and acts accordingly
func (tl *TransactionLog) ProcessWebhook(db *gorm.DB, body []byte, header string) error {
	const eventTypeBalanceAvailable = "balance.available"
	var (
		err       error
		e         stripe.Event
		sp        schema.SellerProfile
		tls       = []TransactionLog{}
		secret    = schema.GetSecret("STRIPE_BALANCE_AVAILABLE_SECRET")
		stripeKey = schema.GetSecret("STRIPE_SECRET_KEY")
	)

	if e, err = webhook.ConstructEvent(body, header, secret); err != nil {
		return err
	} else if e.Type != eventTypeBalanceAvailable {
		return fmt.Errorf("unsupported event type: %v", e.Type)
	} else if err = db.Where("stripe_user_id = ?", e.Account).First(&sp).Error; err != nil {
		return err
	}

	err = db.Where("user_id = ? AND stripe_available = false AND refunded = false AND type = 'sale'", sp.UserID).
		Find(&tls).Error
	if err != nil {
		return err
	}

	for _, tl := range tls {
		if sp, err = tl.checkCharge(db, sp, stripeKey); err != nil {
			return err
		}
	}

	err = db.Save(&sp).Error
	return nil
}

func (tl *TransactionLog) checkCharge(db *gorm.DB, sp schema.SellerProfile, key string) (schema.SellerProfile, error) {
	var (
		err    error
		status stripe.BalanceTransactionStatus
		c      *stripe.Charge
		p      = &stripe.ChargeParams{}
	)
	stripe.Key = key
	p.AddExpand("transfer.balance_transaction")

	if c, err = charge.Get(tl.StripeChargeID, p); err != nil {
		p.AddExpand("balance_transaction")
		p.SetStripeAccount(sp.StripeUserID)

		if c, err = charge.Get(tl.StripeChargeID, p); err != nil {
			return sp, err
		}

		status = c.BalanceTransaction.Status
	} else {
		status = c.Transfer.BalanceTransaction.Status
	}

	if status == stripe.BalanceTransactionStatusAvailable {
		tl.StripeAvailable = true
		now := time.Now()
		tl.AvailableAt = &now

		if tl.Authenticated {
			tl.BeforeAuthAndAvailableAuth = sp.AuthenticatedBalance
			tl.BeforeAuthAndAvailableUnauth = sp.UnauthenticatedBalance
			sp.UnauthenticatedBalance -= tl.Amount
			sp.AuthenticatedBalance += tl.Amount
			tl.AfterAuthAndAvailableAuth = sp.AuthenticatedBalance
			tl.AfterAuthAndAvailableUnauth = sp.UnauthenticatedBalance
		}

		if err = db.Save(tl).Error; err != nil {
			return sp, err
		}
	}

	return sp, nil
}

// UpdateAuthenticatedAt updates a transaction with the time it was authenticated
func (tl *TransactionLog) updateAuthenticated(db *gorm.DB, orderNumber string) error {
	if err := db.Where("order_number = ?", orderNumber).First(tl).Error; err != nil {
		return err
	}

	tl.Authenticated = true
	tl.AuthenticatedAt = new(time.Time)
	*tl.AuthenticatedAt = time.Now()

	return nil
}

// UpdateRefunded updates a transaction with the time it was refunded
func (tl *TransactionLog) updateRefunded(db *gorm.DB, orderNumber string) ([]byte, *schema.SellerProfile, error) {
	var (
		err error

		sp = &schema.SellerProfile{}
	)

	if err = db.Where("order_number = ?", orderNumber).First(tl).Error; err != nil {
		return nil, nil, err

	} else if err = db.Table("seller_profiles").Where("user_id = ?", tl.UserID).First(sp).Error; err != nil {
		return nil, nil, err
	}

	stripe.Key = schema.GetSecret("STRIPE_SECRET_KEY")
	refundParams := &stripe.RefundParams{
		Charge:          stripe.String(tl.StripeChargeID),
		ReverseTransfer: stripe.Bool(true),
	}

	if _, err = refund.New(refundParams); err != nil {
		refundParams.ReverseTransfer = stripe.Bool(false)
		refundParams.RefundApplicationFee = stripe.Bool(true)
		refundParams.SetStripeAccount(sp.StripeUserID)

		if _, err = refund.New(refundParams); err != nil {
			return nil, nil, err
		}
	}

	tl.Refunded = true
	tl.RefundedAt = new(time.Time)
	*tl.RefundedAt = time.Now()

	jsonb, _ := json.Marshal(tl)
	return jsonb, sp, err
}
