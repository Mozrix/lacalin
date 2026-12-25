// Shared prop and payload types. The JSON API and the Inertia pages send the
// same shapes, so both read them from here.

export interface AuthUser {
    id: string;
    tenant_id: string;
    full_name: string;
    email: string | null;
    role: 'OWNER' | 'CASHIER' | 'SUPER_ADMIN';
    is_active: boolean;
    created_at: string;
}

export interface Tenant {
    id: string;
    business_name: string;
    subscription_tier: string;
    trial_ends_at: string;
    subscription_expires_at: string | null;
    pb1_tax_pct: string;
    pph_final_pct: string;
    gofood_commission_pct: string;
    grabfood_commission_pct: string;
    shopeefood_commission_pct: string;
    created_at: string;
}

export interface Plan {
    tier: string;
    role: string;
    label: string;
    is_trial: boolean;
    active: boolean;
    trial_ends_at: string;
    days_left: number;
    account_age_days: number;
    pos: boolean;
    manage_products: boolean;
    manage_stock: boolean;
    view_finance: boolean;
    settings: boolean;
    ojol_sync: boolean;
    device_pairing: boolean;
}

export interface Account {
    user: AuthUser;
    tenant: Tenant;
    plan: Plan;
}

// PageProps is what every Inertia page receives on top of its own props.
export interface PageProps extends Record<string, unknown> {
    name: string;
    status: string | null;
    auth?: Account | null;
}

export interface ProductStock {
    id: string;
    category: string;
    name: string;
    image_url: string | null;
    selling_price: string;
    hpp_amount: string;
    is_active: boolean;
    created_at: string;
    available_stock: number | null;
}

export interface RecipeLine {
    product_id: string;
    raw_material_id: string;
    quantity_required: string;
}

export interface RawMaterial {
    id: string;
    tenant_id: string;
    name: string;
    sku: string | null;
    category: string;
    base_unit: 'gram' | 'ml' | 'pcs';
    current_stock: string;
    min_stock_alert: string;
    updated_at: string;
}

export type PaymentMethod = 'CASH' | 'QRIS' | 'DEBIT' | 'TRANSFER' | 'OTHER';

export type AdjustmentKind = 'IN' | 'DAMAGE' | 'OPNAME';

export type RestockUrgency = 'LOW' | 'NORMAL' | 'HIGH' | 'URGENT';

export type RestockStatus = 'PENDING' | 'FULFILLED' | 'REJECTED';

export interface CashierMaterial {
    id: string;
    name: string;
    sku: string | null;
    category: string;
    unit: 'gram' | 'ml' | 'pcs';
    current_stock: string;
    min_stock: string;
    pending_restock_status: RestockStatus | null;
}

export interface WarehouseSummary {
    total_items: number;
    low_stock: number;
    out_of_stock: number;
}

export interface RestockRequestRow {
    id: string;
    raw_material_id: string;
    material_name: string;
    requested_by_name: string | null;
    requested_qty: string;
    unit: 'gram' | 'ml' | 'pcs';
    urgency: RestockUrgency;
    note: string | null;
    status: RestockStatus;
    created_at: string;
}

export interface CashierTransactionItem {
    name: string;
    quantity: number;
    unit_price: string;
}

export interface CashierTransaction {
    id: string;
    order_number: string;
    channel: string;
    service_identifier: string | null;
    status: 'COMPLETED' | 'CANCELLED' | 'NEEDS_MAPPING';
    payment_method: PaymentMethod;
    gross_amount: string;
    tax_amount: string;
    total_amount: string;
    cash_received: string | null;
    ordered_at: string;
    items: CashierTransactionItem[];
}

export interface ShiftSummary {
    total_count: number;
    cancelled_count: number;
    cash_total: string;
    non_cash_total: string;
    started_at: string | null;
}

export interface Order {
    id: string;
    order_number: string;
    channel: string;
    external_order_id: string | null;
    service_identifier: string | null;
    status: string;
    gross_amount: string;
    tax_amount: string;
    platform_commission: string;
    promo_subsidy: string;
    net_payout: string;
    ordered_at: string;
}

export interface OrderItem {
    id: string;
    order_id: string;
    product_id: string;
    quantity: number;
    unit_price_snapshot: string;
    unit_hpp_snapshot: string;
}

export interface OrderFilters {
    channel: string;
    status: string;
    q: string;
}

export interface FinanceChannel {
    channel: string;
    orders: number;
    gross_sales: string;
    net_payout: string;
    platform_commission: string;
    promo_subsidy: string;
    cogs: string;
    pph_final: string;
    net_profit: string;
}

export interface FinanceSummary {
    order_count: number;
    gross_sales: string;
    net_payout: string;
    platform_commission: string;
    promo_subsidy: string;
    cogs: string;
    pph_final: string;
    net_profit: string;
}

export interface FinanceDaily {
    date: string;
    gross_sales: string;
    net_payout: string;
    cogs: string;
    net_profit: string;
}

export interface FinanceReport {
    from: string;
    to: string;
    summary: FinanceSummary;
    channels: FinanceChannel[];
    daily: FinanceDaily[];
}

export interface Cashier {
    id: string;
    full_name: string;
    cashier_code: string | null;
    is_active: boolean;
    pin_status: 'ACTIVE' | 'LOCKED';
    transactions_today: number;
}

