// PetaBisnis scraper worker: poll scrape_runs (queued) -> scrape Google Maps via chromedp -> isi places.
// Engine terpisah (Go) dari web Laravel; berbagi Postgres yang sama.
package main

import (
	"context"
	"crypto/md5"
	"database/sql"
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
	"time"

	"github.com/PuerkitoBio/goquery"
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
	reLatLng  = regexp.MustCompile(`!3d(-?\d+\.\d+)!4d(-?\d+\.\d+)`)
	reAtLL    = regexp.MustCompile(`@(-?\d+\.\d+),(-?\d+\.\d+)`)
	reEmail   = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reWa      = regexp.MustCompile(`(?:wa\.me/|api\.whatsapp\.com/send\?phone=|chat\.whatsapp\.com/)(\+?\d{6,15})`)
	reDigits  = regexp.MustCompile(`\d[\d.\s]{2,}`)
	catWord   = map[string]string{"hotel": "hotel", "cafe": "cafe", "resto": "restoran"}
	maxResult = envInt("SCRAPER_MAX_RESULTS", 60)
)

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
	query := fmt.Sprintf("%s di %s %s", catWord[cat], cityName, provName)

	places, err := scrape(query)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, p := range places {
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
	alloc, cancelA := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelA()
	ctx, cancelC := chromedp.NewContext(alloc)
	defer cancelC()
	ctx, cancelT := context.WithTimeout(ctx, 8*time.Minute)
	defer cancelT()

	searchURL := "https://www.google.com/maps/search/" + url.PathEscape(query) + "?hl=en&gl=ID"
	var links []string
	err := chromedp.Run(ctx,
		chromedp.Navigate(searchURL),
		chromedp.Sleep(3*time.Second),
		acceptConsent(),
		chromedp.WaitVisible(`div[role="feed"]`, chromedp.ByQuery),
		scrollFeed(12),
		chromedp.Evaluate(`Array.from(document.querySelectorAll('a[href*="/maps/place/"]')).map(a=>a.href)`, &links),
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	links = dedupStr(links)
	if len(links) > maxResult {
		links = links[:maxResult]
	}

	var out []Place
	for _, link := range links {
		p := Place{MapsURL: link}
		var loc, ratingTxt, reviewsTxt string
		var photos []string
		cctx, ccancel := context.WithTimeout(ctx, 40*time.Second)
		_ = chromedp.Run(cctx,
			chromedp.Navigate(link),
			chromedp.WaitVisible(`h1`, chromedp.ByQuery),
			chromedp.Text(`h1.DUwDvf`, &p.Name, chromedp.ByQuery, chromedp.AtLeast(0)),
			chromedp.AttributeValue(`button[data-item-id="address"]`, "aria-label", &p.Address, nil, chromedp.AtLeast(0)),
			chromedp.AttributeValue(`a[data-item-id="authority"]`, "href", &p.Website, nil, chromedp.AtLeast(0)),
			chromedp.AttributeValue(`button[data-item-id^="phone:tel:"]`, "aria-label", &p.Phone, nil, chromedp.AtLeast(0)),
			chromedp.Text(`div.F7nice span[aria-hidden="true"]`, &ratingTxt, chromedp.ByQuery, chromedp.AtLeast(0)),
			chromedp.Text(`div.F7nice span[aria-label*="review" i]`, &reviewsTxt, chromedp.ByQuery, chromedp.AtLeast(0)),
			chromedp.Evaluate(`Array.from(document.querySelectorAll('button img[src*="googleusercontent"],img[src*="googleusercontent"]')).slice(0,5).map(i=>i.src)`, &photos),
			chromedp.Location(&loc),
		)
		ccancel()
		if p.Name == "" {
			continue
		}
		if m := reLatLng.FindStringSubmatch(loc); m != nil {
			p.Lat, p.Lng = m[1], m[2]
		} else if m := reAtLL.FindStringSubmatch(loc); m != nil {
			p.Lat, p.Lng = m[1], m[2]
		}
		p.Rating = parseFloat(ratingTxt)
		p.Reviews = parseInt(reviewsTxt)
		p.Phone = cleanPhone(p.Phone)
		p.Address = strings.TrimPrefix(strings.TrimPrefix(p.Address, "Address: "), "Alamat: ")
		p.Photos = photos
		p.PlaceID = "gmaps-" + md5hex(p.Name+"|"+p.Lat+"|"+p.Lng)
		out = append(out, p)
		time.Sleep(time.Duration(2000+rand.Intn(3000)) * time.Millisecond)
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

func scrollFeed(n int) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		var prev int
		for i := 0; i < n; i++ {
			_ = chromedp.Run(ctx, chromedp.Evaluate(`(()=>{const f=document.querySelector('div[role="feed"]');if(f)f.scrollBy(0,3000);})()`, nil))
			time.Sleep(time.Duration(1200+rand.Intn(1500)) * time.Millisecond)
			var cnt int
			chromedp.Run(ctx, chromedp.Evaluate(`document.querySelectorAll('a[href*="/maps/place/"]').length`, &cnt))
			if cnt == prev && i > 2 {
				break
			}
			prev = cnt
		}
		return nil
	})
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
func env(k, d string) string { if v := os.Getenv(k); v != "" { return v }; return d }
func envInt(k string, d int) int { if v := os.Getenv(k); v != "" { if n, e := strconv.Atoi(v); e == nil { return n } }; return d }
func md5hex(s string) string { return fmt.Sprintf("%x", md5.Sum([]byte(s))) }
func nullStr(s string) interface{} { if strings.TrimSpace(s) == "" { return nil }; return s }
func truncate(s string, n int) string { if len(s) > n { return s[:n] }; return s }
func badEmail(e string) bool {
	for _, x := range []string{".png", ".jpg", ".jpeg", ".webp", ".gif", "sentry", "wixpress", "example.com"} {
		if strings.Contains(strings.ToLower(e), x) {
			return true
		}
	}
	return false
}
func cleanPhone(s string) string { return strings.TrimSpace(strings.TrimPrefix(s, "Phone: ")) }
func parseFloat(s string) float64 { s = strings.ReplaceAll(strings.TrimSpace(s), ",", "."); f, _ := strconv.ParseFloat(s, 64); return f }
func parseInt(s string) int { m := reDigits.FindString(s); m = regexp.MustCompile(`\D`).ReplaceAllString(m, ""); n, _ := strconv.Atoi(m); return n }
func dedupStr(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
