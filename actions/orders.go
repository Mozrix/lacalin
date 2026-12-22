package actions

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// Line is one product and how many portions the cart holds.
type Line struct {
	ProductID uuid.UUID
	Quantity  int
}

// CheckoutInput is the validated cart handed to Checkout.
type CheckoutInput struct {
	CashierID         *uuid.UUID
	Channel           models.Channel
	ServiceIdentifier *string
	ExternalOrderID   *string
	PromoSubsidy      numeric.Decimal
	PaymentMethod     models.PaymentMethod
	CashReceived      *numeric.Decimal
	Lines             []Line
}

// CheckoutResult carries the committed order and its item snapshots.
type CheckoutResult struct {
	Order models.Order
	Items []models.OrderItem
}

// Checkout writes one order atomically: it locks every affected raw material in
// ascending id order, rejects the cart when any combined requirement exceeds
// stock, then deducts stock and records the sale in the ledger.
func Checkout(ctx context.Context, tenant *models.Tenant, input CheckoutInput) (CheckoutResult, error) {
	if existing, found, err := findExternalOrder(ctx, tenant.ID, input); err != nil {
		return CheckoutResult{}, err
	} else if found {
		return existing, nil
	}

	byProduct, err := loadProducts(ctx, tenant.ID, input.Lines)
	if err != nil {
		return CheckoutResult{}, err
	}

	required, err := requiredMaterials(ctx, input.Lines)
	if err != nil {
		return CheckoutResult{}, err
	}

	gross := grossAmount(byProduct, input.Lines)
	tax := percentOf(gross, tenant.PB1TaxPct)
	commission := percentOf(gross, tenant.CommissionFor(input.Channel))
	subsidy := clampSubsidy(input.PromoSubsidy, gross)

	var result CheckoutResult

	err = db.Transaction(ctx, func(ctx context.Context) error {
		order := models.Order{
			TenantID:           tenant.ID,
			CashierID:          input.CashierID,
			OrderNumber:        orderNumber(input.Channel, date.Now(ctx)),
			Channel:            input.Channel,
			ExternalOrderID:    input.ExternalOrderID,
			ServiceIdentifier:  input.ServiceIdentifier,
			Status:             models.StatusCompleted,
			GrossAmount:        gross,
			TaxAmount:          tax,
			PlatformCommission: commission,
			PromoSubsidy:       subsidy,
			NetPayout:          gross.Sub(commission).Sub(subsidy),
			PaymentMethod:      paymentMethodFor(input),
			CashReceived:       input.CashReceived,
		}
		if err := model.Create(ctx, &order); err != nil {
			return err
		}

		if err := deductStock(ctx, tenant.ID, order.ID, required); err != nil {
			return err
		}

		items, err := createItems(ctx, order.ID, byProduct, input.Lines)
		if err != nil {
			return err
		}

		result = CheckoutResult{Order: order, Items: items}

		return nil
	})
	if db.IsUniqueViolation(err) {
		existing, found, lookupErr := findExternalOrder(ctx, tenant.ID, input)
		if lookupErr != nil {
			return CheckoutResult{}, lookupErr
		}
		if found {
			return existing, nil
		}
	}
	if err != nil {
		return CheckoutResult{}, err
	}

	return result, nil
}

// Void cancels a completed order and returns every deducted material to stock.
func Void(ctx context.Context, tenantID, orderID uuid.UUID) (models.Order, error) {
	var order models.Order

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.Order](ctx,
			"select * from orders where id = ? and tenant_id = ? for update",
			orderID, tenantID,
		)
		if err != nil {
			return err
		}
		if locked.Status == models.StatusCancelled {
			return AlreadyVoidedError{}
		}

		restore, err := restoredMaterials(ctx, locked.ID)
		if err != nil {
			return err
		}

		if _, err := db.Exec(ctx, "update orders set status = ? where id = ?", models.StatusCancelled, locked.ID); err != nil {
			return err
		}

		if err := creditStock(ctx, tenantID, locked.ID, restore); err != nil {
			return err
		}

		locked.Status = models.StatusCancelled
		order = locked

		return nil
	})

	return order, err
}

// InsufficientStockError reports every material a cart overreaches.
type InsufficientStockError struct {
	Shortages []Shortage
}

type Shortage struct {
	Material  string
	Required  numeric.Decimal
	Available numeric.Decimal
}

func (e InsufficientStockError) Error() string {
	parts := make([]string, len(e.Shortages))
	for i, s := range e.Shortages {
		parts[i] = fmt.Sprintf("%s (butuh %s, tersedia %s)", s.Material, s.Required, s.Available)
	}

	return "Stok bahan baku tidak cukup: " + strings.Join(parts, "; ") + "."
}

