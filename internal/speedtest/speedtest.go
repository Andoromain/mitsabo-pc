// Package speedtest mesure le débit Internet (descendant, montant), la
// latence et la gigue avec les points de mesure publics de Cloudflare
// (speed.cloudflare.com), comme le site du même nom.
package speedtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Profile : quantité de données utilisée.
type Profile struct {
	Name        string
	DownChunk   int64
	UpChunk     int64
	DownSeconds float64
	UpSeconds   float64
	Workers     int
}

var Profiles = map[string]Profile{
	// ≈ 20 à 60 Mo selon la connexion : adapté aux connexions limitées.
	"leger": {"léger", 5 << 20, 2 << 20, 5, 4, 3},
	// ≈ 100 à 400 Mo : mesure plus précise des connexions rapides.
	"complet": {"complet", 25 << 20, 8 << 20, 10, 8, 4},
}

// Result : mesures.
type Result struct {
	Profile      string   `json:"profile"`
	DownloadMbps float64  `json:"download_mbps"`
	UploadMbps   float64  `json:"upload_mbps"`
	PingMs       float64  `json:"ping_ms"`
	JitterMs     float64  `json:"jitter_ms"`
	PingLoss     int      `json:"ping_failures"`
	DataUsedMB   float64  `json:"data_used_mb"`
	Server       string   `json:"server"`
	ClientIP     string   `json:"client_ip,omitempty"`
	ISP          string   `json:"isp,omitempty"`
	Country      string   `json:"country,omitempty"`
	Duration     float64  `json:"duration_s"`
	Rating       string   `json:"rating"`
	Advice       []string `json:"advice"`
}

// Client mesure contre BaseURL (Cloudflare par défaut ; remplacé dans les tests).
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func (c *Client) base() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return "https://speed.cloudflare.com"
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, MaxIdleConnsPerHost: 16, DisableCompression: true}}
}

// Run lance les trois mesures.
func (c *Client) Run(ctx context.Context, profile string) (*Result, error) {
	p, ok := Profiles[profile]
	if !ok {
		p = Profiles["leger"]
	}
	start := time.Now()
	hc := c.http()
	r := &Result{Profile: p.Name, Server: "Cloudflare"}

	// Informations sur la connexion (facultatif).
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base()+"/meta", nil); err == nil {
		if resp, err := hc.Do(req); err == nil {
			var m struct {
				ClientIP, AsOrganization, Colo, City, Country string
			}
			if json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&m) == nil {
				r.ClientIP, r.ISP, r.Country = m.ClientIP, m.AsOrganization, m.Country
				if m.City != "" {
					r.Server = "Cloudflare " + m.City
				} else if m.Colo != "" {
					r.Server = "Cloudflare " + m.Colo
				}
			}
			resp.Body.Close()
		}
	}

	// Latence : 12 requêtes vides, temps jusqu'au premier octet.
	var rtts []float64
	for i := 0; i < 12 && ctx.Err() == nil; i++ {
		var wrote, first time.Time
		trace := &httptrace.ClientTrace{
			WroteRequest:         func(httptrace.WroteRequestInfo) { wrote = time.Now() },
			GotFirstResponseByte: func() { first = time.Now() },
		}
		req, _ := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodGet, c.base()+"/__down?bytes=0", nil)
		resp, err := hc.Do(req)
		if err != nil {
			r.PingLoss++
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if i > 0 && !wrote.IsZero() && first.After(wrote) { // la 1re ouvre la connexion
			rtts = append(rtts, float64(first.Sub(wrote).Microseconds())/1000)
		}
	}
	if len(rtts) == 0 {
		return nil, fmt.Errorf("serveur de mesure injoignable : vérifier la connexion Internet")
	}
	r.PingMs = round(median(rtts))
	var j float64
	for i := 1; i < len(rtts); i++ {
		d := rtts[i] - rtts[i-1]
		if d < 0 {
			d = -d
		}
		j += d
	}
	if len(rtts) > 1 {
		r.JitterMs = round(j / float64(len(rtts)-1))
	}

	down, dBytes := c.phase(ctx, p, false)
	up, uBytes := c.phase(ctx, p, true)
	r.DownloadMbps, r.UploadMbps = round(down), round(up)
	r.DataUsedMB = round(float64(dBytes+uBytes) / 1e6)
	r.Duration = round(time.Since(start).Seconds())
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	rate(r)
	return r, nil
}

