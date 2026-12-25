export function toNumber(value: string | number | null | undefined): number {
    if (value === null || value === undefined) {
        return 0;
    }

    const parsed = typeof value === 'number' ? value : Number(value);

    return Number.isFinite(parsed) ? parsed : 0;
}

// formatRupiah renders a money value that may arrive as a JSON decimal string,
// a number, or null. It never prints NaN: unparseable money renders as a dash.
export function formatRupiah(value: string | number | null | undefined): string {
    if (value === null || value === undefined || (typeof value === 'string' && value.trim() === '')) {
        return '—';
    }

    const amount = typeof value === 'number' ? value : Number(value);

    if (!Number.isFinite(amount)) {
        return '—';
    }

    return `Rp ${Math.round(amount).toLocaleString('id-ID')}`;
}

export function formatDecimalRupiah(value: string | number | null | undefined): string {
    return formatRupiah(value);
}

export function formatPercent(value: string | number | null | undefined): string {
    const number = toNumber(value);
    const text = Number.isInteger(number) ? String(number) : number.toFixed(2).replace('.', ',');

    return `${text}%`;
}

export function parsePercent(value: string): number {
    return Number(value.replace(/[^0-9.,]/g, '').replace(',', '.')) || 0;
}

export function parseDigits(value: string): number {
    return Number(value.replace(/\D/g, '')) || 0;
}

export function formatClock(iso: string): string {
    const date = new Date(iso);

    if (Number.isNaN(date.getTime())) {
        return '--:--';
    }

    return date.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
}

export function formatDay(iso: string): string {
    const date = new Date(`${iso}T00:00:00`);

    if (Number.isNaN(date.getTime())) {
        return iso;
    }

    return date.toLocaleDateString('id-ID', { weekday: 'short' });
}

export function formatDate(iso: string): string {
    const date = new Date(iso);

    if (Number.isNaN(date.getTime())) {
        return iso;
    }

    return date.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });
}

// formatDateTime renders a timestamp as the console's audit tables show it:
// date and 24-hour time, so two sign-ins a minute apart read differently.
export function formatDateTime(iso: string): string {
    const date = new Date(iso);

    if (Number.isNaN(date.getTime())) {
        return iso;
    }

    return date.toLocaleString('id-ID', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

const channelLabels: Record<string, string> = {
    DINE_IN: 'Dine-in',
    TAKEAWAY: 'Takeaway',
    GOFOOD: 'GoFood',
    GRABFOOD: 'GrabFood',
    SHOPEEFOOD: 'ShopeeFood',
};

export function channelLabel(channel: string): string {
    return channelLabels[channel] ?? channel;
}
