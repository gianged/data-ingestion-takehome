package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gianged/data-ingestion-takehome/routes"
)

func main() {
	cfg := loadConfig()

	mux := routes.Router()

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Listening on %s", server.Addr)

	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("HTTP server on %s: %v", server.Addr, err)
	}
}
