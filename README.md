# PetaBisnis

Direktori bisnis (hotel, cafe, resto, wisata, belanja) hasil scraping **Google Maps**, dengan
landing page profesional + filter kategori/provinsi/kota, dan worker scraper terpisah berbasis
**Go + chromedp**.

- **Web**: Laravel 12 (PHP 8.4, Postgres) + React/TypeScript island di Blade (Vite + Tailwind v4, font Plus Jakarta Sans).
- **Scraper**: worker Go (`scraper/`) yang mem-polling tabel `scrape_runs`, men-scrape Google Maps,
  dan meng-upsert hasil ke tabel `places`. Web dan worker berbagi DB Postgres yang sama.

## Arsitektur singkat

```
Browser ──> Laravel (landing + /api/places JSON)        Postgres (places, scrape_runs,
   │                                                       provinces, cities, users)
   └─ "Tambah Data" ──> INSERT scrape_runs(queued) ──┐         ▲
                                                     │         │ upsert
                          Go worker (chromedp) ──────┴─ poll ──┘
```

- Data wilayah (34 provinsi / 514 kota) diseed dari dataset OSS `emsifa/api-wilayah-indonesia`.
- **Dedup**: kombinasi (provinsi + kota + kategori) yang sudah pernah di-scrape tidak bisa di-scrape
  ulang, **kecuali** login **Superadmin** (jalankan ulang sebagai *refresh*).
- Klik kartu data → popup detail + tombol **Buka di Google Maps**.

## Scraper — konfigurasi (via env di `mapscraper.service`)

| Env | Default | Keterangan |
|-----|---------|-----------|
| `DB_HOST/PORT/USER/PASS/NAME` | — | koneksi Postgres bersama |
| `SCRAPER_MAX_RESULTS` | `60` | maksimum tempat per run |
| `SCRAPER_PROXY` | _(kosong)_ | proxy untuk volume besar, mis. `http://user:pass@host:port` atau `socks5://host:port` |

### Akurasi ekstraksi (anti-rapuh)

Ekstraksi detail tempat **mem-parse embedded JSON Google Maps** (`window.APP_INITIALIZATION_STATE`)
lewat path index null-safe — bukan mengandalkan class CSS yang sering berubah. Selektor CSS + koordinat
dari URL dipakai sebagai **fallback** bila suatu field tidak ada di JSON. Hasil: nama, rating, jumlah
review, alamat, telepon, website, kategori, koordinat lat/long, dan foto.

Email/WhatsApp di-*enrich* dengan meng-crawl website resmi tempat tersebut (regex + goquery).

### Menambah kategori

Ubah di empat tempat (enum konsisten):
1. `app/Models/Place.php` → `CATEGORIES`
2. `app/Http/Controllers/ScrapeController.php` → rule `category` (`in:...`)
3. `resources/views/scrape.blade.php` → `<option>`
4. `resources/js/places-app.tsx` → `CATS` (+ `CAT_COLOR`)
5. `scraper/main.go` → map `catWord` (kata kunci query Google Maps untuk kategori itu)

Kategori saat ini: `hotel`, `cafe`, `resto`, `wisata`, `belanja`.

## Build & deploy

```bash
# Web assets
npm ci && npm run build

# Worker Go
cd scraper && go build -o mapscraper .

# Service (systemd): unit ada di mapscraper.service
sudo systemctl restart mapscraper
```

Dijalankan di belakang nginx pada sub-path `/peta-bisnis` (TLS diterminasi di front proxy;
`ASSET_URL`/`APP_URL` https, `URL::forceScheme('https')` di `AppServiceProvider`).
