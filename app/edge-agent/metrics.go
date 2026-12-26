package main

import (
	"fmt"
	"io"
	"sort"
	"sync"
	"time"
)

// Métriques au format texte de Prometheus, écrites sans dépendance externe :
// l'image reste minimale et le SBOM ne contient que la bibliothèque standard de Go.
//
// Noms fixés dans CONTRIBUTING.md :
//   app_build_info{version}         version qui tourne sur le nœud
//   http_requests_total{code}       requêtes servies par /data, par code HTTP
//   http_request_duration_seconds   histogramme de latence de /data

var latencyBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5}

type metrics struct {
	mu       sync.Mutex
	requests map[int]uint64
	buckets  []uint64 // nombre d'observations par seau (non cumulé)
	sum      float64
	count    uint64
}

func newMetrics() *metrics {
	return &metrics{
		requests: map[int]uint64{},
		buckets:  make([]uint64, len(latencyBuckets)),
	}
}

func (m *metrics) observe(code int, d time.Duration) {
	s := d.Seconds()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests[code]++
	m.sum += s
	m.count++
	for i, le := range latencyBuckets {
		if s <= le {
			m.buckets[i]++
			break
		}
	}
}

func (m *metrics) write(w io.Writer, ver string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	fmt.Fprintln(w, "# HELP app_build_info Version de edge-agent en cours d'execution.")
	fmt.Fprintln(w, "# TYPE app_build_info gauge")
	fmt.Fprintf(w, "app_build_info{version=%q} 1\n", ver)

	fmt.Fprintln(w, "# HELP http_requests_total Requetes servies par /data, par code HTTP.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	codes := make([]int, 0, len(m.requests))
	for c := range m.requests {
		codes = append(codes, c)
	}
	sort.Ints(codes)
	for _, c := range codes {
		fmt.Fprintf(w, "http_requests_total{code=\"%d\"} %d\n", c, m.requests[c])
	}

	fmt.Fprintln(w, "# HELP http_request_duration_seconds Latence des requetes /data.")
	fmt.Fprintln(w, "# TYPE http_request_duration_seconds histogram")
	var cumul uint64
	for i, le := range latencyBuckets {
		cumul += m.buckets[i]
		fmt.Fprintf(w, "http_request_duration_seconds_bucket{le=\"%g\"} %d\n", le, cumul)
	}
	fmt.Fprintf(w, "http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", m.count)
	fmt.Fprintf(w, "http_request_duration_seconds_sum %g\n", m.sum)
	fmt.Fprintf(w, "http_request_duration_seconds_count %d\n", m.count)
}
