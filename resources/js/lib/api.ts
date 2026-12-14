export interface AuthUser {
    id: string;
    tenant_id: string;
    full_name: string;
    email: string;
    role: string;
    is_active: boolean;
    created_at: string;
}

export interface Tenant {
    id: string;
    business_name: string;
    subscription_tier: string;
    trial_ends_at: string;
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

export interface Session {
    token: string;
    user: AuthUser;
    tenant: Tenant;
    plan: Plan;
}

export interface MeResponse {
    user: AuthUser;
    tenant: Tenant;
    plan: Plan;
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

export interface FinanceReport {
    from: string;
    to: string;
    summary: {
        order_count: number;
        gross_sales: string;
        net_payout: string;
        platform_commission: string;
        promo_subsidy: string;
        cogs: string;
        pph_final: string;
        net_profit: string;
    };
    channels: FinanceChannel[];
    daily: { date: string; gross_sales: string; net_payout: string; cogs: string; net_profit: string }[];
}

export interface RawMaterial {
    id: string;
    tenant_id: string;
    name: string;
    base_unit: string;
    current_stock: string;
    min_stock_alert: string;
    updated_at: string;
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

export type PINStatus = 'ACTIVE' | 'LOCKED';

export interface Cashier {
    id: string;
    full_name: string;
    cashier_code: string | null;
    is_active: boolean;
    pin_status: PINStatus;
    transactions_today: number;
}

export interface TerminalToken {
    terminal_token: string;
    terminal_url: string;
}

export type ApiResult<T> = { ok: true; data: T } | { ok: false; status?: number; message: string };

const sessionKey = 'larisa.session';

export function storeSession(session: Session): void {
    window.localStorage.setItem(sessionKey, JSON.stringify(session));
}

export function currentSession(): Session | null {
    const raw = window.localStorage.getItem(sessionKey);

    if (raw === null) {
        return null;
    }

    try {
        return JSON.parse(raw) as Session;
    } catch {
        return null;
    }
}

export function sessionToken(): string | null {
    return currentSession()?.token ?? null;
}

export function currentPlan(): Plan | null {
    return currentSession()?.plan ?? null;
}

export function clearSession(): void {
    window.localStorage.removeItem(sessionKey);
}

export function isAuthenticated(): boolean {
    return sessionToken() !== null;
}

// refreshSession re-reads the resolved plan from the server, so an expired
// trial downgrades the UI without a re-login.
export async function refreshSession(): Promise<Session | null> {
    const current = currentSession();

    if (current === null) {
        return null;
    }

    const result = await apiGet<MeResponse>('/api/v1/me');

    if (!result.ok) {
        return current;
    }

    const next: Session = {
        token: current.token,
        user: result.data.user,
        tenant: result.data.tenant,
        plan: result.data.plan,
    };
    storeSession(next);

    return next;
}

export function formValue(form: FormData, name: string): string {
    const value = form.get(name);

    return typeof value === 'string' ? value : '';
}

type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

async function request<T>(method: Method, path: string, body?: unknown): Promise<ApiResult<T>> {
    const headers: Record<string, string> = { Accept: 'application/json' };
    const token = sessionToken();

    if (token !== null) {
        headers.Authorization = `Bearer ${token}`;
    }

    const init: RequestInit = { method, headers };

    if (body !== undefined) {
        headers['Content-Type'] = 'application/json';
        init.body = JSON.stringify(body);
    }

    let response: Response;

    try {
        response = await fetch(path, init);
    } catch {
        return { ok: false, message: 'Tidak dapat menghubungi server. Periksa koneksi Anda.' };
    }

    const payload: unknown = await response.json().catch(() => null);

    if (response.status === 401) {
        clearSession();
        notify('larisa:unauthorized');

        return { ok: false, status: 401, message: 'Sesi berakhir. Silakan masuk kembali.' };
    }

    if (response.status === 403) {
        const message = messageFrom(payload);
        notify('larisa:forbidden', message);

        return { ok: false, status: 403, message };
    }

    if (response.ok) {
        return { ok: true, data: unwrap<T>(payload) };
    }

    return { ok: false, status: response.status, message: messageFrom(payload) };
}

// unwrap reads the shared API envelope ({"status","message","data"}) and falls
// back to the raw payload for endpoints that still return a bare value.
function unwrap<T>(payload: unknown): T {
    if (payload !== null && typeof payload === 'object' && 'status' in payload && 'data' in payload) {
        return (payload as { data: T }).data;
    }

    return payload as T;
}

function notify(name: string, detail?: string): void {
    if (typeof window === 'undefined') {
        return;
    }

    window.dispatchEvent(new CustomEvent(name, { detail }));
}

export const apiGet = <T>(path: string): Promise<ApiResult<T>> => request<T>('GET', path);
export const apiPost = <T>(path: string, body: unknown): Promise<ApiResult<T>> => request<T>('POST', path, body);
export const apiPut = <T>(path: string, body: unknown): Promise<ApiResult<T>> => request<T>('PUT', path, body);
export const apiDelete = <T>(path: string): Promise<ApiResult<T>> => request<T>('DELETE', path);

export const postJson = apiPost;

// unwrapData lets a caller outside this module read the shared envelope, such as
// the terminal client that never sends the owner's bearer token.
export function unwrapData<T>(payload: unknown): T {
    return unwrap<T>(payload);
}

// apiMessage reads the message of a failed envelope without exposing internals.
export function apiMessage(payload: unknown): string {
    return messageFrom(payload);
}

function messageFrom(payload: unknown): string {
    if (payload && typeof payload === 'object' && 'message' in payload) {
        const message = (payload as { message?: unknown }).message;

        if (typeof message === 'string' && message !== '') {
            return message;
        }
    }

    return 'Terjadi kesalahan. Silakan coba lagi.';
}
