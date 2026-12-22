package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addSKUAndCategoryToRawMaterials gives every ingredient a short warehouse code
// and a display category, so the cashier's stock list can show both without
// exposing any purchase price.
func addSKUAndCategoryToRawMaterials(ctx context.Context) error {
	if err := schema.Alter(ctx, "raw_materials", func(table *schema.Blueprint) {
		table.String("sku").Length(32).Nullable()
		table.String("category").Length(60).Default("Umum")
		table.Unique("tenant_id", "sku")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `update raw_materials rm set sku = sub.code
from (
	select id,
	       'BHN-' || lpad(row_number() over (partition by tenant_id order by name, id)::text, 3, '0') as code
	from raw_materials
) sub
where rm.id = sub.id and rm.sku is null`); err != nil {
		return err
	}

	return schema.Alter(ctx, "raw_materials", func(table *schema.Blueprint) {
		table.String("sku").Length(32).Change()
	})
}
