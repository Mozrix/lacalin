// Terminal token storage and the public POS terminal client. These requests
// never carry the owner's bearer token, so a terminal device keeps no owner
// authority after the shop hands it to a cashier.
import { apiMessage, unwrapData } from './api';
import type { ApiResult, Session } from './api';

const terminalKey = 'larisa.terminal_token';

export type TerminalCashier = {
    id: string;
    full_name: string;
    cashier_code: string | null;
};

export type TerminalInfo = {
    business_name: string;
    cashiers: TerminalCashier[];
};

export function storeTerminalToken(token: string): void {
    if (typeof window === 'undefined') {
        return;
    }

    window.localStorage.setItem(terminalKey, token);
}

export function readTerminalToken(): string | null {
    if (typeof window === 'undefined') {
        return null;
    }

    return window.localStorage.getItem(terminalKey);
}

export function clearTerminalToken(): void {
    if (typeof window === 'undefined') {
        return;
    }

    window.localStorage.removeItem(terminalKey);
}

export function terminalUrlFor(token: string): string {
    const origin = typeof window === 'undefined' ? '' : window.location.origin;

    return `${origin}/pos/terminal?terminal=${encodeURIComponent(token)}`;
}

// consumeTokenFromURL moves a token shared through ?terminal= into storage and
// strips it from the address bar so history, Referer, and screenshots keep none.
export function consumeTokenFromURL(): string | null {
    const url = new URL(window.location.href);
    const token = url.searchParams.get('terminal');

    if (token === null || token === '') {
        return null;
    }

    storeTerminalToken(token);
    url.searchParams.delete('terminal');
    window.history.replaceState(window.history.state, '', `${url.pathname}${url.search}${url.hash}`);

    return token;
}

export function fetchTerminalInfo(token: string): Promise<ApiResult<TerminalInfo>> {
    return terminalRequest<TerminalInfo>('/api/v1/pos/terminal-info', 'GET', token);
}

export function signInCashier(token: string, cashierId: string, pin: string): Promise<ApiResult<Session>> {
    return terminalRequest<Session>('/api/v1/auth/cashier-pin', 'POST', token, {
        terminal_token: token,
        cashier_id: cashierId,
        pin,
    });
}

async function terminalRequest<T>(
    path: string,
    method: 'GET' | 'POST',
    token: string,
    body?: unknown,
): Promise<ApiResult<T>> {
    const headers: Record<string, string> = {
        Accept: 'application/json',
        'X-Terminal-Token': token,
    };
    const init: RequestInit = { method, headers, cache: 'no-store', credentials: 'omit' };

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

    if (response.ok) {
        return { ok: true, data: unwrapData<T>(payload) };
    }

    return { ok: false, status: response.status, message: apiMessage(payload) };
}
