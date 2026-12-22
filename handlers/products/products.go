// Package products manages the sellable menu, its manual HPP, and the derived
// ready-to-sell stock computed from each product's recipe.
package products

import (
	"net/http"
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

type StoreProduct struct {
	Category     string          `json:"category"`
	Name         string          `json:"name"`
	ImageURL     string          `json:"image_url"`
	SellingPrice numeric.Decimal `json:"selling_price"`
	HPPAmount    numeric.Decimal `json:"hpp_amount"`
	IsActive     *bool           `json:"is_active"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.ImageURL, rule.Max(2_000_000)),
		rule.Field(&f.SellingPrice, rule.Required, rule.Min(0)),
		rule.Field(&f.HPPAmount, rule.Required, rule.Min(0)),
	)
}

type UpdateProduct struct {
	Category     validation.Sometimes[string]          `json:"category"`
	Name         validation.Sometimes[string]          `json:"name"`
	ImageURL     validation.Sometimes[string]          `json:"image_url"`
	SellingPrice validation.Sometimes[numeric.Decimal] `json:"selling_price"`
	HPPAmount    validation.Sometimes[numeric.Decimal] `json:"hpp_amount"`
	IsActive     validation.Sometimes[bool]            `json:"is_active"`
}

func (f *UpdateProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.Name, rule.Max(150)),
		rule.Field(&f.ImageURL, rule.Max(2_000_000)),
		rule.Field(&f.SellingPrice, rule.Min(0)),
		rule.Field(&f.HPPAmount, rule.Min(0)),
	)
}

// Index lists the tenant's products with their live derived stock. A cashier
// gets the sellable card only, without the cost price.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	rows, err := services.ProductsWithStock(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	if isCashier(r) {
		return web.JSON(services.POSProducts(rows))
	}

	return web.JSON(rows)
}

// Show returns one product with its live stock and recipe lines.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, guard := productFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	stock, err := services.ProductWithStock(r, tenant.ID, product.ID)
	if err != nil {
		return web.Fail(err)
	}

	recipes, err := services.RecipeLines(r, product.ID)
	if err != nil {
		return web.Fail(err)
	}

	if isCashier(r) {
		return web.JSON(map[string]any{
			"product":         stock.WithoutCost(),
			"recipes":         recipes,
			"available_stock": stock.AvailableStock,
		})
	}

	return web.JSON(map[string]any{
		"product":         product,
		"recipes":         recipes,
		"available_stock": stock.AvailableStock,
	})
}

// Store creates a product for the tenant.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	product, err := actions.CreateProduct(r, tenant.ID, actions.ProductInput{
		Category:     form.Category,
		Name:         form.Name,
		ImageURL:     form.ImageURL,
		SellingPrice: form.SellingPrice,
		HPPAmount:    form.HPPAmount,
		IsActive:     form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(product)
}

// Update edits a product; the historic HPP on past orders is untouched because
// order items keep their own snapshot.
func Update(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, guard := productFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	form, err := r.Validate[UpdateProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateProduct(r, &product, productUpdate(form)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}

// Destroy removes a product the tenant owns, unless past orders still reference it.
func Destroy(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, guard := productFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	err := actions.DeleteProduct(r, &product)
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return web.Abortf(409, "Produk tidak dapat dihapus karena sudah pernah terjual.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func productUpdate(form UpdateProduct) actions.ProductUpdate {
	update := actions.ProductUpdate{}
	if value, ok := form.Category.Get(); ok {
		update.Category = &value
	}
	if value, ok := form.Name.Get(); ok {
		update.Name = &value
	}
	if value, ok := form.ImageURL.Get(); ok {
		update.ImageURL = &value
	}
	if value, ok := form.SellingPrice.Get(); ok {
		update.SellingPrice = &value
	}
	if value, ok := form.HPPAmount.Get(); ok {
		update.HPPAmount = &value
	}
	if value, ok := form.IsActive.Get(); ok {
		update.IsActive = &value
	}

	return update
}

// Page renders the catalog with each product's live stock, its takaran, and the
// materials a new takaran may reference.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	products, err := services.ProductsWithStock(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	recipes, err := services.ProductRecipes(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	materials, err := services.Materials(r, tenant.ID, services.MaterialFilters{})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/Produk", inertia.Props{
		"products":  products,
		"recipes":   recipes,
		"materials": materials,
	})
}

// StorePage creates a product from the catalog form.
func StorePage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateProduct(r, tenant.ID, actions.ProductInput{
		Category:     form.Category,
		Name:         form.Name,
		ImageURL:     form.ImageURL,
		SellingPrice: form.SellingPrice,
		HPPAmount:    form.HPPAmount,
		IsActive:     form.IsActive,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Produk "+form.Name+" ditambahkan.")

	return web.Back()
}

// UpdatePage edits a product from the catalog form.
func UpdatePage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, guard := productFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	form, err := r.Validate[UpdateProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateProduct(r, &product, productUpdate(form)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Perubahan produk disimpan.")

	return web.Back()
}

// DestroyPage removes a product, or explains why past sales keep it.
func DestroyPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, guard := productFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	err := actions.DeleteProduct(r, &product)
	if db.FailureOf(err) == db.ForeignKeyViolation {
		inertia.Flash(r, "error", "Produk tidak dapat dihapus karena sudah pernah terjual.")

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Produk "+product.Name+" dihapus.")

	return web.Back()
}

// isCashier reports whether the caller holds the counter role, so read handlers
// can answer with the cashier view of a record instead of the full one.
func isCashier(r *web.Request) bool {
	user := models.CurrentUser(r)

	return user != nil && user.Role == models.RoleCashier
}

// productFromRoute loads the product named by the route inside the tenant,
// answering 404 for another tenant's product.
func productFromRoute(r *web.Request, tenantID uuid.UUID) (models.Product, *web.Response) {
	productID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return models.Product{}, web.Abort(http.StatusNotFound)
	}

	product, err := services.Product(r, tenantID, productID)
	if db.IsNotFound(err) {
		return models.Product{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.Product{}, web.Fail(err)
	}

	return product, nil
}
