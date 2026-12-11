package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gianged/cdms-takehome/routes"
)

func main() {
	if err := serviceRun(); err != nil {
		log.Fatal(err)
	}
}

func serviceRun() error {
	cfg := loadConfig()

	pool, err := conn(cfg.databaseUrl)
	if err != nil {
		return err
	}
	defer pool.Close()

	mux := routes.Router()

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Listening on %s", server.Addr)

	return server.ListenAndServe()
}
