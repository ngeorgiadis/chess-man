package handlers

import (
	"net/http"

	"chess-man/api/internal/http/response"
)

func Health(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
