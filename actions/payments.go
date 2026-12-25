package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/qris"
	"app/support/token"
)

const (
	// posIntentTTL is how long a QRIS charge at the counter stays payable
	// before the auto-expiry sweep retires it.
	posIntentTTL = 15 * time.Minute

	// subscriptionIntentTTL keeps a monthly invoice payable for a day so the
	// owner can pay from home after closing the shop.
	subscriptionIntentTTL = 24 * time.Hour

	// notificationMatchWindow bounds how long after a charge a notification may
	// arrive and still settle it, absorbing phone clock skew and clearing time.
	notificationMatchWindow = posIntentTTL + 10*time.Minute

	// larisaListenerApp is the source app a notification carries when the owner
	// pays Larisa itself rather than their own shop, so one listener phone can
	// report both.
	larisaListenerApp = "LARISA"

	// uniqueCodeMax is the largest marker a charge may carry: three digits, so
	// the amount still looks like a price. uniqueCodePreferredMax is where the
	// cheap band ends; a busy hour overflows above it.
	uniqueCodeMax          = 999
	uniqueCodePreferredMax = 100

	// uniqueCodeGrace keeps a retired charge's amount blocked a little longer, so
	// a buyer mid-transfer on the old QR is not charged a twin amount.
	uniqueCodeGrace = 5 * time.Minute

	// uniqueCodeAttempts bounds how often a colliding insert is retried before
	// the cashier is asked to try again.
	uniqueCodeAttempts = 5
)

// ErrPlanNotBillable reports a subscribe to the FREE tier, which costs nothing.
var ErrPlanNotBillable = errors.New("Paket Gratis tidak perlu tagihan.")

// ErrBillingQRISMissing reports the platform's own QRIS sticker was never saved,
// so the owner has no admin QR to pay the subscription invoice with.
var ErrBillingQRISMissing = errors.New("QRIS admin Larisa belum dikonfigurasi. Hubungi admin platform.")

var (
	ErrPaymentConfigMissing = errors.New("Toko belum mengonfigurasi QRIS statis.")
	// ErrQRISNotConfigured refuses a listener-token rotation or a toggle on a
	// shop that never saved a sticker, instead of succeeding on zero rows.
	ErrQRISNotConfigured   = errors.New("QRIS toko belum dikonfigurasi.")
	ErrNoActiveIntent      = errors.New("Tidak ada tagihan QRIS yang menunggu pembayaran.")
	ErrIntentNotPending    = errors.New("Tagihan ini sudah dibayar atau kedaluwarsa.")
	ErrListenerRejected    = errors.New("Token listener tidak dikenali.")
	ErrUniqueCodeExhausted = errors.New("Terlalu banyak tagihan QRIS terbuka. Tunggu sebentar lalu coba lagi.")
)

// exhaustedCodeError answers 409 so the counter knows to retry shortly rather
// than reading the message as a server fault.
type exhaustedCodeError struct{}

func (exhaustedCodeError) Error() string { return ErrUniqueCodeExhausted.Error() }

func (exhaustedCodeError) Unwrap() error { return ErrUniqueCodeExhausted }

func (exhaustedCodeError) StatusCode() int { return http.StatusConflict }

// notConfiguredError reports a rotation or toggle on a shop with no sticker. It
// wraps ErrQRISNotConfigured and answers 422, so a caller can tell the owner what
// to do instead of reading it as a server fault or as a missing page.
type notConfiguredError struct{}

func (notConfiguredError) Error() string { return ErrQRISNotConfigured.Error() }

func (notConfiguredError) Unwrap() error { return ErrQRISNotConfigured }

func (notConfiguredError) StatusCode() int { return http.StatusUnprocessableEntity }

// paymentConfigError turns a QRIS validation failure into a message the owner
// can act on at the settings page.
type paymentConfigError struct{ reason string }

func (e paymentConfigError) Error() string { return "Gambar QRIS tidak valid: " + e.reason + "." }

func (paymentConfigError) StatusCode() int { return http.StatusUnprocessableEntity }

// PaymentConfigInput is the validated QRIS payload decoded from the owner's
// static sticker.
type PaymentConfigInput struct {
	QRISRawString       string
	IsAutoVerifyEnabled bool
}

// PaymentConfigResult returns the saved config and, only when one was minted,
// the raw listener token the owner copies once.
type PaymentConfigResult struct {
	Config        models.TenantPaymentConfig
	ListenerToken string
}

