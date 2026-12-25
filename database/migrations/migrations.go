package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_tenants_table", Run: createTenantsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000010_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000020_create_device_pairings_table", Run: createDevicePairingsTable},
	{Name: "0001_01_01_000030_create_raw_materials_table", Run: createRawMaterialsTable},
	{Name: "0001_01_01_000040_create_products_table", Run: createProductsTable},
	{Name: "0001_01_01_000050_create_product_recipes_table", Run: createProductRecipesTable},
	{Name: "0001_01_01_000060_create_orders_table", Run: createOrdersTable},
	{Name: "0001_01_01_000070_create_order_items_table", Run: createOrderItemsTable},
	{Name: "0001_01_01_000080_create_stock_movements_table", Run: createStockMovementsTable},
	{Name: "0001_01_01_000090_create_external_product_mappings_table", Run: createExternalProductMappingsTable},
	{Name: "0001_01_01_000100_create_raw_notification_logs_table", Run: createRawNotificationLogsTable},
	{Name: "0001_01_01_000110_add_cashier_terminal_auth", Run: addCashierTerminalAuth},
	{Name: "0001_01_01_000120_session_user_id_uuid", Run: sessionUserIDUUID},
	{Name: "0001_01_01_000130_add_sku_and_category_to_raw_materials", Run: addSKUAndCategoryToRawMaterials},
	{Name: "0001_01_01_000140_create_restock_requests_table", Run: createRestockRequestsTable},
	{Name: "0001_01_01_000150_add_damage_stock_movement_type", Run: addDamageStockMovementType},
	{Name: "0001_01_01_000160_add_payment_method_to_orders", Run: addPaymentMethodToOrders},
	{Name: "0001_01_01_000170_add_remember_token_to_users", Run: addRememberTokenToUsers},
	{Name: "0001_01_01_000180_add_is_active_to_tenants", Run: addIsActiveToTenants},
	{Name: "0001_01_01_000190_create_tenant_payment_configs_table", Run: createTenantPaymentConfigsTable},
	{Name: "0001_01_01_000200_create_payment_intents_table", Run: createPaymentIntentsTable},
	{Name: "0001_01_01_000210_create_payment_notifications_table", Run: createPaymentNotificationsTable},
	{Name: "0001_01_01_000220_create_user_sessions_table", Run: createUserSessionsTable},
	{Name: "0001_01_01_000230_create_security_logs_table", Run: createSecurityLogsTable},
	{Name: "0001_01_01_000240_add_pending_payment_order_status", Run: addPendingPaymentOrderStatus},
	{Name: "0001_01_01_000250_add_unique_active_intent_amount", Run: addUniqueActiveIntentAmount},
}
