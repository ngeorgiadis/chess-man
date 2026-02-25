package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"chess-man/api/internal/repository"
)

type envelope struct {
	Success bool            `json:"success"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		ErrorCode    string `json:"errorCode"`
		ErrorMessage string `json:"errorMessage"`
	} `json:"error,omitempty"`
}

func TestTrainingFlowUpdatesProgressDashboard(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "training_store.json")
	store, err := repository.NewTrainingStore(storePath)
	if err != nil {
		t.Fatalf("NewTrainingStore() error = %v", err)
	}

	router := newRouter(store)

	sessionBody := []byte(`{"lineId":"sicilian-open-main","mode":"guided"}`)
	createSessionReq := httptest.NewRequest(http.MethodPost, "/api/v1/training/sessions", bytes.NewReader(sessionBody))
	createSessionReq.Header.Set("Content-Type", "application/json")
	createSessionReq.Header.Set("X-User-ID", "u-test")
	createSessionRec := httptest.NewRecorder()
	router.ServeHTTP(createSessionRec, createSessionReq)

	if createSessionRec.Code != http.StatusCreated {
		t.Fatalf("CreateTrainingSession() status = %d, want %d", createSessionRec.Code, http.StatusCreated)
	}

	var createSessionEnv envelope
	if err := json.Unmarshal(createSessionRec.Body.Bytes(), &createSessionEnv); err != nil {
		t.Fatalf("unmarshal session envelope: %v", err)
	}
	if !createSessionEnv.Success {
		t.Fatalf("create session success = false")
	}

	var session struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createSessionEnv.Result, &session); err != nil {
		t.Fatalf("unmarshal session result: %v", err)
	}
	if session.ID == "" {
		t.Fatalf("session ID is empty")
	}

	createAttemptReq := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/training/sessions/"+session.ID+"/attempts",
		bytes.NewReader([]byte(`{"plyIndex":0,"playedMoveSan":"e4"}`)),
	)
	createAttemptReq.Header.Set("Content-Type", "application/json")
	createAttemptReq.Header.Set("X-User-ID", "u-test")
	createAttemptRec := httptest.NewRecorder()
	router.ServeHTTP(createAttemptRec, createAttemptReq)

	if createAttemptRec.Code != http.StatusCreated {
		t.Fatalf("CreateTrainingAttempt() status = %d, want %d", createAttemptRec.Code, http.StatusCreated)
	}

	progressReq := httptest.NewRequest(http.MethodGet, "/api/v1/progress", nil)
	progressReq.Header.Set("X-User-ID", "u-test")
	progressRec := httptest.NewRecorder()
	router.ServeHTTP(progressRec, progressReq)

	if progressRec.Code != http.StatusOK {
		t.Fatalf("ListProgress() status = %d, want %d", progressRec.Code, http.StatusOK)
	}

	var progressEnv envelope
	if err := json.Unmarshal(progressRec.Body.Bytes(), &progressEnv); err != nil {
		t.Fatalf("unmarshal progress envelope: %v", err)
	}
	if !progressEnv.Success {
		t.Fatalf("progress success = false")
	}

	var dashboard struct {
		Summary struct {
			Attempts int     `json:"attempts"`
			Correct  int     `json:"correct"`
			Accuracy float64 `json:"accuracy"`
		} `json:"summary"`
		WeakestLines []struct {
			LineID string `json:"lineId"`
		} `json:"weakestLines"`
		RecentAttempts []struct {
			PlayedMove string `json:"playedMove"`
			IsCorrect  bool   `json:"isCorrect"`
		} `json:"recentAttempts"`
	}
	if err := json.Unmarshal(progressEnv.Result, &dashboard); err != nil {
		t.Fatalf("unmarshal dashboard: %v", err)
	}

	if dashboard.Summary.Attempts != 1 {
		t.Fatalf("summary attempts = %d, want 1", dashboard.Summary.Attempts)
	}
	if dashboard.Summary.Correct != 1 {
		t.Fatalf("summary correct = %d, want 1", dashboard.Summary.Correct)
	}
	if dashboard.Summary.Accuracy != 1 {
		t.Fatalf("summary accuracy = %v, want 1", dashboard.Summary.Accuracy)
	}
	if len(dashboard.WeakestLines) == 0 {
		t.Fatalf("weakestLines is empty")
	}
	if len(dashboard.RecentAttempts) == 0 {
		t.Fatalf("recentAttempts is empty")
	}
	if dashboard.RecentAttempts[0].PlayedMove != "e4" {
		t.Fatalf("recent attempt playedMove = %q, want %q", dashboard.RecentAttempts[0].PlayedMove, "e4")
	}
	if !dashboard.RecentAttempts[0].IsCorrect {
		t.Fatalf("recent attempt IsCorrect = false, want true")
	}
}

func TestCreateAttemptRejectsOutOfRangePly(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "training_store.json")
	store, err := repository.NewTrainingStore(storePath)
	if err != nil {
		t.Fatalf("NewTrainingStore() error = %v", err)
	}

	router := newRouter(store)

	createSessionReq := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/training/sessions",
		bytes.NewReader([]byte(`{"lineId":"sicilian-open-main","mode":"guided"}`)),
	)
	createSessionReq.Header.Set("Content-Type", "application/json")
	createSessionRec := httptest.NewRecorder()
	router.ServeHTTP(createSessionRec, createSessionReq)

	var createSessionEnv envelope
	if err := json.Unmarshal(createSessionRec.Body.Bytes(), &createSessionEnv); err != nil {
		t.Fatalf("unmarshal session envelope: %v", err)
	}
	var session struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createSessionEnv.Result, &session); err != nil {
		t.Fatalf("unmarshal session result: %v", err)
	}

	createAttemptReq := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/training/sessions/"+session.ID+"/attempts",
		bytes.NewReader([]byte(`{"plyIndex":99,"playedMoveSan":"e4"}`)),
	)
	createAttemptReq.Header.Set("Content-Type", "application/json")
	createAttemptRec := httptest.NewRecorder()
	router.ServeHTTP(createAttemptRec, createAttemptReq)

	if createAttemptRec.Code != http.StatusBadRequest {
		t.Fatalf("CreateTrainingAttempt() status = %d, want %d", createAttemptRec.Code, http.StatusBadRequest)
	}

	var attemptEnv envelope
	if err := json.Unmarshal(createAttemptRec.Body.Bytes(), &attemptEnv); err != nil {
		t.Fatalf("unmarshal attempt envelope: %v", err)
	}
	if attemptEnv.Success {
		t.Fatalf("attempt success = true, want false")
	}
	if attemptEnv.Error == nil || attemptEnv.Error.ErrorCode != "ply_out_of_range" {
		t.Fatalf("error code = %v, want ply_out_of_range", attemptEnv.Error)
	}
}