// phase télécharge ou envoie en parallèle pendant une durée fixe ; renvoie Mbit/s.
func (c *Client) phase(ctx context.Context, p Profile, upload bool) (float64, int64) {
	secs := p.DownSeconds
	if upload {
		secs = p.UpSeconds
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(secs*float64(time.Second)))
	defer cancel()
	hc := c.http()
	var total atomic.Int64
	payload := bytes.Repeat([]byte("mitsabo-pc-speedtest-"), int(p.UpChunk)/21+1)[:p.UpChunk]
	var wg sync.WaitGroup
	// On ignore la première demi-seconde (montée en charge de TCP).
	warm := time.Now().Add(500 * time.Millisecond)
	var counted atomic.Int64
	start := time.Now()
	for w := 0; w < p.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				var req *http.Request
				if upload {
					req, _ = http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/__up", &countingReader{r: bytes.NewReader(payload), n: &total, after: warm, counted: &counted})
					req.ContentLength = int64(len(payload))
				} else {
					req, _ = http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/__down?bytes=%d", c.base(), p.DownChunk), nil)
				}
				resp, err := hc.Do(req)
				if err != nil {
					return
				}
				if upload {
					io.Copy(io.Discard, resp.Body)
				} else {
					io.Copy(io.Discard, &countingReader{r: resp.Body, n: &total, after: warm, counted: &counted})
				}
				resp.Body.Close()
			}
		}()
	}
	wg.Wait()
	el := time.Since(start).Seconds() - 0.5
	if el <= 0 {
		return 0, total.Load()
	}
	return float64(counted.Load()) * 8 / el / 1e6, total.Load()
}

type countingReader struct {
	r       io.Reader
	n       *atomic.Int64
	counted *atomic.Int64
	after   time.Time
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n.Add(int64(n))
	if time.Now().After(c.after) {
		c.counted.Add(int64(n))
	}
	return n, err
}

func median(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

func round(f float64) float64 { return float64(int64(f*10+0.5)) / 10 }

// rate qualifie la connexion pour le technicien et le client.
func rate(r *Result) {
	switch {
	case r.DownloadMbps >= 100:
		r.Rating = "Excellente"
	case r.DownloadMbps >= 30:
		r.Rating = "Bonne"
	case r.DownloadMbps >= 10:
		r.Rating = "Correcte"
	case r.DownloadMbps >= 3:
		r.Rating = "Lente"
	default:
		r.Rating = "Très lente"
	}
	if r.DownloadMbps < 10 {
		r.Advice = append(r.Advice, "Débit faible : comparer avec un test sur un autre appareil ou en câble Ethernet pour savoir si le problème vient du PC, du Wi-Fi ou de l'abonnement.")
	}
	if r.UploadMbps > 0 && r.UploadMbps < 2 {
		r.Advice = append(r.Advice, "Débit montant très faible : visioconférences et envoi de fichiers difficiles.")
	}
	if r.PingMs > 100 {
		r.Advice = append(r.Advice, fmt.Sprintf("Latence élevée (%.0f ms) : jeux et visio gênés ; fréquent en connexion satellite ou 4G saturée.", r.PingMs))
	}
	if r.JitterMs > 30 {
		r.Advice = append(r.Advice, fmt.Sprintf("Gigue élevée (%.0f ms) : connexion instable, souvent due au Wi-Fi ou à une box saturée.", r.JitterMs))
	}
	if r.PingLoss > 0 {
		r.Advice = append(r.Advice, fmt.Sprintf("%d requête(s) de latence perdue(s) : pertes de paquets.", r.PingLoss))
	}
}