// SavePaymentConfig validates the QRIS payload's CRC16 checksum and stores it as
// the shop's static sticker, issuing a listener token whose hash alone is kept.
// The token is minted once per shop; saving again without asking for a new one
// leaves the existing listener working.
func SavePaymentConfig(ctx context.Context, tenantID uuid.UUID, input PaymentConfigInput, rotate bool) (PaymentConfigResult, error) {
	payload := strings.TrimSpace(input.QRISRawString)

	merchant, err := qris.Validate(payload)
	if err != nil {
		return PaymentConfigResult{}, paymentConfigError{reason: qrisReason(err)}
	}

	var result PaymentConfigResult

	err = db.Transaction(ctx, func(ctx context.Context) error {
		config, found, err := loadPaymentConfig(ctx, tenantID)
		if err != nil {
			return err
		}
		if !found {
			config = models.TenantPaymentConfig{TenantID: &tenantID}
		}

		config.QRISRawString = payload
		config.MerchantName = optionalString(merchant)
		config.IsAutoVerifyEnabled = input.IsAutoVerifyEnabled

		// minted says a token was issued by this save, so only then is the hash
		// column written over the one already in the row.
		minted := false
		if !config.HasListener() || rotate {
			raw, hash, err := mintListenerToken()
			if err != nil {
				return err
			}

			config.ListenerTokenHash = &hash
			result.ListenerToken = raw
			minted = true
		}

		config.UpdatedAt = date.Now(ctx)
		if found {
			err = savePaymentConfigUpdate(ctx, config, minted)
		} else {
			config.CreatedAt = config.UpdatedAt
			err = model.Create(ctx, &config)
		}
		if err != nil {
			return fmt.Errorf("payment config: save: %w", err)
		}

		result.Config = config

		return nil
	})
	if err != nil {
		return PaymentConfigResult{}, err
	}

	return result, nil
}

