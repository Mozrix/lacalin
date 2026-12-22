// Terminal token storage and the public POS terminal client. These requests
// carry the shop's terminal token instead of the owner's session, so a terminal
// device keeps no owner authority after the shop hands it to a cashier.
import type { TerminalInfo } from './types';

const terminalKey = 'larisa.terminal_token';

export type TerminalResult<T> = { ok: true; data: T } | { ok: false; status?: number; message: string };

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

// consumeTokenFromURL moves a token shared through ?terminal= into storage and
// strips it from the address bar so history, Referer, and screenshots keep none.
export function consumeTokenFromURL(): string | null {
    if (typeof window === 'undefined') {
        return null;
    }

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

export function fetchTerminalInfo(token: string): Promise<TerminalResult<TerminalInfo>> {
    return terminalRequest<TerminalInfo>('/api/v1/pos/terminal-info', token);
}

async function terminalRequest<T>(path: string, token: string): Promise<TerminalResult<T>> {
    const init: RequestInit = {
        method: 'GET',
        headers: { Accept: 'application/json', 'X-Terminal-Token': token },
        cache: 'no-store',
        credentials: 'omit',
    };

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

// unwrapData reads the shared API envelope ({"status","message","data"}) and
// falls back to the raw payload for endpoints that return a bare value.
export function unwrapData<T>(payload: unknown): T {
    if (payload !== null && typeof payload === 'object' && 'status' in payload && 'data' in payload) {
        return (payload as { data: T }).data;
    }

    return payload as T;
}

// apiMessage reads a failed envelope's message without exposing internals.
export function apiMessage(payload: unknown): string {
    if (payload !== null && typeof payload === 'object' && 'message' in payload) {
        const message = (payload as { message?: unknown }).message;

        if (typeof message === 'string' && message !== '') {
            return message;
        }
    }

    return 'Terjadi kesalahan. Silakan coba lagi.';
}
