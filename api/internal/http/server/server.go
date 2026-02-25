package server

import (
	"fmt"
	"net/http"
	"time"

	"chess-man/api/internal/config"
	"chess-man/api/internal/repository"
)

func New(cfg config.Config) (*http.Server, error) {
	store, err := repository.NewTrainingStore(cfg.StorePath)
	if err != nil {
		return nil, fmt.Errorf("initialize training store: %w", err)
	}

	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           newRouter(store),
		ReadHeaderTimeout: 5 * time.Second,
	}, nil
}
