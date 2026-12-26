// edge-agent est l'application de démonstration de FleetCI.
// Elle simule un service Edge et expose /data, /healthz et /metrics sur le port 8080.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := loadConfig()
	log.Printf("edge-agent version=%s noeud=%s defaillance=%q port=%s", version, cfg.node, cfg.fault, cfg.port)

	startFault(cfg)

	srv := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           newServer(cfg, newMetrics()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serveur: %v", err)
		}
	}()

	// Arrêt propre sur SIGTERM, envoyé par Kubernetes lors d'une mise à jour ou d'un rollback.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("arret demande, fin des requetes en cours")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

// lest garde la mémoire allouée en mode "gourmande" pour que le ramasse miettes ne la libère pas.
var lest [][]byte

// startFault lance les défaillances qui ne dépendent pas des requêtes.
func startFault(cfg config) {
	switch cfg.fault {
	case faultGourmande:
		for i := 0; i < cfg.memoryMB; i++ {
			b := make([]byte, 1<<20)
			for j := range b {
				b[j] = byte(j)
			}
			lest = append(lest, b)
		}
		go func() { // occupe un cœur en permanence
			x := 0
			for {
				x++
			}
		}()
		log.Printf("defaillance gourmande: %d Mo alloues, un coeur occupe", cfg.memoryMB)
	case faultCrash:
		time.AfterFunc(cfg.crashAfter, func() {
			log.Printf("defaillance crash: arret apres %s", cfg.crashAfter)
			os.Exit(1)
		})
	}
}
