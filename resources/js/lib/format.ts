export function toNumber(value: string | number | null | undefined): number {
    if (value === null || value === undefined) {
        return 0;
    }

    const parsed = typeof value === 'number' ? value : Number(value);

    return Number.isFinite(parsed) ? parsed : 0;
}

export function formatRupiah(value: number): string {
    return `Rp ${Math.round(value).toLocaleString('id-ID')}`;
}

export function formatDecimalRupiah(value: string | number | null | undefined): string {
    return formatRupiah(toNumber(value));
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
