package main

import "os"

type config struct {
	port        string
	databaseUrl string
}

func loadConfig() config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "6969"
	}
	return config{
		port:        port,
		databaseUrl: os.Getenv("DATABASE_URL")}
}
