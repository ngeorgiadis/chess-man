package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"chess-man/api/internal/domain"
)

type TrainingStore struct {
	mu    sync.Mutex
	path  string
	state persistedState
}

type persistedState struct {
	Sessions       map[string]domain.TrainingSession         `json:"sessions"`
	AttemptsBySess map[string][]domain.TrainingAttempt       `json:"attemptsBySession"`
	ProgressByUser map[string]map[string]domain.UserProgress `json:"progressByUser"`
}

func NewTrainingStore(path string) (*TrainingStore, error) {
	store := &TrainingStore{
		path: path,
		state: persistedState{
			Sessions:       make(map[string]domain.TrainingSession),
			AttemptsBySess: make(map[string][]domain.TrainingAttempt),
			ProgressByUser: make(map[string]map[string]domain.UserProgress),
		},
	}

	if err := store.load(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *TrainingStore) CreateSession(session domain.TrainingSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Sessions[session.ID] = session
	return s.saveLocked()
}

func (s *TrainingStore) GetSession(sessionID string) (domain.TrainingSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.state.Sessions[sessionID]
	return session, ok
}

func (s *TrainingStore) CreateAttemptAndUpdateProgress(
	userID string,
	lineID string,
	attempt domain.TrainingAttempt,
	now time.Time,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.AttemptsBySess[attempt.SessionID] = append(s.state.AttemptsBySess[attempt.SessionID], attempt)

	perLine := s.state.ProgressByUser[userID]
	if perLine == nil {
		perLine = make(map[string]domain.UserProgress)
		s.state.ProgressByUser[userID] = perLine
	}

	p := perLine[lineID]
	p.UserID = userID
	p.LineID = lineID
	p.Attempts++
	if attempt.IsCorrect {
		p.Correct++
	}
	p.Accuracy = float64(p.Correct) / float64(p.Attempts)
	p.IntervalDays = 1
	p.NextReviewAt = now.Add(24 * time.Hour)
	perLine[lineID] = p

	return s.saveLocked()
}

func (s *TrainingStore) ListProgress(userID string) []domain.UserProgress {
	s.mu.Lock()
	defer s.mu.Unlock()

	perLine := s.state.ProgressByUser[userID]
	result := make([]domain.UserProgress, 0, len(perLine))
	for _, progress := range perLine {
		result = append(result, progress)
	}
	return result
}

func (s *TrainingStore) ListUserAttempts(userID string, limit int) []domain.TrainingAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()

	if limit <= 0 {
		limit = 20
	}

	userSessionIDs := make(map[string]struct{})
	for sessionID, session := range s.state.Sessions {
		if session.UserID == userID {
			userSessionIDs[sessionID] = struct{}{}
		}
	}

	attempts := make([]domain.TrainingAttempt, 0)
	for sessionID, sessionAttempts := range s.state.AttemptsBySess {
		if _, ok := userSessionIDs[sessionID]; !ok {
			continue
		}
		attempts = append(attempts, sessionAttempts...)
	}

	sort.Slice(attempts, func(i, j int) bool {
		return attempts[i].CreatedAt.After(attempts[j].CreatedAt)
	})

	if len(attempts) > limit {
		return append([]domain.TrainingAttempt(nil), attempts[:limit]...)
	}

	return attempts
}

func (s *TrainingStore) load() error {
	if _, err := os.Stat(s.path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat training store: %w", err)
	}

	raw, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("read training store: %w", err)
	}

	if len(raw) == 0 {
		return nil
	}

	var loaded persistedState
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return fmt.Errorf("unmarshal training store: %w", err)
	}

	if loaded.Sessions == nil {
		loaded.Sessions = make(map[string]domain.TrainingSession)
	}
	if loaded.AttemptsBySess == nil {
		loaded.AttemptsBySess = make(map[string][]domain.TrainingAttempt)
	}
	if loaded.ProgressByUser == nil {
		loaded.ProgressByUser = make(map[string]map[string]domain.UserProgress)
	}

	s.state = loaded
	return nil
}

func (s *TrainingStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("mkdir training store dir: %w", err)
	}

	raw, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal training store: %w", err)
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("write training store temp file: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("replace training store file: %w", err)
	}
	return nil
}
