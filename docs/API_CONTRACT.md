# Kontrak API — Keamanan Kasir 2 Lapis

Dokumen ini melengkapi kontrak API Larisa untuk autentikasi terminal POS dan
pengelolaan akun kasir. Semua endpoint berada di bawah `/api/v1`.

## Amplop respons

Setiap respons memakai amplop yang sama:

```json
{ "status": "success", "message": "OK", "data": {} }
```

Kegagalan memakai `status: "error"` dengan `message` dan `error` berisi pesan
yang sama. Kode status mengikuti jenis kegagalan: `401` sesi/PIN/token tidak
sah, `403` role tidak berwenang, `404` record tidak ada pada tenant pemanggil,
`422` validasi, `423` kasir terkunci sementara, `429` rate limit.

## Dua lapis autentikasi

1. **Terminal token** (`X-Terminal-Token` / field `terminal_token`): rahasia
   32-byte hex milik tenant, hanya disimpan sebagai hash SHA-256 di
   `tenants.pos_terminal_token_hash`. Hanya pemilik yang dapat memutar token.
   Token mentah dikembalikan sekali saat rotasi dan tidak pernah disimpan atau
   dicatat di log.
2. **PIN kasir** (6 digit angka): di-hash bcrypt di `users.pin_hash`. Lima
   kegagalan beruntun mengunci kasir selama 15 menit
   (`users.pin_locked_until`). PIN yang benar mereset penghitung kegagalan.

JWT hasil login PIN berdurasi **10 jam** dengan klaim `sub` (user_id), `tid`
(tenant_id), `role: "CASHIER"`, dan `tier` (subscription_tier tenant).

## Endpoint pemilik (`Authorization: Bearer <token owner>`)

### `POST /cashiers/terminal-token/rotate`

Memutar token terminal tenant. Token lama langsung tidak berlaku.

Respons `201`:

```json
{
  "status": "success",
  "message": "Created",
  "data": {
    "terminal_token": "<64 karakter hex>",
    "terminal_url": "https://<host>/pos/terminal?terminal=<token>"
  }
}
```

### `GET /cashiers`

Daftar kasir tenant beserta jumlah transaksi hari ini dan status PIN.

```json
{
  "status": "success",
  "message": "OK",
  "data": {
    "cashiers": [
      {
        "id": "uuid",
        "full_name": "Kasir Andi",
        "cashier_code": "K01",
        "is_active": true,
        "pin_status": "ACTIVE",
        "transactions_today": 12
      }
    ]
  }
}
```

`pin_status` bernilai `ACTIVE` atau `LOCKED`. Field PIN tidak pernah dikirim.

### `POST /cashiers`

Body: `full_name` (wajib, maks 120), `cashier_code` (wajib, 1–16 karakter
`A-Z a-z 0-9 _ -`, unik per tenant), `pin` (wajib, regex `^\d{6}$`).

Respons `201`: satu objek kasir seperti item pada `GET /cashiers`.
`422` bila PIN bukan 6 digit, kode tidak valid, atau kode sudah dipakai.

### `PUT /cashiers/{id}`

Body opsional (kirim hanya yang berubah): `full_name`, `cashier_code`,
`is_active`, `pin`. Mengisi `pin` memvalidasi 6 digit, menghash ulang, dan
mereset `pin_failed_attempts = 0` serta `pin_locked_until = NULL`.

Respons `200`: satu objek kasir. `404` bila kasir bukan milik tenant pemanggil.

### `DELETE /cashiers/{id}`

Menghapus kasir yang belum pernah mencatat transaksi. Kasir yang sudah punya
transaksi hanya dinonaktifkan (`is_active = false`) agar riwayat audit utuh.

```json
{
  "status": "success",
  "message": "OK",
  "data": { "id": "uuid", "deactivated": true }
}
```

## Endpoint publik terminal

### `GET /pos/terminal-info`

Header: `X-Terminal-Token: <token>`. Mengembalikan nama usaha dan kasir aktif
tanpa field sensitif. `401` bila token tidak dikenal.

```json
{
  "status": "success",
  "message": "OK",
  "data": {
    "business_name": "Kopi Senja",
    "cashiers": [
      { "id": "uuid", "full_name": "Kasir Andi", "cashier_code": "K01" }
    ]
  }
}
```

### `POST /auth/cashier-pin`

Body: `terminal_token`, `cashier_id` (UUID), `pin` (6 digit). Dibatasi 10
permintaan per menit per klien (bucket `cashier-pin`).

Respons `200`: amplop sesi seperti login pemilik (`token`, `user`, `tenant`,
`plan`) dengan token berdurasi 10 jam.

Kegagalan:

- `401` token terminal tidak dikenal, kasir bukan milik tenant tersebut, kasir
  nonaktif, atau PIN salah. Pesan tidak membedakan kasus agar tidak membocorkan
  keberadaan akun.
- `423` kasir masih terkunci setelah lima kegagalan; pesan menyebut jam
  berakhirnya kunci.
- `422` `pin` bukan 6 digit atau field wajib kosong.

## Catatan implementasi

- `cashier_id` selalu difilter dengan `tenant_id` dan `role = CASHIER`, sehingga
  ID dari tenant lain menghasilkan `404`/`401` (anti-IDOR).
- Pembanding PIN menjalankan bcrypt dummy ketika kasir tidak ditemukan agar
  waktu respons tidak membocorkan keberadaan akun.
- Order yang dibuat lewat POS mencatat `orders.cashier_id` untuk atribusi dan
  hitungan transaksi harian.