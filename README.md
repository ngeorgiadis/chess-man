# Chess-Man

Chess-Man is a training-focused chess application designed to help players learn, memorize, and apply chess openings through active practice.

## Project Goal

Build a practical training tool where a player can:
- Study opening lines by name and move sequence.
- Practice against interactive drills.
- Get immediate feedback on correct and incorrect opening moves.
- Track progress and retention over time.

## Core Use Cases

1. Learn an opening repertoire (White and Black).
2. Drill specific opening lines with spaced repetition.
3. Practice "what is the best move here?" from opening positions.
4. Review mistakes and replay key branches.

## MVP Scope (Phase 1)

- Opening library:
  - Import and manage opening lines (PGN/FEN support later).
  - Group lines by opening family (e.g., Sicilian, French, Queen's Gambit).
- Training mode:
  - Present position and ask for next move.
  - Validate move against trained line.
  - Show explanation/hint on failure.
- Progress tracking:
  - Per-line accuracy.
  - Last practiced date.
  - Simple streak and completion metrics.
- Basic UI:
  - Opening list view.
  - Training board view.
  - Progress dashboard.

## Future Scope (Phase 2+)

- Spaced repetition scheduling.
- Multiple difficulty modes (guided, timed, blind recall).
- Repertoire recommendations based on weak lines.
- Engine-assisted analysis for move alternatives.
- Import from Chessable/Lichess studies (if legally and technically viable).

## Proposed Architecture

- Frontend: Vue 3 + TypeScript + Nuxt UI 4 (Tailwind CSS).
- Backend: Go API for opening data, sessions, and progress.
- Storage: Relational database (PostgreSQL preferred).
- Frontend board engine: `chess.js` for legal move application and board position rendering.
- Optional integrations: Chess engine (Stockfish), PGN parser.

## Frontend Requirements

- The training loop must include a visible chessboard that reflects the current line position.
- Board state must advance by applied SAN moves as training progress increases.
- Orientation must match repertoire side (`white` or `black`) to support perspective-based drilling.
- Move input and feedback must stay synchronized with the currently rendered board position.

## Repository Structure

```text
chess-man/
  api/                     # Go backend service
    cmd/api/               # API entrypoint
    internal/
      config/              # Environment-based configuration
      http/
        handlers/          # HTTP handlers
        server/            # Router/server wiring
      domain/              # Domain models (to be added)
      service/             # Business logic (to be added)
      repository/          # Data access (to be added)
  web/                     # Vue 3 + TypeScript frontend (Vite)
```

## Getting Started

### Backend (`api`)

```powershell
cd api
go run ./cmd/api
```

The API starts on `:8083` by default. Health check:

```powershell
curl http://localhost:8083/api/healthz
```

Optional environment variable:

- `API_ADDR` (default `:8083`)
- `API_STORE_PATH` (default `data/training_store.json`)

### Frontend (`web`)

```powershell
cd web
npm install
npm run dev
```

Vite dev server runs on `http://localhost:5173`.

### Test Commands

```powershell
# Backend tests
cd api
go test ./...

# Frontend unit tests
cd ..\web
npm test

# Frontend e2e tests
npm run test:e2e
```

## API Contract (Phase 2)

OpenAPI contract file: `api/docs/openapi.yaml`

Current endpoints:

- `GET /api/healthz`
- `GET /api/v1/openings`
- `GET /api/v1/openings/{openingID}/lines`
- `POST /api/v1/training/sessions`
- `POST /api/v1/training/sessions/{sessionID}/attempts`
- `GET /api/v1/progress` (dashboard metrics: summary, due lines, weakest lines, recent attempts)

## Initial Domain Model

- `Opening`: id, name, eco_code, side, description.
- `Line`: id, opening_id, name, moves_san, start_fen.
- `TrainingSession`: id, user_id, line_id, started_at, finished_at.
- `TrainingAttempt`: id, session_id, ply_index, expected_move, played_move, is_correct.
- `UserProgress`: user_id, line_id, accuracy, interval_days, next_review_at.

## Development Plan

1. Scaffold frontend and backend projects. (Done)
2. Define opening/line data schema and API contracts. (Done)
3. Build opening list + line detail UI. (Done)
4. Build training loop with move validation. (Done)
5. Add progress tracking and dashboard metrics. (Done)
6. Add tests (unit + integration + e2e). (Done)

## Success Criteria

- A user can complete a full training session for at least 3 openings.
- The app records mistakes and exposes actionable progress metrics.
- The training loop is fast, intuitive, and stable on desktop and mobile.

## Notes

This README is the living project specification. As requirements evolve, update this document first so implementation stays aligned with the training goals.