export interface DevicePairing {
    id: string;
    tenant_id: string;
    device_name: string;
    pairing_code: string;
    is_revoked: boolean;
    last_seen_at: string | null;
    expires_at: string;
}

export interface TerminalToken {
    terminal_token: string;
    terminal_url: string;
}

export type TerminalCashier = {
    id: string;
    full_name: string;
    cashier_code: string | null;
};

export type TerminalInfo = {
    business_name: string;
    cashiers: TerminalCashier[];
};

export type ReceiptLine = {
    product_id: string;
    quantity: number;
    unit_price_snapshot: string;
};

export type Receipt = {
    order: Order;
    items: ReceiptLine[];
};

export type PairingToken = {
    device_name: string;
    token: string;
};

// QRIS payment types. The listener token is only ever sent to the browser once,
// right after it is minted, so the settings page must show it immediately.
export type PaymentIntentStatus = 'PENDING' | 'PAID' | 'EXPIRED';

export type PaymentIntentType = 'POS' | 'SUBSCRIPTION';

export type PaymentIntent = {
    id: string;
    tenant_id: string | null;
    type: PaymentIntentType;
    base_amount: string;
    unique_code: number;
    final_amount: string;
    dynamic_qris_string: string | null;
    status: PaymentIntentStatus;
    verified_by: 'WEBHOOK' | 'MANUAL' | null;
    expires_at: string;
    paid_at: string | null;
    created_at: string;
};

export type POSPaymentStatus = {
    intent: PaymentIntent | null;
    static_qris_string: string | null;
    merchant_name: string | null;
    auto_verify: boolean;
    configured: boolean;
    receipt: { order: Order; items: OrderItem[] } | null;
    // order is the draft behind a still pending charge, so the panel can show
    // what the buyer is paying for without a second request.
    order: Order | null;
};

export type QRISPaymentConfig = {
    configured: boolean;
    merchant_name?: string | null;
    has_listener: boolean;
    is_auto_verify_enabled: boolean;
    updated_at?: string;
    listener_token?: string;
};

export type BillingInvoice = {
    intent: PaymentIntent;
    plan: SubscriptionTier;
    price: string;
    merchant: string;
    dynamic_qris: string;
};

// Flash is what a redirect may carry; Inertia types its values as unknown, so
// each page narrows the field it reads.
export type Flash = {
    success?: unknown;
    error?: unknown;
    receipt?: unknown;
    terminal_token?: unknown;
    pairing_token?: unknown;
    listener_token?: unknown;
};

// Super admin console types. Tenant payloads deliberately carry no hashes or
// secrets: the server chooses these columns for the console.
export type SubscriptionTier = 'FREE' | 'PRO' | 'PREMIUM';

export type TenantStatus = 'ACTIVE' | 'SUSPENDED';

export interface AdminTenant {
    id: string;
    business_name: string;
    owner_name: string | null;
    subscription_tier: SubscriptionTier;
    status: TenantStatus;
    trial_ends_at: string;
    subscription_expires_at: string | null;
    created_at: string;
}

export interface AdminTenantFilters {
    q: string;
    tier: string;
    status: string;
}

export interface TierCounts {
    pro: number;
    premium: number;
    free: number;
}

export interface MonthlyGrowth {
    month: string;
    pro: number;
    premium: number;
}

export interface AdminDashboard {
    total_tenants: number;
    active_tenants: number;
    tier_counts: TierCounts;
    mrr: number;
    trial_tenants: number;
    trial_ending_soon: number;
    suspended_tenants: number;
    follow_ups: AdminTenant[];
    monthly_growth: MonthlyGrowth[];
    recent_tenants: AdminTenant[];
}

// AdminSession is one recorded sign-in as the console lists it. The default list
// holds only the sessions that still work: revoked_at null and expires_at ahead.
export interface AdminSession {
    id: string;
    user_id: string;
    user_name: string | null;
    user_email: string | null;
    role: 'SUPER_ADMIN' | 'OWNER' | 'CASHIER';
    tenant_id: string | null;
    tenant_name: string | null;
    ip_address: string | null;
    user_agent: string | null;
    last_active_at: string;
    expires_at: string;
    revoked_at: string | null;
    created_at: string;
}

export interface AdminSessionFilters {
    active: string;
    role: string;
    q: string;
}

export type SecurityEventType = 'LOGIN_FAILED' | 'PIN_LOCKOUT' | 'RATE_LIMITED' | 'SQLI_SUSPECT';

// AdminSecurityLog is one audit row: a failed sign-in, a PIN lockout, a
// throttled client, or an SQL-injection probe.
export interface AdminSecurityLog {
    id: string;
    event_type: SecurityEventType;
    ip_address: string | null;
    identifier: string | null;
    path: string | null;
    user_agent: string | null;
    detail: string | null;
    created_at: string;
}

// SuspiciousIP is one source that kept failing inside the recent window.
export interface SuspiciousIP {
    ip_address: string;
    failures: number;
    last_seen_at: string;
}

export interface AdminSecurityLogFilters {
    ip: string;
    type: string;
    since: string;
    limit: number;
}

// AdminSecurityLogPage is the audit endpoint's payload: the filtered rows, the
// per-IP failure counts, and how many events the flood cap absorbed.
export interface AdminSecurityLogPage {
    logs: AdminSecurityLog[];
    suspicious: SuspiciousIP[];
    suspicious_window: string;
    flood_dropped: number;
}

