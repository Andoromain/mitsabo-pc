package speedtest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// Faux serveur de mesure limité à ~80 Mbit/s en descente.
func fakeServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/meta", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"clientIp":"41.188.1.2","asOrganization":"Telma","colo":"JNB","city":"Johannesburg","country":"MG"}`)
	})
	mux.HandleFunc("/__down", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("bytes"))
		time.Sleep(5 * time.Millisecond)
		buf := make([]byte, 32<<10)
		for n > 0 {
			k := len(buf)
			if n < k {
				k = n
			}
			if _, err := w.Write(buf[:k]); err != nil {
				return
			}
			n -= k
			time.Sleep(time.Duration(k) * time.Second / (10 << 20)) // ≈ 10 Mo/s au total par flux
		}
	})
	mux.HandleFunc("/__up", func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
	})
	return httptest.NewServer(mux)
}

func TestRun(t *testing.T) {
	srv := fakeServer()
	defer srv.Close()
	Profiles["test"] = Profile{"test", 1 << 20, 256 << 10, 1.5, 1.2, 2, 0, 0}
	c := &Client{BaseURL: srv.URL}
	r, err := c.Run(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if r.DownloadMbps <= 0 || r.UploadMbps <= 0 || r.PingMs <= 0 || r.Server != "Cloudflare Johannesburg" || r.ISP != "Telma" || r.Rating == "" || r.DataUsedMB <= 0 {
		t.Fatalf("%+v", r)
	}
	t.Logf("%+v", r)
}

func TestUnreachable(t *testing.T) {
	c := &Client{BaseURL: "http://127.0.0.1:1"}
	if _, err := c.Run(context.Background(), "leger"); err == nil {
		t.Fatal("erreur attendue")
	}
}

func TestDataCap(t *testing.T) {
	srv := fakeServer()
	defer srv.Close()
	// Plafond de 3 Mo en réception et 1 Mo en envoi sur 3 s.
	Profiles["cap"] = Profile{"cap", 1 << 20, 256 << 10, 3, 2, 3, 3 << 20, 1 << 20}
	r, err := (&Client{BaseURL: srv.URL}).Run(context.Background(), "cap")
	if err != nil {
		t.Fatal(err)
	}
	// Une requête en cours peut finir : on tolère un dépassement d'un bloc par flux.
	if r.DataUsedMB > 9 {
		t.Fatalf("plafond non respecté : %.1f Mo", r.DataUsedMB)
	}
}
