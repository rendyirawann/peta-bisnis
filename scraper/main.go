// PetaBisnis scraper worker: poll scrape_runs (queued) -> scrape Google Maps via chromedp -> isi places.
// Engine terpisah (Go) dari web Laravel; berbagi Postgres yang sama.
package main

import (
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	_ "github.com/lib/pq"
)

type Place struct {
	Name, Phone, Website, Address, Lat, Lng, MapsURL, PlaceID string
	Rating                                                    float64
	Reviews                                                   int
	Photos                                                    []string
	Email, Whatsapp                                           string
}

var (
	reEmail   = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reWa      = regexp.MustCompile(`(?:wa\.me/|api\.whatsapp\.com/send\?phone=|chat\.whatsapp\.com/)(\+?\d{6,15})`)
	// Tiap kategori = daftar term pencarian LUAS (semantik), bukan 1 kata harfiah.
	// Scraper menjalankan tiap term sebagai query "<term> di <kota> <prov>" di Maps,
	// lalu semua hasil digabung & di-dedup by place_id (lihat process()).
	catTerms = map[string][]string{
		"resto": {"rumah makan", "restoran", "warung makan", "warteg", "rumah makan padang", "nasi padang", "seafood", "ayam goreng", "bebek goreng", "pecel lele", "bakso", "mie ayam", "sate", "soto", "nasi goreng", "ikan bakar", "warung nasi", "nasi uduk", "lalapan", "gado-gado", "depot makan", "kedai makan", "katering", "masakan sunda", "gudeg", "pempek"},
		"cafe": {"cafe", "kafe", "coffee shop", "kedai kopi", "warung kopi", "warkop", "coffee", "kopi", "angkringan", "coffee house", "kopi kekinian", "kedai kopi kekinian", "specialty coffee", "kopi susu", "coffee roastery", "cafe kekinian", "kedai teh", "tea house", "ngopi", "coffee & eatery", "bakery", "toko roti", "patisserie", "cafe estetik", "tempat nongkrong"},
		"umkm": {"warung", "toko kelontong", "toko sembako", "kios", "umkm", "toko pracangan", "warung klontong", "agen sembako", "toko grosir", "laundry", "pangkas rambut", "barbershop", "salon", "konveksi", "penjahit", "sablon", "fotokopi", "percetakan", "toko atk", "bengkel", "home industry", "toko baju", "toko kue rumahan", "reparasi elektronik", "toko online"},
		"hotel": {"hotel", "penginapan", "guest house", "homestay", "villa", "wisma", "losmen", "resort", "hotel melati", "hotel murah", "cottage", "bungalow", "motel", "hostel", "pondok wisata", "penginapan murah", "hotel syariah", "penginapan syariah", "kos eksklusif", "guesthouse", "inn", "hotel bintang", "villa penginapan", "resort tepi pantai"},
		"wisata": {"wisata", "tempat wisata", "objek wisata", "wisata alam", "pantai", "air terjun", "curug", "taman rekreasi", "taman wisata", "museum", "kebun binatang", "danau", "candi", "situs sejarah", "goa", "pemandian air panas", "taman nasional", "kebun raya", "desa wisata", "agrowisata", "waterpark", "taman bermain", "waduk", "benteng", "monumen", "taman safari", "wisata bahari", "bumi perkemahan"},
		"belanja": {"toko", "minimarket", "supermarket", "swalayan", "pusat perbelanjaan", "mall", "pasar", "toko baju", "toko pakaian", "butik", "distro", "toko elektronik", "toko bangunan", "toko kelontong", "toko sembako", "grosir", "toko sepatu", "toko emas", "toko perhiasan", "toko furniture", "toko buku", "toko kosmetik", "konter hp", "toko mainan", "department store", "toko oleh-oleh", "toko olahraga", "toko tas"},
		"perusahaan": {"pt", "cv", "perusahaan", "pabrik", "distributor", "industri", "supplier", "kontraktor", "ekspedisi", "gudang", "logistik", "manufaktur", "kawasan industri", "perusahaan konstruksi", "kantor perusahaan", "perusahaan dagang", "developer perumahan", "eksportir", "importir", "jasa ekspedisi", "cargo", "trading company", "distributor resmi", "perusahaan manufaktur"},
	}
	maxResult = envInt("SCRAPER_MAX_RESULTS", 60)
)