// RotateListenerToken mints a fresh listener token and stores only its hash.
// The update touches the hash and updated_at alone, so the saved sticker and the
// auto-verify toggle survive a rotation. The raw token is returned to the caller
// and never written to a log.
func RotateListenerToken(ctx context.Context, tenantID uuid.UUID) (string, error) {
	raw, hash, err := mintListenerToken()
	if err != nil {
		return "", err
	}

	result, err := db.Exec(ctx,
		"update tenant_payment_configs set listener_token_hash = ?, updated_at = ? where tenant_id = ?",
		hash, date.Now(ctx), tenantID,
	)
	if err != nil {
		return "", fmt.Errorf("payment config: rotate listener token: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("payment config: rotate rows: %w", err)
	}
	if affected == 0 {
		return "", notConfiguredError{}
	}

	return raw, nil
}

// UpdateAutoVerify flips the shop's listener matching without touching the
// sticker or the stored token hash. A shop with no config is refused rather than
// silently succeeding on zero rows.
func UpdateAutoVerify(ctx context.Context, tenantID uuid.UUID, enabled bool) error {
	result, err := db.Exec(ctx,
		"update tenant_payment_configs set is_auto_verify_enabled = ?, updated_at = ? where tenant_id = ?",
		enabled, date.Now(ctx), tenantID,
	)
	if err != nil {
		return fmt.Errorf("payment config: update auto-verify: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("payment config: update auto-verify rows: %w", err)
	}
	if affected == 0 {
		return notConfiguredError{}
	}

	return nil
}

// mintListenerToken returns a fresh raw listener token alongside the hash that
// is stored for it, so both paths issue tokens the same way.
func mintListenerToken() (string, string, error) {
	raw, err := token.Random(32)
	if err != nil {
		return "", "", fmt.Errorf("payment config: listener token: %w", err)
	}

	hash := token.Hash(raw)

	return raw, hash, nil
}

// SetAutoVerify flips the shop's listener matching on or off without touching
// the stored QRIS string or token.
func SetAutoVerify(ctx context.Context, tenantID uuid.UUID, enabled bool) (models.TenantPaymentConfig, error) {
	config, found, err := loadPaymentConfig(ctx, tenantID)
	if err != nil {
		return models.TenantPaymentConfig{}, err
	}
	if !found {
		return models.TenantPaymentConfig{}, ErrPaymentConfigMissing
	}

	// The dirty-diff in model.Update skips a column whose value already matches
	// the struct, so the row is loaded as-is and only the changed column is
	// written. Mutating the struct first would drop the update entirely.
	if err := model.Update(ctx, &config, db.Values{
		"is_auto_verify_enabled": enabled,
		"updated_at":             date.Now(ctx),
	}); err != nil {
		return models.TenantPaymentConfig{}, fmt.Errorf("payment config: toggle auto-verify: %w", err)
	}

	config.IsAutoVerifyEnabled = enabled
	config.UpdatedAt = date.Now(ctx)

	return config, nil
}

// QRISConfig reads the tenant's stored sticker, or a not-found error so the
// settings page and the POS can tell an unconfigured shop from one ready to pay.
func QRISConfig(ctx context.Context, tenantID uuid.UUID) (models.TenantPaymentConfig, error) {
	config, found, err := loadPaymentConfig(ctx, tenantID)
	if err != nil {
		return models.TenantPaymentConfig{}, err
	}
	if !found {
		return models.TenantPaymentConfig{}, ErrPaymentConfigMissing
	}

	return config, nil
}

// QRISConfigured reports whether the shop holds a usable sticker: the row
// exists and its payload is not blank after trimming. A shop with no row is
// simply unconfigured, never an error, so the POS can shut its QRIS button.
func QRISConfigured(ctx context.Context, tenantID uuid.UUID) (bool, error) {
	config, err := QRISConfig(ctx, tenantID)
	if errors.Is(err, ErrPaymentConfigMissing) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(config.QRISRawString) != "", nil
}

func loadPaymentConfig(ctx context.Context, tenantID uuid.UUID) (models.TenantPaymentConfig, bool, error) {
	config, err := db.SelectOne[models.TenantPaymentConfig](ctx,
		"select * from tenant_payment_configs where tenant_id = ?", tenantID,
	)
	if db.IsNotFound(err) {
		return models.TenantPaymentConfig{}, false, nil
	}
	if err != nil {
		return models.TenantPaymentConfig{}, false, fmt.Errorf("payment config: load: %w", err)
	}

	return config, true, nil
}

// savePaymentConfigUpdate writes the sticker, its merchant name, and the toggle.
// A freshly minted token hash is written alongside, but only then, so re-saving a
// sticker never resets a listener that is already paired.
//
// The hash needs its own statement: the field is json:"-", which keeps it out of
// the page props, so model.Update's column map has no such column and silently
// drops it.
func savePaymentConfigUpdate(ctx context.Context, config models.TenantPaymentConfig, minted bool) error {
	if err := model.Update(ctx, &config, db.Values{
		"qris_raw_string":        config.QRISRawString,
		"merchant_name":          config.MerchantName,
		"is_auto_verify_enabled": config.IsAutoVerifyEnabled,
		"updated_at":             config.UpdatedAt,
	}); err != nil {
		return err
	}

	if !minted || config.ListenerTokenHash == nil {
		return nil
	}

	if _, err := db.Exec(ctx,
		"update tenant_payment_configs set listener_token_hash = ? where id = ?",
		*config.ListenerTokenHash, config.ID,
	); err != nil {
		return fmt.Errorf("payment config: write listener token hash: %w", err)
	}

	return nil
}

// qrisReason shortens a QRIS library error into the part the owner can fix.
func qrisReason(err error) string {
	switch {
	case errors.Is(err, qris.ErrBadChecksum):
		return "checksum CRC16 tidak cocok, kemungkinan gambar terpotong"
	case errors.Is(err, qris.ErrNotQRIS), errors.Is(err, qris.ErrMissingTag):
		return "string bukan QRIS EMVCo yang sah"
	case errors.Is(err, qris.ErrMalformedTLV):
		return "struktur tag-length-value rusak"
	default:
		return "string QRIS tidak dapat dibaca"
	}
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}

// OpenIntent charges the counter a QRIS amount with a dynamic payload the
// buyer's wallet fills in. It retires whatever counter charge was still waiting
// so one QR at a time can be paid, then adds a unique code the notification
// listener can match. The caller states the amount, so it owns the sale.
//
// A shop client raising a charge goes through OpenIntentForOrder instead, which
// prices the cart from the database and links the draft order.
func OpenIntent(ctx context.Context, tenantID uuid.UUID, base numeric.Decimal) (models.PaymentIntent, error) {
	return openIntent(ctx, tenantID, nil, base)
}

// OpenIntentForOrder raises the counter charge for a draft order: the amount is
// the order's server-computed total, and the intent carries the order id so a
// settlement can complete it and cut its stock.
func OpenIntentForOrder(ctx context.Context, tenantID, orderID uuid.UUID, base numeric.Decimal) (models.PaymentIntent, error) {
	return openIntent(ctx, tenantID, &orderID, base)
}

func openIntent(ctx context.Context, tenantID uuid.UUID, orderID *uuid.UUID, base numeric.Decimal) (models.PaymentIntent, error) {
	config, found, err := loadPaymentConfig(ctx, tenantID)
	if err != nil {
		return models.PaymentIntent{}, err
	}

	sticker := ""
	if found {
		sticker = strings.TrimSpace(config.QRISRawString)
	}

	// A charge with no draft order is a QRIS charge, so it needs the shop's
	// sticker. A counter sale keeps its draft and settles by the method the
	// cashier picked, so it still opens when nothing is configured: the intent
	// then carries no QRIS payload and is confirmed by hand for the receipt.
	if sticker == "" && orderID == nil {
		return models.PaymentIntent{}, ErrPaymentConfigMissing
	}

	now := date.Now(ctx)

	// The counter's previous charge is retired so one QR at a time can be paid.
	// Each charge keeps its own order; only the charge that settles completes its
	// order and cuts stock, because the row-level PENDING guard lets a single
	// settlement through.
	//
	// Concurrency: the retire and the insert share one transaction, and the
	// tenant row is locked first. Two cashiers charging at once therefore
	// serialise here, so the second never retires a charge the first is still
	// showing and both amounts stay distinct.
	var intent models.PaymentIntent

	// A colliding insert (the partial unique index rejecting a twin active
	// amount) is retried a bounded number of times; every other failure surfaces
	// at once.
	var lastErr error
	for range uniqueCodeAttempts {
		intent = models.PaymentIntent{}
		lastErr = db.Transaction(ctx, func(ctx context.Context) error {
			if _, err := db.Exec(ctx,
				"select id from tenants where id = ? for update", tenantID,
			); err != nil {
				return fmt.Errorf("payment intent: lock tenant: %w", err)
			}

			// Allocation runs before the retire so a still-pending charge keeps
			// its amount blocked for this charge; the retired row then leaves
			// its slot free for the next one.
			code, amount, err := uniqueFinalAmountFor(ctx, tenantID, models.IntentPOS, base)
			if err != nil {
				return err
			}

			if _, err := db.Exec(ctx,
				"update payment_intents set status = ? where tenant_id = ? and type = ? and status = ?",
				models.IntentExpired, tenantID, models.IntentPOS, models.IntentPending,
			); err != nil {
				return fmt.Errorf("payment intent: retire pending: %w", err)
			}

			var dynamic *string
			if sticker != "" {
				payload, err := qris.Dynamic(sticker, amount)
				if err != nil {
					return paymentConfigError{reason: qrisReason(err)}
				}
				dynamic = &payload
			}

			intent = models.PaymentIntent{
				TenantID:          &tenantID,
				OrderID:           orderID,
				Type:              models.IntentPOS,
				BaseAmount:        base,
				UniqueCode:        code,
				FinalAmount:       amount,
				DynamicQRISString: dynamic,
				Status:            models.IntentPending,
				ExpiresAt:         now.Add(posIntentTTL),
				CreatedAt:         now,
			}

			return model.Create(ctx, &intent)
		})
		if lastErr == nil {
			return intent, nil
		}
		if !db.IsUniqueViolation(lastErr) {
			break
		}
	}
	if lastErr != nil {
		return models.PaymentIntent{}, fmt.Errorf("payment intent: create POS: %w", lastErr)
	}

	return intent, nil
}

// uniqueFinalAmountFor picks the smallest free marker for any charge kind. A
// subscription invoice has no shop listener of its own, so it always carries a
// marker; a POS charge follows the shop's auto-verify setting.
func uniqueFinalAmountFor(ctx context.Context, tenantID uuid.UUID, kind models.PaymentIntentType, base numeric.Decimal) (int, numeric.Decimal, error) {
	if kind == models.IntentPOS && !autoVerifyEnabled(ctx, tenantID) {
		return 0, base, nil
	}

	taken, err := usedFinalAmounts(ctx, tenantID, kind, base)
	if err != nil {
		return 0, numeric.FromInt(0), err
	}

	code, ok := smallestFreeCode(taken)
	if !ok {
		return 0, numeric.FromInt(0), exhaustedCodeError{}
	}

	return code, base.Add(numeric.FromInt(int64(code))), nil
}

// autoVerifyEnabled reports whether the shop's listener settles charges on its
// own. Without it the buyer must pay the exact total, so no unique code is
// added.
func autoVerifyEnabled(ctx context.Context, tenantID uuid.UUID) bool {
	config, found, err := loadPaymentConfig(ctx, tenantID)
	if err != nil || !found {
		return false
	}

	return config.IsAutoVerifyEnabled
}

// usedFinalAmounts reads the final amounts still spoken for in the band the
// charge may pick from: the base amount up to base+999. It matches on
// final_amount, not base_amount, so a charge of 24950+50 blocks 25000+0.
//
// Only a live pending charge blocks its amount: PAID, cancelled, and expired
// charges release their slot so the next charge loops back to the lowest code.
//
// The tenant scope lives here alone, so v1.2 can swap it for a payment-config
// scope without touching the allocator.
func usedFinalAmounts(ctx context.Context, tenantID uuid.UUID, kind models.PaymentIntentType, base numeric.Decimal) (map[int]struct{}, error) {
	now := date.Now(ctx)

	rows, err := db.Select[float64](ctx, `select final_amount::float8 from payment_intents
where tenant_id = ?
  and type = ?
  and status = ?
  and expires_at > ?
  and final_amount between ? and ?`,
		tenantID, kind,
		models.IntentPending, now,
		base, base.Add(numeric.FromInt(uniqueCodeMax)),
	)
	if err != nil {
		return nil, fmt.Errorf("payment intent: read used amounts: %w", err)
	}

	return takenCodes(rows, base), nil
}

// takenCodes turns the spoken-for final amounts into the codes they occupy
// relative to this base. The subtraction is done on whole rupiah so a cent of
// float noise can never shift an amount into its neighbour's slot.
func takenCodes(amounts []float64, base numeric.Decimal) map[int]struct{} {
	baseAmount := base.Float64()

	taken := make(map[int]struct{}, len(amounts))
	for _, amount := range amounts {
		code := int(math.Round(amount)) - int(math.Round(baseAmount))
		if code < 0 || code > uniqueCodeMax {
			continue
		}
		taken[code] = struct{}{}
	}

	return taken
}

// smallestFreeCode picks the lowest code the charge may carry: 0 through 100
// first, so the first order of the day pays the plain price, and only then the
// overflow band 101 through 999. taken is keyed by the code itself, already
// derived from final_amount relative to this base.
func smallestFreeCode(taken map[int]struct{}) (int, bool) {
	for code := 0; code <= uniqueCodeMax; code++ {
		if _, used := taken[code]; used {
			continue
		}

		return code, true
	}

	return 0, false
}

// PendingIntent reads the tenant's open counter charge, if the cashier needs to
// show it again after a page reload.
func PendingIntent(ctx context.Context, tenantID uuid.UUID) (models.PaymentIntent, bool, error) {
	intent, err := db.SelectOne[models.PaymentIntent](ctx,
		"select * from payment_intents where tenant_id = ? and type = ? and status = ? and expires_at > ? order by created_at desc limit 1",
		tenantID, models.IntentPOS, models.IntentPending, date.Now(ctx),
	)
	if db.IsNotFound(err) {
		return models.PaymentIntent{}, false, nil
	}
	if err != nil {
		return models.PaymentIntent{}, false, fmt.Errorf("payment intent: pending: %w", err)
	}

	return intent, true, nil
}

// ConfirmIntent settles a charge the cashier saw paid, whether the owner's
// listener was offline or the auto-match missed. The update only touches a row
// still pending, so a double confirm or an expired charge is refused.
func ConfirmIntent(ctx context.Context, tenantID, intentID uuid.UUID) (models.PaymentIntent, error) {
	var settled models.PaymentIntent

	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)

		intent, err := db.SelectOne[models.PaymentIntent](ctx,
			"select * from payment_intents where id = ? and tenant_id = ? and type = ?",
			intentID, tenantID, models.IntentPOS,
		)
		if err != nil {
			return err
		}
		if !intent.Pending(now) {
			return ErrIntentNotPending
		}

		if err := settle(ctx, &intent, models.VerifiedManual, now); err != nil {
			return err
		}
		if err := expireSiblings(ctx, tenantID, intent.ID); err != nil {
			return err
		}

		settled = intent

		return nil
	})

	return settled, err
}

