package server

import (
	"net/http"

	"chess-man/api/internal/http/handlers"
	"chess-man/api/internal/repository"
)

func newRouter(store *repository.TrainingStore) http.Handler {
	mux := http.NewServeMux()
	api := handlers.NewAPI(store)

	mux.HandleFunc("GET /api/healthz", handlers.Health)
	mux.HandleFunc("GET /api/v1/openings", api.ListOpenings)
	mux.HandleFunc("GET /api/v1/openings/{openingID}/lines", api.ListLinesByOpening)
	mux.HandleFunc("POST /api/v1/training/sessions", api.CreateTrainingSession)
	mux.HandleFunc("POST /api/v1/training/sessions/{sessionID}/attempts", api.CreateTrainingAttempt)
	mux.HandleFunc("GET /api/v1/progress", api.ListProgress)
	return mux
}