// ---- Parsing protobuf-JSON Google Maps ----
// Data place TIDAK ada di window.APP_INITIALIZATION_STATE (Google Maps 2026); ia datang lewat
// response XHR `/search?tbm=map` yang berisi blob `)]}'` protobuf. Kita intercept response itu
// (lihat scrape) lalu baca field per-index. Index map divalidasi thd data live 2026:
//   name [11] · rating [4][7] · reviews [37][1] · address [18] · coords [9][2]/[9][3]
//   phone [178][0][0] · website [7][0] · kategori [13][0] · feature-id [10] · foto [72][0][*][6][0]
// Anti-rapuh: place dicari via deep-walk (looksPlace) sehingga tetap ketemu walau index list bergeser.

func asArr(x interface{}) ([]interface{}, bool) { a, ok := x.([]interface{}); return a, ok }
func at(x interface{}, i int) interface{} {
	if a, ok := asArr(x); ok && i >= 0 && i < len(a) {
		return a[i]
	}
	return nil
}
func asStr(x interface{}) string          { s, _ := x.(string); return s }
func asNum(x interface{}) (float64, bool) { f, ok := x.(float64); return f, ok }

// looksPlace: array berbentuk place (punya nama string di [11] dan koordinat numerik di [9][2]).
func looksPlace(x interface{}) bool {
	a, ok := asArr(x)
	if !ok || len(a) < 12 {
		return false
	}
	if asStr(at(x, 11)) == "" {
		return false
	}
	_, ok = asNum(at(at(x, 9), 2))
	return ok
}

// parsePlaces: strip prefix `)]}'`, JSON-parse, deep-walk cari semua blob place, ekstrak field.
func parsePlaces(body string) []Place {
	js := body
	if nl := strings.IndexByte(body, '\n'); nl >= 0 {
		js = body[nl+1:]
	} else if len(body) > 4 {
		js = body[4:]
	}
	var d interface{}
	if json.Unmarshal([]byte(js), &d) != nil {
		return nil
	}
	var out []Place
	var walk func(x interface{}, depth int)
	walk = func(x interface{}, depth int) {
		if depth > 12 {
			return
		}
		if looksPlace(x) {
			out = append(out, placeFromBlob(x))
			return // jangan turun ke dalam blob place
		}
		if a, ok := asArr(x); ok {
			for _, v := range a {
				walk(v, depth+1)
			}
		}
	}
	walk(d, 0)
	return out
}

func placeFromBlob(x interface{}) Place {
	var p Place
	p.Name = asStr(at(x, 11))
	if r, ok := asNum(at(at(x, 4), 7)); ok {
		p.Rating = r
	}
	if rv, ok := asNum(at(at(x, 37), 1)); ok {
		p.Reviews = int(rv)
	}
	p.Address = asStr(at(x, 18))
	p.Phone = strings.TrimSpace(asStr(at(at(at(x, 178), 0), 0)))
	p.Website = asStr(at(at(x, 7), 0))
	if lat, ok := asNum(at(at(x, 9), 2)); ok {
		if lng, ok2 := asNum(at(at(x, 9), 3)); ok2 {
			p.Lat, p.Lng = ftoa(lat), ftoa(lng)
		}
	}
	// foto: [72][0] = list, tiap item url di [6][0]
	if photos, ok := asArr(at(at(x, 72), 0)); ok {
		for _, it := range photos {
			if u := asStr(at(at(it, 6), 0)); strings.HasPrefix(u, "http") {
				p.Photos = append(p.Photos, u)
				if len(p.Photos) >= 6 {
					break
				}
			}
		}
	}
	// feature-id [10] = "0x<hex>:0x<cid_hex>" → place_id stabil + deep-link maps via cid
	fid := asStr(at(x, 10))
	if fid != "" {
		p.PlaceID = "gmaps-" + fid
		if parts := strings.Split(fid, ":"); len(parts) == 2 {
			if cid, err := strconv.ParseUint(strings.TrimPrefix(parts[1], "0x"), 16, 64); err == nil {
				p.MapsURL = fmt.Sprintf("https://maps.google.com/?cid=%d", cid)
			}
		}
	} else {
		p.PlaceID = "gmaps-" + md5hex(p.Name+"|"+p.Lat+"|"+p.Lng)
	}
	if p.MapsURL == "" {
		p.MapsURL = "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(p.Name)
	}
	return p
}

