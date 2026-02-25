package domain

import "time"

type Opening struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ECOCode      string `json:"ecoCode"`
	Side         string `json:"side"`
	FirstMoveSAN string `json:"firstMoveSan"`
	Description  string `json:"description"`
}

type Line struct {
	ID        string   `json:"id"`
	OpeningID string   `json:"openingId"`
	Name      string   `json:"name"`
	MovesSAN  []string `json:"movesSan"`
	StartFEN  string   `json:"startFen"`
}

type TrainingSession struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId"`
	LineID     string    `json:"lineId"`
	Mode       string    `json:"mode"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt,omitempty"`
}

type TrainingAttempt struct {
	ID           string    `json:"id"`
	SessionID    string    `json:"sessionId"`
	PlyIndex     int       `json:"plyIndex"`
	ExpectedMove string    `json:"expectedMove"`
	PlayedMove   string    `json:"playedMove"`
	IsCorrect    bool      `json:"isCorrect"`
	CreatedAt    time.Time `json:"createdAt"`
}

type UserProgress struct {
	UserID       string    `json:"userId"`
	LineID       string    `json:"lineId"`
	Attempts     int       `json:"attempts"`
	Correct      int       `json:"correct"`
	Accuracy     float64   `json:"accuracy"`
	IntervalDays int       `json:"intervalDays"`
	NextReviewAt time.Time `json:"nextReviewAt"`
}
