// Product images are stored as inline data URIs. When a product has no image,
// we render a deterministic pastel placeholder so the catalog and POS always
// show a picture instead of an empty box.

type Palette = {
    accent: string;
    background: string;
    text: string;
};

const palettes: Palette[] = [
    { accent: '#7A4E2D', background: '#E7C9A6', text: '#FFF6E9' },
    { accent: '#5C8A3C', background: '#DCEBC8', text: '#FFFFFF' },
    { accent: '#A9744F', background: '#F1E0CC', text: '#FFFFFF' },
    { accent: '#B4532A', background: '#F6D9C6', text: '#FFF6E9' },
    { accent: '#3F6D8C', background: '#D4E6F1', text: '#FFFFFF' },
];

function paletteFor(seed: string): Palette {
    let hash = 0;

    for (let index = 0; index < seed.length; index += 1) {
        hash = (hash * 31 + seed.charCodeAt(index)) % 100_000;
    }

    return palettes[hash % palettes.length];
}

function escapeXml(value: string): string {
    return value.replace(/[<>&'"]/g, (char) => {
        switch (char) {
            case '<':
                return '&lt;';
            case '>':
                return '&gt;';
            case '&':
                return '&amp;';
            case "'":
                return '&apos;';
            default:
                return '&quot;';
        }
    });
}

export function productImage(imageUrl: string | null | undefined, name: string): string {
    if (typeof imageUrl === 'string' && imageUrl.trim() !== '') {
        return imageUrl;
    }

    const palette = paletteFor(name);
    const initial = escapeXml((name.trim().charAt(0) || 'L').toUpperCase());
    const svg =
        `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">` +
        `<rect width="240" height="240" rx="20" fill="${palette.background}"/>` +
        `<circle cx="120" cy="104" r="56" fill="${palette.accent}"/>` +
        `<text x="120" y="124" font-family="Arial, Helvetica, sans-serif" font-size="60" font-weight="700" ` +
        `fill="${palette.text}" text-anchor="middle">${initial}</text>` +
        `<rect x="84" y="176" width="72" height="10" rx="5" fill="${palette.accent}" opacity="0.5"/>` +
        `</svg>`;

    return `data:image/svg+xml,${encodeURIComponent(svg)}`;
}