func main() {
	db, err := sql.Open("postgres", dsn())
	if err != nil {
		log.Fatal("db open:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("db ping:", err)
	}
	log.Println("mapscraper worker started; polling scrape_runs...")
	for {
		id, prov, city, cat, ok := claim(db)
		if !ok {
			time.Sleep(8 * time.Second)
			continue
		}
		log.Printf("run #%d: %s / %s / %s", id, prov, city, cat)
		n, err := process(db, id, prov, city, cat)
		if err != nil {
			log.Printf("run #%d FAILED: %v", id, err)
			db.Exec(`UPDATE scrape_runs SET status='failed', error=$1, finished_at=now(), places_found=$2 WHERE id=$3`, truncate(err.Error(), 500), n, id)
		} else {
			log.Printf("run #%d done: %d places", id, n)
			db.Exec(`UPDATE scrape_runs SET status='done', finished_at=now(), places_found=$1 WHERE id=$2`, n, id)
		}
	}
}

func claim(db *sql.DB) (int, string, string, string, bool) {
	var id int
	var pc, cc, cat string
	err := db.QueryRow(`UPDATE scrape_runs SET status='running', started_at=now()
		WHERE id = (SELECT id FROM scrape_runs WHERE status='queued' ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id, province_code, city_code, category`).Scan(&id, &pc, &cc, &cat)
	if err != nil {
		return 0, "", "", "", false
	}
	return id, pc, cc, cat, true
}

func process(db *sql.DB, runID int, provCode, cityCode, cat string) (int, error) {
	var provName, cityName string
	db.QueryRow(`SELECT name FROM provinces WHERE code=$1`, provCode).Scan(&provName)
	db.QueryRow(`SELECT name FROM cities WHERE code=$1`, cityCode).Scan(&cityName)
	if cityName == "" {
		return 0, fmt.Errorf("city %s tidak ditemukan", cityCode)
	}
	terms := catTerms[cat]
	if len(terms) == 0 {
		terms = []string{cat} // fallback kategori tak dikenal
	}

	// Jalankan SEMUA term kategori, gabung hasil, dedup by place_id -> cakupan seluas mungkin.
	uniq := map[string]Place{}
	for i, term := range terms {
		query := fmt.Sprintf("%s di %s %s", term, cityName, provName)
		places, err := scrape(query)
		if err != nil {
			log.Printf("run %d: term %q gagal: %v (lanjut)", runID, term, err)
		} else {
			for _, p := range places {
				if p.PlaceID == "" {
					continue
				}
				if _, ok := uniq[p.PlaceID]; !ok {
					uniq[p.PlaceID] = p
				}
			}
		}
		log.Printf("run %d: term %d/%d %q -> %d tempat unik (kumulatif)", runID, i+1, len(terms), term, len(uniq))
		if i < len(terms)-1 {
			time.Sleep(2 * time.Second) // jeda antar-term: kurangi risiko rate-limit/CAPTCHA
		}
	}

	count := 0
	for _, p := range uniq {
		if p.Website != "" {
			enrich(&p)
		}
		if err := upsert(db, runID, provCode, cityCode, cat, p); err == nil {
			count++
		}
	}
	return count, nil
}

func scrape(query string) ([]Place, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", "new"),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("mute-audio", true),
		chromedp.Flag("js-flags", "--max-old-space-size=512"),
		chromedp.Flag("lang", "en-US"),
		chromedp.UserAgent("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"),
	)
	// Proxy opsional utk scraping volume besar (hindari blokir IP VPS):
	//   SCRAPER_PROXY=http://user:pass@host:port  atau  socks5://host:port
	if px := os.Getenv("SCRAPER_PROXY"); px != "" {
		opts = append(opts, chromedp.ProxyServer(px))
	}
	alloc, cancelA := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelA()
	ctx, cancelC := chromedp.NewContext(alloc)
	defer cancelC()
	ctx, cancelT := context.WithTimeout(ctx, 8*time.Minute)
	defer cancelT()

	// Intercept response XHR Google Maps yang memuat blob protobuf `)]}'` (sumber data place).
	var mu sync.Mutex
	reqURL := map[network.RequestID]string{}
	var bodies []string
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		switch e := ev.(type) {
		case *network.EventResponseReceived:
			mu.Lock()
			reqURL[e.RequestID] = e.Response.URL
			mu.Unlock()
		case *network.EventLoadingFinished:
			id := e.RequestID
			go func() {
				c := chromedp.FromContext(ctx)
				if c == nil || c.Target == nil {
					return
				}
				b, err := network.GetResponseBody(id).Do(cdp.WithExecutor(ctx, c.Target))
				if err != nil {
					return
				}
				s := string(b)
				if !strings.HasPrefix(s, ")]}'") {
					return
				}
				mu.Lock()
				u := reqURL[id]
				if strings.Contains(u, "/search") {
					bodies = append(bodies, s)
				}
				mu.Unlock()
			}()
		}
	})

	searchURL := "https://www.google.com/maps/search/" + url.PathEscape(query) + "?hl=en&gl=ID"
	if err := chromedp.Run(ctx,
		network.Enable(),
		chromedp.Navigate(searchURL),
		chromedp.Sleep(3*time.Second),
		acceptConsent(),
		chromedp.WaitVisible(`div[role="feed"], h1`, chromedp.ByQuery),
	); err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	// Scroll feed memicu XHR pagination → makin banyak place ter-capture, sampai cukup / mentok.
	scrollFeed(ctx, maxResult)
	time.Sleep(2 * time.Second) // beri waktu body XHR terakhir terambil

	mu.Lock()
	bs := append([]string(nil), bodies...)
	mu.Unlock()

	seen := map[string]bool{}
	var out []Place
	for _, body := range bs {
		for _, p := range parsePlaces(body) {
			key := p.PlaceID
			if key == "" {
				key = p.Name + "|" + p.Lat
			}
			if seen[key] || p.Name == "" {
				continue
			}
			seen[key] = true
			out = append(out, p)
		}
	}
	if len(out) > maxResult {
		out = out[:maxResult]
	}
	return out, nil
}

