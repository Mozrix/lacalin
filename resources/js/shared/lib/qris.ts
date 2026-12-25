import jsQR from 'jsqr';
import QRCode from 'qrcode';

// qrisImage renders a QRIS payload as a data URL the POS and billing screens can
// drop into an <img>. A margin keeps scanners happy, and the quiet zone uses
// the surface colour so the QR stays legible on the dark terminal theme.
export function qrisImage(payload: string): Promise<string> {
    return QRCode.toDataURL(payload, {
        errorCorrectionLevel: 'M',
        margin: 2,
        width: 320,
        color: { dark: '#000000', light: '#ffffff' },
    });
}

// decodeQRISFile reads a photo or screenshot of the owner's printed QRIS sticker
// and returns the payload string printed inside the QR. The image is drawn onto
// a canvas at its natural size, so a sharp sticker photo decodes even when the
// QR fills most of the frame.
export async function decodeQRISFile(file: File): Promise<string> {
    const bitmap = await createImageBitmap(file);

    try {
        const canvas = document.createElement('canvas');
        canvas.width = bitmap.width;
        canvas.height = bitmap.height;

        const context = canvas.getContext('2d', { willReadFrequently: true });
        if (context === null) {
            throw new Error('Browser ini tidak mendukung pembacaan gambar.');
        }

        context.drawImage(bitmap, 0, 0);

        const { data, width, height } = context.getImageData(0, 0, bitmap.width, bitmap.height);
        const decoded = jsQR(data, width, height);

        if (decoded === null || decoded.data.trim() === '') {
            throw new Error('QR tidak terbaca. Coba foto yang lebih jelas atau isi manual.');
        }

        return decoded.data.trim();
    } finally {
        bitmap.close();
    }
}

// readFileText reads a plain-text QRIS payload the owner exported or pasted in.
export function readFileText(file: File): Promise<string> {
    return file.text();
}