// CancelIntent closes a charge the buyer walked away from: the pending charge is
// retired and its draft order cancelled, so the counter can start a fresh one.
func CancelIntent(ctx context.Context, tenantID, intentID uuid.UUID) (models.PaymentIntent, error) {
	var cancelled models.PaymentIntent

	err := db.Transaction(ctx, func(ctx context.Context) error {
		intent, err := db.SelectOne[models.PaymentIntent](ctx,
			"select * from payment_intents where id = ? and tenant_id = ? and type = ?",
			intentID, tenantID, models.IntentPOS,
		)
		if err != nil {
			return err
		}
		if intent.Status != models.IntentPending {
			return ErrIntentNotPending
		}

		// Cancelling is the cashier explicitly walking away, so the expiry is
		// pulled past the grace window: the unique code slot is free for the next
		// charge instead of staying warm for a buyer who already left.
		expiredAt := date.Now(ctx).Add(-uniqueCodeGrace - time.Second)

		result, err := db.Exec(ctx,
			"update payment_intents set status = ?, expires_at = ? where id = ? and tenant_id = ? and status = ?",
			models.IntentExpired, expiredAt, intent.ID, tenantID, models.IntentPending,
		)
		if err != nil {
			return fmt.Errorf("payment intent: cancel: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("payment intent: cancel rows: %w", err)
		}
		if affected == 0 {
			return ErrIntentNotPending
		}

		if intent.OrderID != nil {
			if _, err := db.Exec(ctx,
				"update orders set status = ? where id = ? and tenant_id = ? and status = ?",
				models.StatusCancelled, *intent.OrderID, tenantID, models.StatusPendingPayment,
			); err != nil {
				return fmt.Errorf("payment intent: cancel order: %w", err)
			}
		}

		intent.Status = models.IntentExpired
		intent.ExpiresAt = expiredAt
		cancelled = intent

		return nil
	})

	return cancelled, err
}

// settle flips one pending intent to PAID. The update only touches a row that is
// still pending, so a webhook racing a manual confirm settles exactly once; the
// linked draft order is completed and its stock cut in the same transaction.
//
// A webhook settlement never rolls back because the shelf ran dry: the money has
// already arrived, so the order completes, the shortage is recorded on the intent
// and the stock is clamped at zero.
func settle(ctx context.Context, intent *models.PaymentIntent, by models.VerifiedBy, now time.Time) error {
	result, err := db.Exec(ctx,
		"update payment_intents set status = ?, verified_by = ?, paid_at = ? where id = ? and status = ?",
		models.IntentPaid, by, now, intent.ID, models.IntentPending,
	)
	if err != nil {
		return fmt.Errorf("payment intent: settle: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("payment intent: settle rows: %w", err)
	}
	if affected == 0 {
		return ErrIntentNotPending
	}

	intent.Status = models.IntentPaid
	intent.VerifiedBy = &by
	intent.PaidAt = &now

	if intent.OrderID == nil || intent.TenantID == nil {
		return nil
	}

	short, err := SettleOrder(ctx, *intent.TenantID, *intent.OrderID, by == models.VerifiedWebhook)
	if err != nil {
		return err
	}
	if short {
		if _, err := db.Exec(ctx,
			"update payment_intents set stock_short_at = ? where id = ?",
			now, intent.ID,
		); err != nil {
			return fmt.Errorf("payment intent: record stock shortage: %w", err)
		}
		intent.StockShortAt = &now
	}

	return nil
}

// expireSiblings retires the shop's other pending counter charges, because one
// buyer pays one QR and the rest of the streak is stale.
func expireSiblings(ctx context.Context, tenantID, intentID uuid.UUID) error {
	if _, err := db.Exec(ctx,
		"update payment_intents set status = ? where tenant_id = ? and type = ? and status = ? and id <> ?",
		models.IntentExpired, tenantID, models.IntentPOS, models.IntentPending, intentID,
	); err != nil {
		return fmt.Errorf("payment intent: expire siblings: %w", err)
	}

	return nil
}

// BillingInvoice is one Larisa subscription charge: what the owner pays toward
// the platform, the plan it buys, and the QRIS to pay it with.
type BillingInvoice struct {
	Intent      models.PaymentIntent
	Plan        models.SubscriptionTier
	Price       numeric.Decimal
	Merchant    string
	DynamicQRIS string
}

// Subscribe opens a Larisa invoice for the owner's chosen plan. The intent keeps
// its tenant so a matched notification, which carries no tenant, still resolves
// the owner being billed; the plan upgrades only once the payment settles. The
// invoice pays the plan price exactly: no unique code is added, so a shop paying
// a subscription never competes for the counter's marker band.
func Subscribe(ctx context.Context, tenant models.Tenant, plan models.SubscriptionTier) (BillingInvoice, error) {
	price, ok := planPrice(plan)
	if !ok {
		return BillingInvoice{}, ErrPlanNotBillable
	}

	config, found, err := loadBillingConfig(ctx)
	if err != nil {
		return BillingInvoice{}, err
	}
	if !found {
		return BillingInvoice{}, ErrBillingQRISMissing
	}

	now := date.Now(ctx)

	if _, err := db.Exec(ctx,
		"update payment_intents set status = ? where tenant_id = ? and type = ? and status = ?",
		models.IntentExpired, tenant.ID, models.IntentSubscription, models.IntentPending,
	); err != nil {
		return BillingInvoice{}, fmt.Errorf("billing: retire pending invoice: %w", err)
	}

	code := 0
	amount := price

	dynamic, err := qris.Dynamic(config.QRISRawString, amount)
	if err != nil {
		return BillingInvoice{}, fmt.Errorf("billing: build invoice QRIS: %w", err)
	}

	intent := models.PaymentIntent{
		TenantID:          &tenant.ID,
		Type:              models.IntentSubscription,
		BaseAmount:        price,
		UniqueCode:        code,
		FinalAmount:       amount,
		DynamicQRISString: &dynamic,
		Status:            models.IntentPending,
		ExpiresAt:         now.Add(subscriptionIntentTTL),
		CreatedAt:         now,
	}
	if err := model.Create(ctx, &intent); err != nil {
		return BillingInvoice{}, fmt.Errorf("billing: create invoice: %w", err)
	}

	return BillingInvoice{
		Intent:      intent,
		Plan:        plan,
		Price:       price,
		Merchant:    stringOrEmpty(config.MerchantName),
		DynamicQRIS: dynamic,
	}, nil
}

// planPrice is the monthly price of a paid tier, or false for a free one.
func planPrice(plan models.SubscriptionTier) (numeric.Decimal, bool) {
	switch plan {
	case models.TierPro:
		return numeric.FromInt(30000), true
	case models.TierPremium:
		return numeric.FromInt(80000), true
	default:
		return numeric.FromInt(0), false
	}
}

// loadBillingConfig reads Larisa's own QRIS sticker, the one row of
// tenant_payment_configs that has no tenant because it is the platform's.
func loadBillingConfig(ctx context.Context) (models.TenantPaymentConfig, bool, error) {
	config, err := db.SelectOne[models.TenantPaymentConfig](ctx,
		"select * from tenant_payment_configs where tenant_id is null",
	)
	if db.IsNotFound(err) {
		return models.TenantPaymentConfig{}, false, nil
	}
	if err != nil {
		return models.TenantPaymentConfig{}, false, fmt.Errorf("billing: load config: %w", err)
	}

	return config, true, nil
}

func stringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// ExpireIntents retires every charge whose payment window has passed. The sweep
// runs on a schedule so a QR the buyer never paid never blocks a later one.
func ExpireIntents(ctx context.Context) (int64, error) {
	result, err := db.Exec(ctx,
		"update payment_intents set status = ? where status = ? and expires_at <= ?",
		models.IntentExpired, models.IntentPending, date.Now(ctx),
	)
	if err != nil {
		return 0, fmt.Errorf("payment intent: expire: %w", err)
	}

	expired, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("payment intent: expire rows: %w", err)
	}

	return expired, nil
}

// NotificationInput is what the owner's Android listener reported about one
// money-in notification.
type NotificationInput struct {
	ListenerToken string
	SourceApp     string
	RawText       string
}

// NotificationResult reports which charge a notification settled, if any, and
// whether the payment activated a subscription.
type NotificationResult struct {
	Notification models.PaymentNotification
	Matched      bool
	Activated    bool
}

// ReceiveNotification authenticates the listener, keeps the notification for
// review, and matches it to a pending charge by exact amount. A match settles
// the charge as a webhook payment; a subscription invoice also extends the
// owner's plan in the same transaction.
func ReceiveNotification(ctx context.Context, input NotificationInput) (NotificationResult, error) {
	owner, err := listenerOwner(ctx, input.ListenerToken, input.SourceApp)
	if err != nil {
		return NotificationResult{}, err
	}

	var result NotificationResult

	err = db.Transaction(ctx, func(ctx context.Context) error {
		note := models.PaymentNotification{
			TenantID:   owner,
			SourceApp:  input.SourceApp,
			RawText:    input.RawText,
			ReceivedAt: date.Now(ctx),
		}
		if amount, ok := money.FromText(input.RawText); ok {
			note.ParsedAmount = &amount
		}
		if err := model.Create(ctx, &note); err != nil {
			return fmt.Errorf("payment notification: create: %w", err)
		}
		result.Notification = note

		if note.ParsedAmount == nil {
			return nil
		}

		intent, found, err := matchByAmount(ctx, note.ParsedAmount, note.TenantID)
		if err != nil || !found {
			return err
		}

		if err := settle(ctx, &intent, models.VerifiedWebhook, note.ReceivedAt); err != nil {
			return err
		}
		if _, err := db.Exec(ctx,
			"update payment_notifications set matched_intent_id = ? where id = ?", intent.ID, note.ID,
		); err != nil {
			return fmt.Errorf("payment notification: mark matched: %w", err)
		}

		note.MatchedIntentID = &intent.ID
		result.Notification = note
		result.Matched = true

		if !intent.IsSubscription() {
			return expireSiblings(ctx, *intent.TenantID, intent.ID)
		}

		if err := activatePlan(ctx, *intent.TenantID, intent.BaseAmount); err != nil {
			return err
		}
		result.Activated = true

		return nil
	})

	return result, err
}

// listenerOwner resolves which shop's listener sent the notification, accepting
// only a token whose hash the shop already stored. A Larisa billing notification
// carries no tenant, because it pays the platform.
func listenerOwner(ctx context.Context, raw, sourceApp string) (*uuid.UUID, error) {
	hash := token.Hash(raw)

	config, err := db.SelectOne[models.TenantPaymentConfig](ctx,
		"select * from tenant_payment_configs where listener_token_hash = ? and tenant_id is not null", hash,
	)
	if err == nil {
		return config.TenantID, nil
	}
	if !db.IsNotFound(err) {
		return nil, fmt.Errorf("payment listener: resolve: %w", err)
	}

	if sourceApp != larisaListenerApp {
		return nil, ErrListenerRejected
	}

	_, found, err := loadBillingConfigByHash(ctx, hash)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrListenerRejected
	}

	return nil, nil
}

