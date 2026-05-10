# OCR SaaS — Backend (Go + Tesseract)

**Stack:** Go 1.22 · Gin · Gosseract (Tesseract) · GORM · MySQL 8

## Cara Menjalankan

1. Salin env:
   ```bash
   cp .env.example .env
   # Edit DB_PASSWORD dan SECRET_KEY
   ```

2. Build & jalankan:
   ```bash
   docker compose up -d --build
   ```

3. Cek status:
   ```bash
   curl http://localhost:8000/health
   # → {"status":"ok"}
   ```

4. Scan gambar:
   ```bash
   curl -X POST http://localhost:8000/ocr/scan -F "file=@gambar.jpg"
   ```

## Endpoint

| Method | Path           | Deskripsi                    |
|--------|----------------|------------------------------|
| GET    | /health        | Health check                 |
| POST   | /ocr/scan      | Scan gambar → teks           |
| GET    | /ocr/history   | Riwayat scan (skip/limit)    |

## Catatan Bahasa OCR

Format `OCR_LANGUAGES` menggunakan kode Tesseract, dipisah `+`:
- `ind` = Bahasa Indonesia
- `eng` = Inggris
- Contoh: `OCR_LANGUAGES=ind+eng`
