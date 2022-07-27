package transaction_log

import (
	"encoding/json"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
)

// AuthenticateCharge gets a sellers stripe id to capture a charge placed for their account
func (tl *TransactionLog) AuthenticateCharge(db *gorm.DB, jsonb []byte) error {
	var (
		err error

		rb struct {
			OrderNumber string `json:"order_number"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return err
	} else if err = tl.updateAuthenticated(db, rb.OrderNumber); err != nil {
		return err
	}

	if tl.StripeAvailable {
		var sp schema.SellerProfile
		if err = db.Where("user_id = ?", tl.UserID).First(&sp).Error; err != nil {
			return err
		}

		tl.BeforeAuthAndAvailableAuth = sp.AuthenticatedBalance
		tl.BeforeAuthAndAvailableUnauth = sp.UnauthenticatedBalance
		sp.UnauthenticatedBalance -= tl.Amount
		sp.AuthenticatedBalance += tl.Amount
		tl.AfterAuthAndAvailableAuth = sp.AuthenticatedBalance
		tl.AfterAuthAndAvailableUnauth = sp.UnauthenticatedBalance

		if err = db.Save(&sp).Error; err != nil {
			return err
		}
	}

	err = db.Save(tl).Error

	return err
}

// RefundCharge issues a refund request to Stripe
func (tl *TransactionLog) RefundCharge(db *gorm.DB, jsonb []byte, shouldApplySellerFee bool) ([]byte, error) {
	var (
		err error
		sp  *schema.SellerProfile

		rb struct {
			OrderNumber string `json:"order_number"`
		}
	)

	if err = json.Unmarshal(jsonb, &rb); err != nil {
		return nil, err

	} else if jsonb, sp, err = tl.updateRefunded(db, rb.OrderNumber); err != nil {
		return nil, err
	}

	tl.BeforeRefundedAuth = sp.AuthenticatedBalance
	tl.BeforeRefundedUnauth = sp.UnauthenticatedBalance

	if tl.Authenticated && tl.StripeAvailable {
		sp.AuthenticatedBalance -= tl.Amount
	} else {
		newUnauthBalance := sp.UnauthenticatedBalance - tl.Amount

		if newUnauthBalance < 0 {
			sp.UnauthenticatedBalance = 0
			sp.AuthenticatedBalance += newUnauthBalance
		} else {
			sp.UnauthenticatedBalance = newUnauthBalance
		}
	}

	tl.AfterRefundedAuth = sp.AuthenticatedBalance
	tl.AfterRefundedUnauth = sp.UnauthenticatedBalance
	tl.BeforeFeeAuth = sp.AuthenticatedBalance

	if shouldApplySellerFee {
		if *sp, err = tl.ChargeSellerAFee(*sp); err != nil {
			return nil, err
		}
	} else {
		now := time.Now()
		tl.Cancelled = true
		tl.CancelledAt = &now
	}

	tl.AfterFeeAuth = sp.AuthenticatedBalance

	if err = db.Save(sp).Error; err != nil {
		return nil, err
	}
	err = db.Save(tl).Error

	return jsonb, err
}
