package main

import (
	"log"
	"net/http"
)

func main() {
	cfg := loadConfig()

	client := &http.Client{
		Timeout: cfg.HTTPTimeout,
	}

	service := NewService(client, cfg)
	handler := NewHandler(service)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler.routes(),
	}

	log.Fatal(server.ListenAndServe())
}
