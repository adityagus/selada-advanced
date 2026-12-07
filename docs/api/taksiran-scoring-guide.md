# Dokumentasi API: Cek Taksiran, Skoring Multi-Kategori & Evaluasi Management

Dokumen ini merupakan panduan integrasi dan referensi API untuk fitur **Cek Taksiran & Skoring Barang** lintas kategori serta modul **Evaluasi Skoring di Management** pada sistem **Selada Advanced**.

- **Spesifikasi OpenAPI 3.1:** [taksiran-scoring-openapi.yaml](./taksiran-scoring-openapi.yaml)
- **Backend Source:** `backend/handlers/taksiran.go`, `backend/routes/routes.go`
- **Frontend Reference:** `frontend/app/features/appraisal/components/AppraisalElektronikForm.vue`

---

## 1. Autentikasi & Keamanan

Semua endpoint di bawah `/api/taksiran/*` dan `/api/management/*` dilindungi oleh `AuthMiddleware` (`backend/middleware/auth.go`).

- **Skema:** Bearer Token (`HMAC-SHA256` signed payload: `base64url(claims).base64url(signature)`).
- **Claims penting:** `username`, `cabang`, `nm_jabatan` (digunakan untuk verifikasi akses Management / IT SPV / Admin).

```bash
# Contoh header autentikasi
Authorization: Bearer <token_dari_post_api_login>
```

---

## 2. Alur Cek Taksiran & Skoring Multi-Kategori

### A. Kategori Jenis Barang yang Didukung
| Kategori Utama | Contoh Jenis Barang (`kd_jenis_barang`) | Sumber Master & Matriks Skoring |
| :--- | :--- | :--- |
| **Elektronik** | Smartphone, Laptop, Televisi, Kamera, Tablet, Konsol | `product.collateral_items` (`product_id = 2`) & `product.collateral_scoring_sections` |
| **Emas / Logam Mulia** | Antam, Non-Antam, Perhiasan | `/api/taksiran/barang-emas`, `/api/taksiran/gold-stle` |
| **Kategori Lain (Ekstensibel)** | Kendaraan / Jam Tangan / Alat Berat | Menggunakan kontrak terpadu `POST /api/taksiran/scoring/calculate` |

### B. Formula Perhitungan Skoring (Elektronik)
Berdasarkan implementasi saat ini (`AppraisalElektronikForm.vue`):

1. **Pengecekan Seksi `reject`:**
   Jika ada opsi dengan `is_reject = true` terpilih, hasil langsung menjadi **`REJECT`** (`max_loan = 0`).
2. **Akumulasi Seksi `positif` & `negatif`:**
   - Jika kategori memiliki seksi `positif`:
     $$\text{Final Score} = \max(0, \sum \text{Skor Positif} - \sum \text{Skor Negatif})$$
   - Jika kategori hanya memiliki seksi `negatif`:
     $$\text{Final Score} = \max(0, 100 - \sum \text{Skor Negatif})$$
3. **Pemetaan Grade & Multiplier Pinjaman:**

| Rentang Skor | Grade | Multiplier (`LTV`) | Keterangan |
| :--- | :---: | :---: | :--- |
| `< 60` atau `is_reject` | `REJECT` | `0.00` | Tidak memenuhi standar kelayakan gadai |
| `60 - 69` | `D` | `0.75` | Layak dengan penyesuaian tinggi |
| `70 - 79` | `C` | `0.80` | Layak kondisi cukup |
| `80 - 89` | `B` | `0.85` | Layak kondisi baik |
| `>= 90` | `A` | `0.90` | Kondisi sangat baik / prima |

4. **Nilai Pinjaman Maksimal & Rekomendasi:**
   $$\text{Max Loan} = \text{round}\left(\text{HPS} \times \frac{\text{Final Score}}{100} \times \text{Multiplier}\right)$$
   $$\text{Requested Loan} = \text{round}(\text{Max Loan} \times 0.95)$$

---

## 3. Contoh Penggunaan API (cURL & JavaScript)

### 3.1 Mengambil Kategori Jenis Barang & Matriks Skoringnya

```bash
# 1. Ambil daftar kategori jenis barang
curl -X GET "http://localhost:3000/api/taksiran/jenis-barang" \
  -H "Authorization: Bearer $TOKEN"

# 2. Ambil matriks skoring untuk kategori Smartphone (collateral_id = 1)
curl -X GET "http://localhost:3000/api/taksiran/electronic-scoring?collateral_id=1" \
  -H "Authorization: Bearer $TOKEN"
```

### 3.2 Evaluasi Skoring di Management

Endpoint khusus **Management / IT SPV / Admin** untuk memantau akurasi skoring sales, melihat deviasi per kategori barang, dan melakukan *override* / kalibrasi:

```bash
# 1. Ambil ringkasan KPI skoring lintas kategori
curl -X GET "http://localhost:3000/api/management/scoring/summary?start_date=2026-11-01&end_date=2026-11-25" \
  -H "Authorization: Bearer $TOKEN"

# 2. Submit review / koreksi skor oleh Management
curl -X POST "http://localhost:3000/api/management/scoring/evaluations/452/review" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "decision": "adjusted",
    "evaluated_score": 78,
    "evaluated_grade": "C",
    "reason_code": "PHYSICAL_CONDITION_MISMATCH",
    "notes": "Baret halus pada frame tidak dicatat sales; skor disesuaikan dari 88 (B) ke 78 (C)."
  }'
```

---

## 4. Penanganan Error Umum

| HTTP Status | Penyebab Umum | Solusi |
| :---: | :--- | :--- |
| `401 Unauthorized` | Token tidak dikirim, kedaluwarsa, atau signature HMAC tidak cocok. | Lakukan `POST /api/login` ulang dan perbarui header `Authorization`. |
| `403 Forbidden` | User non-management mencoba mengakses endpoint `/api/management/scoring/*`. | Pastikan akun memiliki jabatan `IT SPV`, `ADMIN`, atau `MANAGEMENT`. |
| `503 Service Unavailable` | Koneksi `DBPostgres` (`sam_live`) atau `DBSelada` belum aktif. | Periksa konfigurasi `.env` database dan status service PostgreSQL. |