func (InsufficientStockError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

// AlreadyVoidedError reports a void of an order that is already cancelled.
type AlreadyVoidedError struct{}

func (AlreadyVoidedError) Error() string {
	return "Pesanan sudah dibatalkan sebelumnya."
}

func (AlreadyVoidedError) StatusCode() int {
	return http.StatusConflict
}

func loadProducts(ctx context.Context, tenantID uuid.UUID, lines []Line) (map[uuid.UUID]models.Product, error) {
	ids := lineProductIDs(lines)

	products, err := db.Select[models.Product](ctx,
		"select * from products where tenant_id = ? and id in (?)",
		tenantID, db.In(ids),
	)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]models.Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}

	for _, line := range lines {
		if _, ok := byID[line.ProductID]; !ok {
			return nil, fmt.Errorf("checkout: product %s not found for tenant", line.ProductID)
		}
	}

	return byID, nil
}

func requiredMaterials(ctx context.Context, lines []Line) (map[uuid.UUID]numeric.Decimal, error) {
	ids := lineProductIDs(lines)

	recipes, err := db.Select[models.ProductRecipe](ctx,
		"select product_id, raw_material_id, quantity_required from product_recipes where product_id in (?)",
		db.In(ids),
	)
	if err != nil {
		return nil, err
	}

	perProduct := map[uuid.UUID][]models.ProductRecipe{}
	for _, recipe := range recipes {
		perProduct[recipe.ProductID] = append(perProduct[recipe.ProductID], recipe)
	}

	required := map[uuid.UUID]numeric.Decimal{}
	for _, line := range lines {
		for _, recipe := range perProduct[line.ProductID] {
			need := recipe.QuantityRequired.Mul(numeric.FromInt(int64(line.Quantity)))
			required[recipe.RawMaterialID] = required[recipe.RawMaterialID].Add(need)
		}
	}

	return required, nil
}

func deductStock(ctx context.Context, tenantID, orderID uuid.UUID, required map[uuid.UUID]numeric.Decimal) error {
	if len(required) == 0 {
		return nil
	}

	ids := sortedMaterialIDs(required)

	locked, err := db.Select[models.RawMaterial](ctx,
		"select * from raw_materials where tenant_id = ? and id in (?) order by id asc for update",
		tenantID, db.In(ids),
	)
	if err != nil {
		return err
	}

	byID := map[uuid.UUID]models.RawMaterial{}
	for _, material := range locked {
		byID[material.ID] = material
	}

	var shortages []Shortage
	for _, id := range ids {
		material, ok := byID[id]
		if !ok {
			return fmt.Errorf("checkout: raw material %s not found for tenant", id)
		}
		if required[id].Cmp(material.CurrentStock) > 0 {
			shortages = append(shortages, Shortage{
				Material:  material.Name,
				Required:  required[id],
				Available: material.CurrentStock,
			})
		}
	}
	if len(shortages) > 0 {
		return InsufficientStockError{Shortages: shortages}
	}

	now := date.Now(ctx)
	for _, id := range ids {
		balance := byID[id].CurrentStock.Sub(required[id])
		if _, err := db.Exec(ctx, "update raw_materials set current_stock = ?, updated_at = ? where id = ?", balance, now, id); err != nil {
			return err
		}
		if err := RecordMovement(ctx, tenantID, id, models.MovementOrderSale, orderID, required[id].Neg(), balance, nil); err != nil {
			return err
		}
	}

	return nil
}

func restoredMaterials(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]numeric.Decimal, error) {
	items, err := db.Select[models.OrderItem](ctx, "select * from order_items where order_id = ?", orderID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}

	productIDs := make([]uuid.UUID, 0, len(items))
	quantities := map[uuid.UUID]int{}
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
		quantities[item.ProductID] += item.Quantity
	}

	recipes, err := db.Select[models.ProductRecipe](ctx,
		"select product_id, raw_material_id, quantity_required from product_recipes where product_id in (?)",
		db.In(productIDs),
	)
	if err != nil {
		return nil, err
	}

	restore := map[uuid.UUID]numeric.Decimal{}
	for _, recipe := range recipes {
		quantity := quantities[recipe.ProductID]
		if quantity == 0 {
			continue
		}
		back := recipe.QuantityRequired.Mul(numeric.FromInt(int64(quantity)))
		restore[recipe.RawMaterialID] = restore[recipe.RawMaterialID].Add(back)
	}

	return restore, nil
}

