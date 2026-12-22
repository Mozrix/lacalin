package seeders

import (
	"context"
	"encoding/base64"
	"fmt"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	_, err := model.Query[models.User]().WhereEq("email", "owner@larisa.test").First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}

	ownerEmail := "owner@larisa.test"
	owner, err := factories.User.Create(ctx, func(user *models.User) {
		user.FullName = "Owner Demo"
		user.Email = &ownerEmail
	})
	if err != nil {
		return err
	}

	adminEmail := "admin@larisa.test"
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.FullName = "Super Admin"
		user.Email = &adminEmail
		user.Role = models.RoleSuperAdmin
	}); err != nil {
		return err
	}

	tenantID := owner.TenantID

	susu, err := material(ctx, tenantID, "Susu UHT Full Cream", "BHN-001", "Kopi & Susu", models.UnitML, "5000", "1000")
	if err != nil {
		return err
	}
	aren, err := material(ctx, tenantID, "Gula Aren Cair", "BHN-003", "Sirup & Bubuk", models.UnitML, "3000", "500")
	if err != nil {
		return err
	}
	kopi, err := material(ctx, tenantID, "Espresso Base", "BHN-002", "Kopi & Susu", models.UnitML, "4000", "800")
	if err != nil {
		return err
	}

	kopsuren, err := product(ctx, tenantID, "Kopi", "Kopsuren (Kopi Susu Aren)", "18000", "6500", drinkImage("Kopsuren", "#7A4E2D", "#E7C9A6", "#FFF6E9"))
	if err != nil {
		return err
	}
	matcha, err := product(ctx, tenantID, "Non-Kopi", "Matcha Latte", "22000", "8000", drinkImage("Matcha", "#5C8A3C", "#DCEBC8", "#FFFFFF"))
	if err != nil {
		return err
	}
	latte, err := product(ctx, tenantID, "Kopi", "Caffe Latte", "20000", "7000", drinkImage("Latte", "#A9744F", "#F1E0CC", "#FFFFFF"))
	if err != nil {
		return err
	}

	links := []struct {
		product uuid.UUID
		lines   []recipeLine
	}{
		{product: kopsuren, lines: []recipeLine{{material: kopi, quantity: "150"}, {material: susu, quantity: "100"}, {material: aren, quantity: "30"}}},
		{product: matcha, lines: []recipeLine{{material: susu, quantity: "200"}}},
		{product: latte, lines: []recipeLine{{material: kopi, quantity: "120"}, {material: susu, quantity: "150"}}},
	}

	for _, link := range links {
		for _, line := range link.lines {
			if err := recipe(ctx, link.product, line.material, line.quantity); err != nil {
				return err
			}
		}
	}

	return nil
}

type recipeLine struct {
	material uuid.UUID
	quantity string
}

func material(ctx context.Context, tenantID uuid.UUID, name, sku, category string, unit models.BaseUnit, stock, alert string) (uuid.UUID, error) {
	record := models.RawMaterial{
		TenantID:      tenantID,
		Name:          name,
		SKU:           &sku,
		Category:      category,
		BaseUnit:      unit,
		CurrentStock:  numeric.MustParse(stock),
		MinStockAlert: numeric.MustParse(alert),
	}
	if err := model.Create(ctx, &record); err != nil {
		return uuid.UUID{}, err
	}

	return record.ID, nil
}

func product(ctx context.Context, tenantID uuid.UUID, category, name, price, hpp, image string) (uuid.UUID, error) {
	record := models.Product{
		TenantID:     tenantID,
		Category:     category,
		Name:         name,
		ImageURL:     &image,
		SellingPrice: numeric.MustParse(price),
		HPPAmount:    numeric.MustParse(hpp),
		IsActive:     true,
	}
	if err := model.Create(ctx, &record); err != nil {
		return uuid.UUID{}, err
	}

	return record.ID, nil
}

// drinkImage renders a lightweight inline SVG so every seeded menu shows a real
// picture in the catalog and POS without shipping binary assets.
func drinkImage(label, accent, background, text string) string {
	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">`+
			`<rect width="240" height="240" rx="20" fill="%s"/>`+
			`<circle cx="120" cy="98" r="52" fill="%s"/>`+
			`<rect x="86" y="150" width="68" height="10" rx="5" fill="%s" opacity="0.55"/>`+
			`<text x="120" y="205" font-family="Arial, Helvetica, sans-serif" font-size="26" font-weight="700" fill="%s" text-anchor="middle">%s</text>`+
			`</svg>`,
		background, accent, text, accent, label,
	)

	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

func recipe(ctx context.Context, productID, materialID uuid.UUID, quantity string) error {
	return db.Table("product_recipes").Insert(ctx, db.Values{
		"product_id":        productID,
		"raw_material_id":   materialID,
		"quantity_required": numeric.MustParse(quantity),
	})
}