func loadBillingConfigByHash(ctx context.Context, hash string) (models.TenantPaymentConfig, bool, error) {
	config, err := db.SelectOne[models.TenantPaymentConfig](ctx,
		"select * from tenant_payment_configs where listener_token_hash = ? and tenant_id is null", hash,
	)
	if db.IsNotFound(err) {
		return models.TenantPaymentConfig{}, false, nil
	}
	if err != nil {
		return models.TenantPaymentConfig{}, false, fmt.Errorf("payment listener: load billing: %w", err)
	}

	return config, true, nil
}

// matchByAmount finds the pending charge whose exact amount the buyer paid. The
// window reaches back past expiry, because money that left a wallet arrives a
// little late and must still settle the charge it paid.
func matchByAmount(ctx context.Context, paid *numeric.Decimal, tenantID *uuid.UUID) (models.PaymentIntent, bool, error) {
	query := db.Table("payment_intents").
		WhereEq("final_amount", *paid).
		WhereEq("status", models.IntentPending).
		WhereGt("expires_at", date.Now(ctx).Add(-notificationMatchWindow))
	if tenantID != nil {
		query = query.WhereEq("tenant_id", *tenantID)
	}

	intent, err := query.OrderByDesc("created_at").First[models.PaymentIntent](ctx)
	if db.IsNotFound(err) {
		return models.PaymentIntent{}, false, nil
	}
	if err != nil {
		return models.PaymentIntent{}, false, fmt.Errorf("payment intent: match: %w", err)
	}

	return intent, true, nil
}

