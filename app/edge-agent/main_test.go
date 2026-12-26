package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"
)

func testServer(cfg config) (http.Handler, *metrics) {
	m := newMetrics()
	if cfg.node == "" {
		cfg.node = "test"
	}
	return newServer(cfg, m), m
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// Tests unitaires

func TestHealthz(t *testing.T) {
	h, _ := testServer(config{})
	if rec := get(t, h, "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("code = %d, attendu 200", rec.Code)
	}
}

func TestDataNormal(t *testing.T) {
	h, _ := testServer(config{})
	rec := get(t, h, "/data")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, attendu 200", rec.Code)
	}
	var l lecture
	if err := json.Unmarshal(rec.Body.Bytes(), &l); err != nil {
		t.Fatalf("JSON invalide: %v", err)
	}
	if l.Noeud != "test" || l.Version != version || l.Valeur < 20 || l.Valeur > 25 {
		t.Fatalf("lecture inattendue: %+v", l)
	}
}

func TestDataModeErreur(t *testing.T) {
	h, _ := testServer(config{fault: faultErreur, errorRate: 1})
	if rec := get(t, h, "/data"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d, attendu 500", rec.Code)
	}
}

func TestDataModeLente(t *testing.T) {
	h, _ := testServer(config{fault: faultLente, delay: 50 * time.Millisecond})
	start := time.Now()
	get(t, h, "/data")
	if d := time.Since(start); d < 50*time.Millisecond {
		t.Fatalf("reponse en %s, attendu au moins 50ms", d)
	}
}

func TestMetriques(t *testing.T) {
	h, _ := testServer(config{})
	get(t, h, "/data")
	get(t, h, "/healthz") // ne doit pas être compté
	body := get(t, h, "/metrics").Body.String()
	for _, attendu := range []string{
		`app_build_info{version="` + version + `"} 1`,
		`http_requests_total{code="200"} 1`,
		`http_request_duration_seconds_count 1`,
		`http_request_duration_seconds_bucket{le="+Inf"} 1`,
	} {
		if !strings.Contains(body, attendu) {
			t.Errorf("ligne absente de /metrics: %s\n%s", attendu, body)
		}
	}
}

func TestMethodeNonAutorisee(t *testing.T) {
	h, _ := testServer(config{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/data", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code = %d, attendu 405", rec.Code)
	}
}

// Test de temps : le p99 de /data doit rester sous un budget fixé.
// Un changement de code qui ralentit l'application fait échouer la CI.

const budgetP99 = 20 * time.Millisecond

func TestTempsReponseP99(t *testing.T) {
	h, _ := testServer(config{})
	const n = 1000
	durees := make([]time.Duration, n)
	for i := range durees {
		start := time.Now()
		get(t, h, "/data")
		durees[i] = time.Since(start)
	}
	sort.Slice(durees, func(i, j int) bool { return durees[i] < durees[j] })
	p99 := durees[n*99/100]
	t.Logf("p99 = %s sur %d requetes (budget %s)", p99, n, budgetP99)
	if p99 > budgetP99 {
		t.Fatalf("p99 = %s, depasse le budget de %s", p99, budgetP99)
	}
}
