package main

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"time"
)

type server struct {
	cfg config
	m   *metrics
}

func newServer(cfg config, m *metrics) http.Handler {
	s := &server{cfg: cfg, m: m}
	mux := http.NewServeMux()
	mux.Handle("GET /data", s.instrument(http.HandlerFunc(s.data)))
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /metrics", s.metricsHandler)
	return mux
}

// lecture simule la mesure d'un capteur Edge.
type lecture struct {
	Noeud      string  `json:"noeud"`
	Version    string  `json:"version"`
	Valeur     float64 `json:"valeur"`
	Horodatage string  `json:"horodatage"`
}

func (s *server) data(w http.ResponseWriter, r *http.Request) {
	switch s.cfg.fault {
	case faultLente:
		time.Sleep(s.cfg.delay)
	case faultErreur:
		if rand.Float64() < s.cfg.errorRate {
			http.Error(w, "erreur interne simulee", http.StatusInternalServerError)
			return
		}
	}
	writeJSON(w, http.StatusOK, lecture{
		Noeud:      s.cfg.node,
		Version:    version,
		Valeur:     20 + rand.Float64()*5,
		Horodatage: time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"statut": "ok", "version": version})
}

func (s *server) metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	s.m.write(w, version)
}

// instrument mesure le code et la durée de chaque requête /data.
// /healthz et /metrics ne sont pas comptés : les sondes et le scraping
// fausseraient le taux d'erreur et le p99 utilisés pour décider du rollback.
func (s *server) instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(rec, r)
		s.m.observe(rec.code, time.Since(start))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
