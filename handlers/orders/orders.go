// Package orders is the cashier's checkout: it records a sale, deducts the
// combined ingredient need atomically, and lists unified order history.
package orders

import (
	"fmt"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
)

type Item struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

// OrderForm is the counter cart: the API's checkout request, and the record the
// POS manual-payment route reads.
type OrderForm struct {
	Channel           models.Channel                             `json:"channel"`
	ServiceIdentifier *string                                    `json:"service_identifier"`
	ExternalOrderID   *string                                    `json:"external_order_id"`
	PromoSubsidy      numeric.Decimal                            `json:"promo_subsidy"`
	PaymentMethod     validation.Sometimes[models.PaymentMethod] `json:"payment_method"`
	CashReceived      validation.Sometimes[numeric.Decimal]      `json:"cash_received"`
	Items             []Item                                     `json:"items"`
}

func (f *OrderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Channel, rule.Required, rule.In(
			models.ChannelDineIn, models.ChannelTakeaway,
			models.ChannelGoFood, models.ChannelGrabFood, models.ChannelShopeeFood,
		)),
		rule.Field(&f.PaymentMethod, rule.In(
			models.PaymentCash, models.PaymentQRIS, models.PaymentDebit,
			models.PaymentTransfer, models.PaymentOther,
		)),
		rule.Field(&f.CashReceived, rule.Min(0)),
	)
}

// StoreOrder is the API checkout request; the embedded field keeps the
// "StoreOrder" name the request readers use.
type StoreOrder struct {
	OrderForm
}

func (f *StoreOrder) Rules() validation.Rules {
	return f.OrderForm.Rules()
}

// APIForm is the counter cart as the HTTP API answers it, with the field name
// the API's readers expect.
type APIForm struct {
	OrderForm
}

func (f *APIForm) Rules() validation.Rules {
	return f.OrderForm.Rules()
}

// RecordOrder is the counter request on the session route, whose sale waits for
// a payment before it counts.
type RecordOrder struct {
	OrderForm
}

func (f *RecordOrder) Rules() validation.Rules {
	form := &f.OrderForm

	return validation.For(form,
		rule.Field(&form.Channel, rule.Required, rule.In(
			models.ChannelDineIn, models.ChannelTakeaway,
			models.ChannelGoFood, models.ChannelGrabFood, models.ChannelShopeeFood,
		)),
		rule.Field(&form.PaymentMethod, rule.In(
			models.PaymentCash, models.PaymentQRIS, models.PaymentDebit,
			models.PaymentTransfer, models.PaymentOther,
		)),
		rule.Field(&form.CashReceived, rule.Min(0)),
	)
}

// Index lists the unified order history, newest first. A cashier sees the
// counter view, without the payout and commission fields.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	var filters services.OrderFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	rows, err := services.Orders(r, tenant.ID, filters)
	if err != nil {
		return web.Fail(err)
	}

	if isCashier(r) {
		return web.JSON(services.POSOrders(rows))
	}

	return web.JSON(rows)
}

// Show returns one order with its item snapshots.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	order, guard := orderFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	items, err := services.OrderItems(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}

	if isCashier(r) {
		return web.JSON(map[string]any{"order": order.WithoutMoney(), "items": items})
	}

	return web.JSON(map[string]any{"order": order, "items": items})
}

// Store runs the atomic checkout and returns the refreshed product stock cards.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, result, guard := checkout(r, form, false)
	if guard != nil {
		return guard
	}

	stock, err := services.ProductsWithStock(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"order":    result.Order,
		"items":    result.Items,
		"products": stock,
	})
}

// StorePage records the counter sale that waits for a manual payment: the order
// is written as a PENDING_PAYMENT draft and its charge is opened for the cart
// total, so the receipt only arrives once that payment settles.
func StorePage(r *web.Request) *web.Response {
	form, err := r.Validate[RecordOrder]()
	if err != nil {
		return web.Fail(err)
	}

	// A QRIS sale needs the shop's sticker before anything is written, so a
	// shop with none is refused with a validation error instead of a draft
	// order left behind by a failed charge.
	if paymentMethod(&form.OrderForm) == models.PaymentQRIS {
		configured, err := actions.QRISConfigured(r, authn.CurrentTenant(r).ID)
		if err != nil {
			return web.Fail(err)
		}
		if !configured {
			return web.Invalid("payment_method", actions.ErrPaymentConfigMissing.Error())
		}
	}

	tenant, result, guard := checkout(r, StoreOrder{OrderForm: form.OrderForm}, true)
	if guard != nil {
		return guard
	}

	if _, err := actions.OpenIntentForOrder(r, tenant.ID, result.Order.ID, draftTotal(result.Order)); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/cashier")
}