// activatePlan upgrades the owner's tier and pushes the expiry a month from the
// later of now and the running subscription, so paying early adds time.
func activatePlan(ctx context.Context, tenantID uuid.UUID, price numeric.Decimal) error {
	tenant, err := model.Find[models.Tenant](ctx, tenantID)
	if err != nil {
		return fmt.Errorf("billing: load tenant: %w", err)
	}

	now := date.Now(ctx)
	start := now
	if tenant.SubscriptionExpiresAt != nil && tenant.SubscriptionExpiresAt.After(now) {
		start = *tenant.SubscriptionExpiresAt
	}

	tier := tierForPrice(price)
	if tier == models.TierFree {
		tier = tenant.SubscriptionTier
	}

	expires := start.AddDate(0, 1, 0)

	// The tier and expiry go through a plain update because the model helper
	// only writes columns whose value differs from the loaded struct, and this
	// struct was loaded fresh from the very row being changed.
	if _, err := db.Exec(ctx,
		"update tenants set subscription_tier = ?, subscription_expires_at = ? where id = ?",
		tier, expires, tenantID,
	); err != nil {
		return fmt.Errorf("billing: activate plan: %w", err)
	}

	return nil
}

// tierForPrice maps a billed plan price back to the tier it buys, comparing by
// value so a decimal parsed as "30000.00" still matches the plan's price.
func tierForPrice(price numeric.Decimal) models.SubscriptionTier {
	for _, plan := range []models.SubscriptionTier{models.TierPro, models.TierPremium} {
		if amount, ok := planPrice(plan); ok && amount.Cmp(price) == 0 {
			return plan
		}
	}

	return models.TierFree
}
