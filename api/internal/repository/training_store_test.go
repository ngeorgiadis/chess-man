package repository

import (
	"path/filepath"
	"testing"
	"time"

	"chess-man/api/internal/domain"
)

func TestTrainingStore_PersistsAcrossReload(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "training_store.json")

	store, err := NewTrainingStore(storePath)
	if err != nil {
		t.Fatalf("NewTrainingStore() error = %v", err)
	}

	session := domain.TrainingSession{
		ID:        "sess_1",
		UserID:    "u1",
		LineID:    "sicilian-open-main",
		Mode:      "guided",
		StartedAt: time.Now().UTC(),
	}
	if err := store.CreateSession(session); err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	attempt := domain.TrainingAttempt{
		ID:           "att_1",
		SessionID:    session.ID,
		PlyIndex:     0,
		ExpectedMove: "e4",
		PlayedMove:   "e4",
		IsCorrect:    true,
		CreatedAt:    time.Now().UTC(),
	}
	now := time.Now().UTC()
	if err := store.CreateAttemptAndUpdateProgress(session.UserID, session.LineID, attempt, now); err != nil {
		t.Fatalf("CreateAttemptAndUpdateProgress() error = %v", err)
	}

	reloaded, err := NewTrainingStore(storePath)
	if err != nil {
		t.Fatalf("NewTrainingStore(reload) error = %v", err)
	}

	gotSession, ok := reloaded.GetSession(session.ID)
	if !ok {
		t.Fatalf("GetSession() expected session %q to exist", session.ID)
	}
	if gotSession.UserID != session.UserID || gotSession.LineID != session.LineID {
		t.Fatalf("GetSession() = %+v, want user=%q line=%q", gotSession, session.UserID, session.LineID)
	}

	progress := reloaded.ListProgress("u1")
	if len(progress) != 1 {
		t.Fatalf("ListProgress() len = %d, want 1", len(progress))
	}
	if progress[0].Attempts != 1 {
		t.Fatalf("progress attempts = %d, want 1", progress[0].Attempts)
	}
	if progress[0].Correct != 1 {
		t.Fatalf("progress correct = %d, want 1", progress[0].Correct)
	}
	if progress[0].Accuracy != 1 {
		t.Fatalf("progress accuracy = %v, want 1", progress[0].Accuracy)
	}
}
