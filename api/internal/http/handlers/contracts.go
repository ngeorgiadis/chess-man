package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"chess-man/api/internal/domain"
	"chess-man/api/internal/http/response"
	"chess-man/api/internal/repository"
)

type API struct {
	openings       []domain.Opening
	linesByOpening map[string][]domain.Line
	linesByID      map[string]domain.Line
	store          *repository.TrainingStore
}

type createSessionRequest struct {
	LineID string `json:"lineId"`
	Mode   string `json:"mode"`
}

type createAttemptRequest struct {
	PlyIndex      int    `json:"plyIndex"`
	PlayedMoveSAN string `json:"playedMoveSan"`
}

type progressSummary struct {
	TotalLines int     `json:"totalLines"`
	DueLines   int     `json:"dueLines"`
	Attempts   int     `json:"attempts"`
	Correct    int     `json:"correct"`
	Accuracy   float64 `json:"accuracy"`
}

type lineProgressItem struct {
	LineID       string    `json:"lineId"`
	LineName     string    `json:"lineName"`
	OpeningID    string    `json:"openingId"`
	OpeningName  string    `json:"openingName"`
	Attempts     int       `json:"attempts"`
	Correct      int       `json:"correct"`
	Accuracy     float64   `json:"accuracy"`
	NextReviewAt time.Time `json:"nextReviewAt"`
	IsDue        bool      `json:"isDue"`
}

type recentAttemptItem struct {
	AttemptID    string    `json:"attemptId"`
	SessionID    string    `json:"sessionId"`
	LineID       string    `json:"lineId"`
	LineName     string    `json:"lineName"`
	PlayedMove   string    `json:"playedMove"`
	ExpectedMove string    `json:"expectedMove"`
	IsCorrect    bool      `json:"isCorrect"`
	CreatedAt    time.Time `json:"createdAt"`
}

type progressDashboard struct {
	Summary        progressSummary     `json:"summary"`
	Lines          []lineProgressItem  `json:"lines"`
	DueLines       []lineProgressItem  `json:"dueLines"`
	WeakestLines   []lineProgressItem  `json:"weakestLines"`
	RecentAttempts []recentAttemptItem `json:"recentAttempts"`
}

