// Package orders is the cashier's checkout: it records a sale, deducts the
// combined ingredient need atomically, and lists unified order history.
package orders

import (
	"fmt"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/handlers/products"
	"app/models"
	"app/support/scope"
)

type Item struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type StoreOrder struct {
	Channel           models.Channel  `json:"channel"`
	ServiceIdentifier *string         `json:"service_identifier"`
	ExternalOrderID   *string         `json:"external_order_id"`
	PromoSubsidy      numeric.Decimal `json:"promo_subsidy"`
	Items             []Item          `json:"items"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Channel, rule.Required, rule.In(
			models.ChannelDineIn, models.ChannelTakeaway,
			models.ChannelGoFood, models.ChannelGrabFood, models.ChannelShopeeFood,
		)),
	)
}

// Index lists the unified order history, newest first.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	var filters struct {
		Channel string `json:"channel"`
		Status  string `json:"status"`
		Q       string `json:"q"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Order]().WhereEq("tenant_id", tenant.ID)
	if filters.Channel != "" {
		query = query.WhereEq("channel", filters.Channel)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Q != "" {
		query = query.WhereLike("order_number", "%"+filters.Q+"%", false)
	}

	rows, err := query.Latest("ordered_at").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(rows)
}

// Show returns one order with its item snapshots.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	order, err := scope.Route[models.Order](r, tenant.ID, "order")
	if err != nil {
		return web.Fail(err)
	}

	items, err := db.Select[models.OrderItem](r, "select * from order_items where order_id = ?", order.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"order": order, "items": items})
}

// Store runs the atomic checkout and returns the refreshed product stock cards.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}
	if guard := validateCart(form); guard != nil {
		return guard
	}

	lines := make([]actions.Line, len(form.Items))
	for i, item := range form.Items {
		lines[i] = actions.Line{ProductID: item.ProductID, Quantity: item.Quantity}
	}

	user := models.CurrentUser(r)
	result, err := actions.Checkout(r, tenant, actions.CheckoutInput{
		CashierID:         &user.ID,
		Channel:           form.Channel,
		ServiceIdentifier: form.ServiceIdentifier,
		ExternalOrderID:   form.ExternalOrderID,
		PromoSubsidy:      form.PromoSubsidy,
		Lines:             lines,
	})
	if err != nil {
		return web.Fail(err)
	}

	stock, err := products.List(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"order":    result.Order,
		"items":    result.Items,
		"products": stock,
	})
}

func validateCart(form StoreOrder) *web.Response {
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