func creditStock(ctx context.Context, tenantID, orderID uuid.UUID, restore map[uuid.UUID]numeric.Decimal) error {
	if len(restore) == 0 {
		return nil
	}

	ids := sortedMaterialIDs(restore)

	locked, err := db.Select[models.RawMaterial](ctx,
		"select * from raw_materials where tenant_id = ? and id in (?) order by id asc for update",
		tenantID, db.In(ids),
	)
	if err != nil {
		return err
	}

	byID := map[uuid.UUID]models.RawMaterial{}
	for _, material := range locked {
		byID[material.ID] = material
	}

	now := date.Now(ctx)
	for _, id := range ids {
		material, ok := byID[id]
		if !ok {
			return fmt.Errorf("void: raw material %s not found for tenant", id)
		}
		balance := material.CurrentStock.Add(restore[id])
		if _, err := db.Exec(ctx, "update raw_materials set current_stock = ?, updated_at = ? where id = ?", balance, now, id); err != nil {
			return err
		}
		if err := RecordMovement(ctx, tenantID, id, models.MovementOrderVoid, orderID, restore[id], balance, nil); err != nil {
			return err
		}
	}

	return nil
}

func createItems(ctx context.Context, orderID uuid.UUID, byProduct map[uuid.UUID]models.Product, lines []Line) ([]models.OrderItem, error) {
	items := make([]models.OrderItem, 0, len(lines))
	for _, line := range lines {
		product := byProduct[line.ProductID]
		item := models.OrderItem{
			OrderID:           orderID,
			ProductID:         product.ID,
			Quantity:          line.Quantity,
			UnitPriceSnapshot: product.SellingPrice,
			UnitHPPSnapshot:   product.HPPAmount,
		}
		if err := model.Create(ctx, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func findExternalOrder(ctx context.Context, tenantID uuid.UUID, input CheckoutInput) (CheckoutResult, bool, error) {
	if !input.Channel.IsOnline() || input.ExternalOrderID == nil || *input.ExternalOrderID == "" {
		return CheckoutResult{}, false, nil
	}

	order, err := db.SelectOne[models.Order](ctx,
		"select * from orders where tenant_id = ? and channel = ? and external_order_id = ?",
		tenantID, input.Channel, *input.ExternalOrderID,
	)
	if db.IsNotFound(err) {
		return CheckoutResult{}, false, nil
	}
	if err != nil {
		return CheckoutResult{}, false, err
	}

	items, err := db.Select[models.OrderItem](ctx, "select * from order_items where order_id = ?", order.ID)
	if err != nil {
		return CheckoutResult{}, false, err
	}

	return CheckoutResult{Order: order, Items: items}, true, nil
}

// clampSubsidy keeps a client-supplied promo subsidy inside the range the order
// can actually honour: never negative, never more than the gross it discounts.
// The action is the last gate, so a caller that bypasses the handler's role
// check still cannot push the payout below zero.
func clampSubsidy(subsidy, gross numeric.Decimal) numeric.Decimal {
	zero := numeric.FromInt(0)
	if subsidy.Sign() < 0 {
		return zero
	}
	if subsidy.Cmp(gross) > 0 {
		return gross
	}

	return subsidy
}

func grossAmount(byProduct map[uuid.UUID]models.Product, lines []Line) numeric.Decimal {
	total := numeric.FromInt(0)
	for _, line := range lines {
		total = total.Add(byProduct[line.ProductID].SellingPrice.Mul(numeric.FromInt(int64(line.Quantity))))
	}

	return total
}

func percentOf(amount, pct numeric.Decimal) numeric.Decimal {
	return amount.Mul(pct).Div(numeric.FromInt(100), 2)
}

func lineProductIDs(lines []Line) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{}
	var ids []uuid.UUID
	for _, line := range lines {
		if _, ok := seen[line.ProductID]; ok {
			continue
		}
		seen[line.ProductID] = struct{}{}
		ids = append(ids, line.ProductID)
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return a.Compare(b) })

	return ids
}

func sortedMaterialIDs(required map[uuid.UUID]numeric.Decimal) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(required))
	for id := range required {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return a.Compare(b) })

	return ids
}

func orderNumber(channel models.Channel, now time.Time) string {
	prefix := map[models.Channel]string{
		models.ChannelDineIn:     "DI",
		models.ChannelTakeaway:   "TA",
		models.ChannelGoFood:     "GF",
		models.ChannelGrabFood:   "GB",
		models.ChannelShopeeFood: "SP",
	}

	return fmt.Sprintf("%s-%s-%04d", prefix[channel], now.Format("20060102-150405"), rand.IntN(10000))
}

// paymentMethodFor defaults the settlement method by channel when the caller
// didn't pick one: a terminal sale is cash, an online order settles off-drawer.
func paymentMethodFor(input CheckoutInput) models.PaymentMethod {
	if input.PaymentMethod != "" {
		return input.PaymentMethod
	}
	if input.Channel.IsOnline() {
		return models.PaymentOther
	}

	return models.PaymentCash
}