// Page renders the unified order history with the active filters.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	var filters services.OrderFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	orders, err := services.Orders(r, tenant.ID, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/Riwayat", inertia.Props{
		"orders":  orders,
		"filters": filters,
	})
}

// checkout reads the cart a validated counter form carries, either as a finished
// sale or, with awaitPayment, as a draft that waits for its charge to settle.
func checkout(r *web.Request, form StoreOrder, awaitPayment bool) (models.Tenant, actions.CheckoutResult, *web.Response) {
	cart := &form.OrderForm

	tenant := authn.CurrentTenant(r)

	if guard := validateCart(cart); guard != nil {
		return models.Tenant{}, actions.CheckoutResult{}, guard
	}

	var cashierID *uuid.UUID
	if user := models.CurrentUser(r); user != nil {
		cashierID = &user.ID
		if user.Role == models.RoleCashier {
			cart.PromoSubsidy = numeric.FromInt(0)
			cart.ExternalOrderID = nil
		}
	}

	result, err := actions.Checkout(r, tenant, actions.CheckoutInput{
		CashierID:         cashierID,
		Channel:           cart.Channel,
		ServiceIdentifier: cart.ServiceIdentifier,
		ExternalOrderID:   cart.ExternalOrderID,
		PromoSubsidy:      cart.PromoSubsidy,
		PaymentMethod:     paymentMethod(cart),
		CashReceived:      cashReceived(cart),
		Lines:             checkoutLines(cart.Items),
		AwaitPayment:      awaitPayment,
	})
	if err != nil {
		return models.Tenant{}, actions.CheckoutResult{}, web.Fail(err)
	}

	return *tenant, result, nil
}

// draftTotal is what the buyer owes on a draft order: the cart plus its tax.
func draftTotal(order models.Order) numeric.Decimal {
	return order.GrossAmount.Add(order.TaxAmount)
}

// isCashier reports whether the caller holds the counter role, so read handlers
// can answer with the cashier view of a record instead of the full one.
func isCashier(r *web.Request) bool {
	user := models.CurrentUser(r)

	return user != nil && user.Role == models.RoleCashier
}

// orderFromRoute loads the order named by the route inside the tenant, answering
// 404 for another tenant's order.
func orderFromRoute(r *web.Request, tenantID uuid.UUID) (models.Order, *web.Response) {
	orderID, err := uuid.Parse(r.PathValue("order"))
	if err != nil {
		return models.Order{}, web.Abort(http.StatusNotFound)
	}

	order, err := services.Order(r, tenantID, orderID)
	if db.IsNotFound(err) {
		return models.Order{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.Order{}, web.Fail(err)
	}

	return order, nil
}

func checkoutLines(items []Item) []actions.Line {
	lines := make([]actions.Line, len(items))
	for i, item := range items {
		lines[i] = actions.Line{ProductID: item.ProductID, Quantity: item.Quantity}
	}

	return lines
}

// paymentMethod reads the settlement method the cart sent, leaving it empty so
// the checkout defaults it by channel.
func paymentMethod(form *OrderForm) models.PaymentMethod {
	if value, ok := form.PaymentMethod.Get(); ok {
		return value
	}

	return ""
}

func cashReceived(form *OrderForm) *numeric.Decimal {
	if value, ok := form.CashReceived.Get(); ok {
		return &value
	}

	return nil
}

func validateCart(form *OrderForm) *web.Response {
	var invalid validation.Errors

	if len(form.Items) == 0 {
		invalid.Add("items", "Keranjang tidak boleh kosong.")
	}
	for i, item := range form.Items {
		if item.Quantity <= 0 {
			invalid.Add(fmt.Sprintf("items.%d.quantity", i), "Jumlah harus lebih dari 0.")
		}
	}

	if form.Channel == models.ChannelDineIn || form.Channel == models.ChannelTakeaway {
		if form.ServiceIdentifier == nil || strings.TrimSpace(*form.ServiceIdentifier) == "" {
			invalid.Add("service_identifier", "Nomor meja atau nomor antrian wajib diisi.")
		}
	}

	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	return nil
}
