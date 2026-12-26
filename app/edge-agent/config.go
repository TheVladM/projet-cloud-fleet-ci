package main

import (
	"os"
	"strconv"
	"time"
)

// Valeurs injectées au build avec -ldflags "-X main.version=... -X main.defaultFault=..."
var (
	version      = "dev"
	defaultFault = ""
)

// Modes de défaillance volontaire, utilisés pour démontrer la détection et le rollback.
const (
	faultNone      = ""
	faultErreur    = "erreur"    // une partie des réponses de /data renvoie 500
	faultLente     = "lente"     // chaque réponse de /data est retardée
	faultGourmande = "gourmande" // consomme mémoire et CPU en arrière plan
	faultCrash     = "crash"     // le processus s'arrête après un délai
)

type config struct {
	port       string
	node       string
	fault      string
	errorRate  float64
	delay      time.Duration
	memoryMB   int
	crashAfter time.Duration
}

func loadConfig() config {
	host, _ := os.Hostname()
	return config{
		port:       env("PORT", "8080"),
		node:       env("NODE_NAME", host),
		fault:      env("FAULT_MODE", defaultFault),
		errorRate:  envFloat("FAULT_ERROR_RATE", 0.3),
		delay:      time.Duration(envInt("FAULT_DELAY_MS", 300)) * time.Millisecond,
		memoryMB:   envInt("FAULT_MEMORY_MB", 256),
		crashAfter: time.Duration(envInt("FAULT_CRASH_AFTER_S", 30)) * time.Second,
	}
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

func envFloat(key string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil {
		return v
	}
	return def
}