func acceptConsent() chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		_ = chromedp.Run(ctx, chromedp.Evaluate(`(()=>{const b=[...document.querySelectorAll('button')].find(x=>/accept all|terima semua|i agree|setuju/i.test(x.textContent));if(b)b.click();})()`, nil))
		chromedp.Run(ctx, chromedp.Sleep(1500*time.Millisecond))
		return nil
	})
}

// scrollFeed: gulir feed hasil pencarian sampai jumlah place di DOM >= target atau mentok.
// Tiap scroll memicu XHR pagination `/search` baru yang di-capture interceptor di scrape().
func scrollFeed(ctx context.Context, target int) {
	prev, stall := 0, 0
	for i := 0; i < 40; i++ {
		_ = chromedp.Run(ctx, chromedp.Evaluate(`(()=>{const f=document.querySelector('div[role="feed"]');if(f)f.scrollBy(0,4000);})()`, nil))
		time.Sleep(time.Duration(1200+rand.Intn(1300)) * time.Millisecond)
		var cnt int
		_ = chromedp.Run(ctx, chromedp.Evaluate(`document.querySelectorAll('div[role="feed"] a[href*="/maps/place/"]').length`, &cnt))
		if cnt >= target {
			break
		}
		if cnt == prev {
			if stall++; stall >= 3 {
				break // mentok (akhir hasil / "you've reached the end")
			}
		} else {
			stall = 0
		}
		prev = cnt
	}
}

