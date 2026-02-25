package main

import (
	"log"

	"chess-man/api/internal/config"
	httpserver "chess-man/api/internal/http/server"
)

func main() {
	cfg := config.FromEnv()

	srv, err := httpserver.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("api listening on %s", cfg.Addr)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