func NewAPI(store *repository.TrainingStore) *API {
	openings := []domain.Opening{
		{
			ID:           "sicilian-defense",
			Name:         "Sicilian Defense",
			ECOCode:      "B20",
			Side:         "black",
			FirstMoveSAN: "e4",
			Description:  "Counter-attacking response to 1.e4.",
		},
		{
			ID:           "caro-kann-defense",
			Name:         "Caro-Kann Defense",
			ECOCode:      "B10",
			Side:         "black",
			FirstMoveSAN: "e4",
			Description:  "Solid defense with ...c6 and central counterplay.",
		},
		{
			ID:           "french-defense",
			Name:         "French Defense",
			ECOCode:      "C00",
			Side:         "black",
			FirstMoveSAN: "e4",
			Description:  "Counter-attacking setup based on ...e6 and ...d5.",
		},
		{
			ID:           "ruy-lopez",
			Name:         "Ruy Lopez",
			ECOCode:      "C60",
			Side:         "white",
			FirstMoveSAN: "e4",
			Description:  "Classical kingside development against 1...e5.",
		},
		{
			ID:           "italian-game",
			Name:         "Italian Game",
			ECOCode:      "C50",
			Side:         "white",
			FirstMoveSAN: "e4",
			Description:  "Direct development with Bc4 and central pressure.",
		},
		{
			ID:           "scandinavian-defense",
			Name:         "Scandinavian Defense",
			ECOCode:      "B01",
			Side:         "black",
			FirstMoveSAN: "e4",
			Description:  "Immediate central challenge with ...d5.",
		},
		{
			ID:           "pirc-defense",
			Name:         "Pirc Defense",
			ECOCode:      "B07",
			Side:         "black",
			FirstMoveSAN: "e4",
			Description:  "Flexible hypermodern setup with ...d6 and ...g6.",
		},
		{
			ID:           "alekhine-defense",
			Name:         "Alekhine Defense",
			ECOCode:      "B02",
			Side:         "black",
			FirstMoveSAN: "e4",
			Description:  "Provokes White center with 1...Nf6.",
		},
		{
			ID:           "queens-gambit",
			Name:         "Queen's Gambit",
			ECOCode:      "D06",
			Side:         "white",
			FirstMoveSAN: "d4",
			Description:  "Classical 1.d4 opening focused on center control.",
		},
		{
			ID:           "slav-defense",
			Name:         "Slav Defense",
			ECOCode:      "D10",
			Side:         "black",
			FirstMoveSAN: "d4",
			Description:  "Solid d-pawn defense with ...c6 support.",
		},
		{
			ID:           "kings-indian-defense",
			Name:         "King's Indian Defense",
			ECOCode:      "E60",
			Side:         "black",
			FirstMoveSAN: "d4",
			Description:  "Dynamic kingside setup with ...g6 and ...Bg7.",
		},
		{
			ID:           "nimzo-indian-defense",
			Name:         "Nimzo-Indian Defense",
			ECOCode:      "E20",
			Side:         "black",
			FirstMoveSAN: "d4",
			Description:  "Classical pressure on c4 and central control.",
		},
		{
			ID:           "london-system",
			Name:         "London System",
			ECOCode:      "D02",
			Side:         "white",
			FirstMoveSAN: "d4",
			Description:  "Reliable setup with Bf4 and e3.",
		},
		{
			ID:           "catalan-opening",
			Name:         "Catalan Opening",
			ECOCode:      "E00",
			Side:         "white",
			FirstMoveSAN: "d4",
			Description:  "d4-c4-g3 structure combining QGD and Reti ideas.",
		},
		{
			ID:           "benoni-defense",
			Name:         "Benoni Defense",
			ECOCode:      "A60",
			Side:         "black",
			FirstMoveSAN: "d4",
			Description:  "Asymmetrical counterplay with ...c5 against d4.",
		},
		{
			ID:           "english-opening",
			Name:         "English Opening",
			ECOCode:      "A10",
			Side:         "white",
			FirstMoveSAN: "c4",
			Description:  "Flank opening with flexible central plans.",
		},
		{
			ID:           "reti-opening",
			Name:         "Reti Opening",
			ECOCode:      "A04",
			Side:         "white",
			FirstMoveSAN: "Nf3",
			Description:  "Flexible king-pawn avoidance with Nf3 and c4/g3 ideas.",
		},
	}

	lines := []domain.Line{
		{
			ID:        "sicilian-open-main",
			OpeningID: "sicilian-defense",
			Name:      "Open Sicilian Main Setup",
			MovesSAN:  []string{"e4", "c5", "Nf3", "d6", "d4", "cxd4", "Nxd4"},
			StartFEN:  "startpos",
		},
		{
			ID:        "sicilian-najdorf-setup",
			OpeningID: "sicilian-defense",
			Name:      "Najdorf Setup",
			MovesSAN:  []string{"e4", "c5", "Nf3", "d6", "d4", "cxd4", "Nxd4", "Nf6", "Nc3", "a6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "caro-kann-classical",
			OpeningID: "caro-kann-defense",
			Name:      "Classical Development",
			MovesSAN:  []string{"e4", "c6", "d4", "d5", "Nc3", "dxe4", "Nxe4", "Bf5"},
			StartFEN:  "startpos",
		},
		{
			ID:        "caro-kann-advance",
			OpeningID: "caro-kann-defense",
			Name:      "Advance Variation Structure",
			MovesSAN:  []string{"e4", "c6", "d4", "d5", "e5", "Bf5", "Nc3", "e6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "french-classical",
			OpeningID: "french-defense",
			Name:      "Classical Setup",
			MovesSAN:  []string{"e4", "e6", "d4", "d5", "Nc3", "Nf6", "Bg5", "Be7"},
			StartFEN:  "startpos",
		},
		{
			ID:        "french-advance",
			OpeningID: "french-defense",
			Name:      "Advance Variation",
			MovesSAN:  []string{"e4", "e6", "d4", "d5", "e5", "c5", "c3", "Nc6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "ruy-lopez-morphy",
			OpeningID: "ruy-lopez",
			Name:      "Morphy Defense Mainline",
			MovesSAN:  []string{"e4", "e5", "Nf3", "Nc6", "Bb5", "a6", "Ba4", "Nf6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "ruy-lopez-exchange",
			OpeningID: "ruy-lopez",
			Name:      "Exchange Variation",
			MovesSAN:  []string{"e4", "e5", "Nf3", "Nc6", "Bb5", "a6", "Bxc6", "dxc6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "italian-giuoco-piano",
			OpeningID: "italian-game",
			Name:      "Giuoco Piano",
			MovesSAN:  []string{"e4", "e5", "Nf3", "Nc6", "Bc4", "Bc5", "c3", "Nf6", "d4", "exd4"},
			StartFEN:  "startpos",
		},
		{
			ID:        "italian-two-knights",
			OpeningID: "italian-game",
			Name:      "Two Knights Defense",
			MovesSAN:  []string{"e4", "e5", "Nf3", "Nc6", "Bc4", "Nf6", "Ng5", "d5", "exd5", "Nxd5"},
			StartFEN:  "startpos",
		},
		{
			ID:        "scandinavian-mainline",
			OpeningID: "scandinavian-defense",
			Name:      "Mainline with ...Qa5",
			MovesSAN:  []string{"e4", "d5", "exd5", "Qxd5", "Nc3", "Qa5"},
			StartFEN:  "startpos",
		},
		{
			ID:        "scandinavian-modern",
			OpeningID: "scandinavian-defense",
			Name:      "Modern Scandinavian",
			MovesSAN:  []string{"e4", "d5", "exd5", "Nf6", "d4", "Nxd5", "c4", "Nb6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "pirc-austrian",
			OpeningID: "pirc-defense",
			Name:      "Austrian Attack Setup",
			MovesSAN:  []string{"e4", "d6", "d4", "Nf6", "Nc3", "g6", "f4", "Bg7"},
			StartFEN:  "startpos",
		},
		{
			ID:        "pirc-classical",
			OpeningID: "pirc-defense",
			Name:      "Classical Setup",
			MovesSAN:  []string{"e4", "d6", "d4", "Nf6", "Nc3", "g6", "Nf3", "Bg7"},
			StartFEN:  "startpos",
		},
		{
			ID:        "alekhine-modern",
			OpeningID: "alekhine-defense",
			Name:      "Modern Variation",
			MovesSAN:  []string{"e4", "Nf6", "e5", "Nd5", "d4", "d6", "Nf3"},
			StartFEN:  "startpos",
		},
		{
			ID:        "alekhine-four-pawns",
			OpeningID: "alekhine-defense",
			Name:      "Four Pawns Attack",
			MovesSAN:  []string{"e4", "Nf6", "e5", "Nd5", "d4", "d6", "c4", "Nb6", "f4"},
			StartFEN:  "startpos",
		},
		{
			ID:        "qg-declined-main",
			OpeningID: "queens-gambit",
			Name:      "Queen's Gambit Declined Mainline",
			MovesSAN:  []string{"d4", "d5", "c4", "e6", "Nc3", "Nf6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "qg-exchange-variation",
			OpeningID: "queens-gambit",
			Name:      "Exchange Variation",
			MovesSAN:  []string{"d4", "d5", "c4", "e6", "Nc3", "Nf6", "cxd5", "exd5"},
			StartFEN:  "startpos",
		},
		{
			ID:        "slav-mainline",
			OpeningID: "slav-defense",
			Name:      "Mainline Slav",
			MovesSAN:  []string{"d4", "d5", "c4", "c6", "Nc3", "Nf6", "Nf3", "dxc4"},
			StartFEN:  "startpos",
		},
		{
			ID:        "slav-quiet-development",
			OpeningID: "slav-defense",
			Name:      "Quiet Development",
			MovesSAN:  []string{"d4", "d5", "c4", "c6", "Nf3", "Nf6", "Nc3", "e6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "kid-classical",
			OpeningID: "kings-indian-defense",
			Name:      "Classical KID",
			MovesSAN:  []string{"d4", "Nf6", "c4", "g6", "Nc3", "Bg7", "e4", "d6", "Nf3", "O-O"},
			StartFEN:  "startpos",
		},
		{
			ID:        "kid-fianchetto",
			OpeningID: "kings-indian-defense",
			Name:      "Fianchetto System",
			MovesSAN:  []string{"d4", "Nf6", "c4", "g6", "Nf3", "Bg7", "g3", "O-O", "Bg2"},
			StartFEN:  "startpos",
		},
		{
			ID:        "nimzo-classical",
			OpeningID: "nimzo-indian-defense",
			Name:      "Classical Nimzo",
			MovesSAN:  []string{"d4", "Nf6", "c4", "e6", "Nc3", "Bb4", "e3", "O-O", "Bd3", "d5"},
			StartFEN:  "startpos",
		},
		{
			ID:        "nimzo-rubinstein",
			OpeningID: "nimzo-indian-defense",
			Name:      "Rubinstein Setup",
			MovesSAN:  []string{"d4", "Nf6", "c4", "e6", "Nc3", "Bb4", "e3", "c5", "Bd3", "Nc6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "london-mainline",
			OpeningID: "london-system",
			Name:      "Mainline London",
			MovesSAN:  []string{"d4", "d5", "Nf3", "Nf6", "Bf4", "e6", "e3", "Bd6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "london-c3-setup",
			OpeningID: "london-system",
			Name:      "c3 Setup",
			MovesSAN:  []string{"d4", "d5", "Bf4", "Nf6", "e3", "e6", "Nd2", "c5", "c3"},
			StartFEN:  "startpos",
		},
		{
			ID:        "catalan-open",
			OpeningID: "catalan-opening",
			Name:      "Open Catalan",
			MovesSAN:  []string{"d4", "Nf6", "c4", "e6", "g3", "d5", "Bg2", "dxc4"},
			StartFEN:  "startpos",
		},
		{
			ID:        "catalan-closed",
			OpeningID: "catalan-opening",
			Name:      "Closed Catalan",
			MovesSAN:  []string{"d4", "Nf6", "c4", "e6", "g3", "d5", "Nf3", "Be7", "Bg2", "O-O"},
			StartFEN:  "startpos",
		},
		{
			ID:        "benoni-mainline",
			OpeningID: "benoni-defense",
			Name:      "Modern Benoni Mainline",
			MovesSAN:  []string{"d4", "Nf6", "c4", "c5", "d5", "e6", "Nc3", "exd5", "cxd5", "d6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "benoni-fianchetto",
			OpeningID: "benoni-defense",
			Name:      "Fianchetto Plan",
			MovesSAN:  []string{"d4", "Nf6", "c4", "c5", "d5", "e6", "Nc3", "exd5", "cxd5", "d6", "Nf3", "g6"},
			StartFEN:  "startpos",
		},
		{
			ID:        "english-symmetrical",
			OpeningID: "english-opening",
			Name:      "Symmetrical English",
			MovesSAN:  []string{"c4", "c5", "Nc3", "Nc6", "g3", "g6", "Bg2", "Bg7"},
			StartFEN:  "startpos",
		},
		{
			ID:        "english-reversed-sicilian",
			OpeningID: "english-opening",
			Name:      "Reversed Sicilian Setup",
			MovesSAN:  []string{"c4", "e5", "Nc3", "Nf6", "g3", "d5", "cxd5", "Nxd5"},
			StartFEN:  "startpos",
		},
		{
			ID:        "reti-kings-indian-attack",
			OpeningID: "reti-opening",
			Name:      "King's Indian Attack Setup",
			MovesSAN:  []string{"Nf3", "d5", "g3", "Nf6", "Bg2", "e6", "O-O", "Be7"},
			StartFEN:  "startpos",
		},
		{
			ID:        "reti-queens-indian-setup",
			OpeningID: "reti-opening",
			Name:      "Queen's Indian Style Setup",
			MovesSAN:  []string{"Nf3", "Nf6", "c4", "e6", "g3", "b6", "Bg2", "Bb7"},
			StartFEN:  "startpos",
		},
	}

	linesByOpening := make(map[string][]domain.Line)
	linesByID := make(map[string]domain.Line)
	for _, line := range lines {
		linesByOpening[line.OpeningID] = append(linesByOpening[line.OpeningID], line)
		linesByID[line.ID] = line
	}

	return &API{
		openings:       openings,
		linesByOpening: linesByOpening,
		linesByID:      linesByID,
		store:          store,
	}
}

func (a *API) ListOpenings(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, a.openings)
}

func (a *API) ListLinesByOpening(w http.ResponseWriter, r *http.Request) {
	openingID := strings.TrimSpace(r.PathValue("openingID"))
	if openingID == "" {
		response.Error(w, http.StatusBadRequest, "invalid_opening_id", "openingID is required")
		return
	}

	lines, ok := a.linesByOpening[openingID]
	if !ok {
		response.Error(w, http.StatusNotFound, "opening_not_found", "opening not found")
		return
	}

	response.JSON(w, http.StatusOK, lines)
}

func (a *API) CreateTrainingSession(w http.ResponseWriter, r *http.Request) {
	var req createSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}

	req.LineID = strings.TrimSpace(req.LineID)
	req.Mode = strings.TrimSpace(req.Mode)
	if req.LineID == "" {
		response.Error(w, http.StatusBadRequest, "invalid_line_id", "lineId is required")
		return
	}
	if req.Mode == "" {
		req.Mode = "guided"
	}

	if _, ok := a.linesByID[req.LineID]; !ok {
		response.Error(w, http.StatusNotFound, "line_not_found", "line not found")
		return
	}

	userID := requestUserID(r)
	now := time.Now().UTC()
	sessionID := fmt.Sprintf("sess_%d", now.UnixNano())
	session := domain.TrainingSession{
		ID:        sessionID,
		UserID:    userID,
		LineID:    req.LineID,
		Mode:      req.Mode,
		StartedAt: now,
	}
	if err := a.store.CreateSession(session); err != nil {
		response.Error(w, http.StatusInternalServerError, "store_write_failed", "failed to persist session")
		return
	}
	response.JSON(w, http.StatusCreated, session)
}

func (a *API) CreateTrainingAttempt(w http.ResponseWriter, r *http.Request) {
	sessionID := strings.TrimSpace(r.PathValue("sessionID"))
	if sessionID == "" {
		response.Error(w, http.StatusBadRequest, "invalid_session_id", "sessionID is required")
		return
	}

	var req createAttemptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}

	req.PlayedMoveSAN = strings.TrimSpace(req.PlayedMoveSAN)
	if req.PlyIndex < 0 {
		response.Error(w, http.StatusBadRequest, "invalid_ply_index", "plyIndex must be >= 0")
		return
	}
	if req.PlayedMoveSAN == "" {
		response.Error(w, http.StatusBadRequest, "invalid_played_move", "playedMoveSan is required")
		return
	}

	session, ok := a.store.GetSession(sessionID)
	if !ok {
		response.Error(w, http.StatusNotFound, "session_not_found", "session not found")
		return
	}

	line, ok := a.linesByID[session.LineID]
	if !ok {
		response.Error(w, http.StatusInternalServerError, "line_missing", "line for session not found")
		return
	}
	if req.PlyIndex >= len(line.MovesSAN) {
		response.Error(w, http.StatusBadRequest, "ply_out_of_range", "plyIndex exceeds line length")
		return
	}

	expected := line.MovesSAN[req.PlyIndex]
	correct := strings.EqualFold(expected, req.PlayedMoveSAN)
	now := time.Now().UTC()
	attempt := domain.TrainingAttempt{
		ID:           fmt.Sprintf("att_%d", now.UnixNano()),
		SessionID:    sessionID,
		PlyIndex:     req.PlyIndex,
		ExpectedMove: expected,
		PlayedMove:   req.PlayedMoveSAN,
		IsCorrect:    correct,
		CreatedAt:    now,
	}

	if err := a.store.CreateAttemptAndUpdateProgress(session.UserID, session.LineID, attempt, now); err != nil {
		response.Error(w, http.StatusInternalServerError, "store_write_failed", "failed to persist attempt")
		return
	}
	response.JSON(w, http.StatusCreated, attempt)
}

func (a *API) ListProgress(w http.ResponseWriter, r *http.Request) {
	userID := requestUserID(r)
	now := time.Now().UTC()
	progress := a.store.ListProgress(userID)
	attempts := a.store.ListUserAttempts(userID, 10)

	openingsByID := make(map[string]domain.Opening, len(a.openings))
	for _, opening := range a.openings {
		openingsByID[opening.ID] = opening
	}

	lines := make([]lineProgressItem, 0, len(progress))
	var attemptsTotal int
	var correctTotal int
	for _, p := range progress {
		line := a.linesByID[p.LineID]
		opening := openingsByID[line.OpeningID]
		item := lineProgressItem{
			LineID:       p.LineID,
			LineName:     line.Name,
			OpeningID:    line.OpeningID,
			OpeningName:  opening.Name,
			Attempts:     p.Attempts,
			Correct:      p.Correct,
			Accuracy:     p.Accuracy,
			NextReviewAt: p.NextReviewAt,
			IsDue:        !p.NextReviewAt.After(now),
		}
		lines = append(lines, item)
		attemptsTotal += p.Attempts
		correctTotal += p.Correct
	}

	sort.Slice(lines, func(i, j int) bool {
		if lines[i].IsDue != lines[j].IsDue {
			return lines[i].IsDue
		}
		return lines[i].Accuracy < lines[j].Accuracy
	})

	dueLines := make([]lineProgressItem, 0)
	for _, item := range lines {
		if item.IsDue {
			dueLines = append(dueLines, item)
		}
	}
	sort.Slice(dueLines, func(i, j int) bool {
		return dueLines[i].NextReviewAt.Before(dueLines[j].NextReviewAt)
	})

	weakest := append([]lineProgressItem(nil), lines...)
	sort.Slice(weakest, func(i, j int) bool {
		if weakest[i].Accuracy == weakest[j].Accuracy {
			return weakest[i].Attempts > weakest[j].Attempts
		}
		return weakest[i].Accuracy < weakest[j].Accuracy
	})
	if len(weakest) > 3 {
		weakest = weakest[:3]
	}

	recent := make([]recentAttemptItem, 0, len(attempts))
	for _, attempt := range attempts {
		line := domain.Line{}
		if session, ok := a.store.GetSession(attempt.SessionID); ok {
			line = a.linesByID[session.LineID]
		}

		recent = append(recent, recentAttemptItem{
			AttemptID:    attempt.ID,
			SessionID:    attempt.SessionID,
			LineID:       line.ID,
			LineName:     line.Name,
			PlayedMove:   attempt.PlayedMove,
			ExpectedMove: attempt.ExpectedMove,
			IsCorrect:    attempt.IsCorrect,
			CreatedAt:    attempt.CreatedAt,
		})
	}

	accuracy := 0.0
	if attemptsTotal > 0 {
		accuracy = float64(correctTotal) / float64(attemptsTotal)
	}

	response.JSON(w, http.StatusOK, progressDashboard{
		Summary: progressSummary{
			TotalLines: len(lines),
			DueLines:   len(dueLines),
			Attempts:   attemptsTotal,
			Correct:    correctTotal,
			Accuracy:   accuracy,
		},
		Lines:          lines,
		DueLines:       dueLines,
		WeakestLines:   weakest,
		RecentAttempts: recent,
	})
}

func requestUserID(r *http.Request) string {
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if userID == "" {
		return "demo-user"
	}
	return userID
}