func enrich(p *Place) {
	body := fetch(p.Website)
	if body == "" {
		return
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err == nil {
		doc.Find(`a[href^="mailto:"]`).EachWithBreak(func(_ int, s *goquery.Selection) bool {
			h, _ := s.Attr("href")
			p.Email = strings.TrimPrefix(strings.Split(h, "?")[0], "mailto:")
			return false
		})
		doc.Find(`a[href*="wa.me"],a[href*="whatsapp.com"]`).EachWithBreak(func(_ int, s *goquery.Selection) bool {
			h, _ := s.Attr("href")
			if m := reWa.FindStringSubmatch(h); m != nil {
				p.Whatsapp = m[1]
				return false
			}
			return true
		})
	}
	if p.Email == "" {
		if m := reEmail.FindString(body); m != "" && !badEmail(m) {
			p.Email = strings.ToLower(m)
		}
	}
	if p.Whatsapp == "" {
		if m := reWa.FindStringSubmatch(body); m != nil {
			p.Whatsapp = m[1]
		}
	}
}

func upsert(db *sql.DB, runID int, pc, cc, cat string, p Place) error {
	var rating interface{} = nil
	if p.Rating > 0 {
		rating = p.Rating
	}
	var lat, lng interface{} = nil, nil
	if p.Lat != "" {
		lat = p.Lat
		lng = p.Lng
	}
	photosJSON := "[]"
	if len(p.Photos) > 0 {
		b := strings.Builder{}
		b.WriteString("[")
		for i, ph := range p.Photos {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(strconv.Quote(ph))
		}
		b.WriteString("]")
		photosJSON = b.String()
	}
	_, err := db.Exec(`
		INSERT INTO places (place_id,name,category,province_code,city_code,rating,reviews_count,phone,whatsapp,email,website,address,latitude,longitude,images,maps_url,source,scrape_run_id,scraped_at,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,'gmaps',$17,now(),now(),now())
		ON CONFLICT (place_id) DO UPDATE SET
			rating=EXCLUDED.rating, reviews_count=EXCLUDED.reviews_count, phone=COALESCE(EXCLUDED.phone,places.phone),
			whatsapp=COALESCE(EXCLUDED.whatsapp,places.whatsapp), email=COALESCE(EXCLUDED.email,places.email),
			website=COALESCE(EXCLUDED.website,places.website), address=EXCLUDED.address, images=EXCLUDED.images,
			scrape_run_id=EXCLUDED.scrape_run_id, scraped_at=now(), updated_at=now()`,
		p.PlaceID, p.Name, cat, pc, cc, rating, p.Reviews, nullStr(p.Phone), nullStr(p.Whatsapp), nullStr(p.Email),
		nullStr(p.Website), nullStr(p.Address), lat, lng, photosJSON, nullStr(p.MapsURL), runID)
	return err
}

// ---- helpers ----
func dsn() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		env("DB_HOST", "100.75.14.53"), env("DB_PORT", "5432"), env("DB_USER", "rend1"),
		env("DB_PASS", "R3ndy!!"), env("DB_NAME", "peta_bisnis"))
}
func fetch(u string) string {
	c := &http.Client{Timeout: 12 * time.Second}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 PetaBisnisBot")
	resp, err := c.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b)
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func envInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			return n
		}
	}
	return d
}
func md5hex(s string) string { return fmt.Sprintf("%x", md5.Sum([]byte(s))) }
func nullStr(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
func badEmail(e string) bool {
	for _, x := range []string{".png", ".jpg", ".jpeg", ".webp", ".gif", "sentry", "wixpress", "example.com"} {
		if strings.Contains(strings.ToLower(e), x) {
			return true
		}
	}
	return false
}
func ftoa(f float64) string { return strconv.FormatFloat(f, 'f', 7, 64) }
