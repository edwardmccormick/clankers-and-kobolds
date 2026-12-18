# Referee Loop — Project Conventions

## What this is
An AI-native tabletop RPG runtime. The LLM handles narration and NPC dialogue; deterministic systems handle rules, dice, state, and turn ordering. See `referee_loop_ai_dm_spec.md` for the full spec and `SCOREBOARD.md` for implementation slices.

## Repo layout
- `apps/web/` — React + Vite + TypeScript frontend
- `services/game-api/` — Go + Gin backend API
- `docker-compose.yml` — Postgres 16

## Build & Run

### Backend
```
cd services/game-api
go build ./cmd/api/
go run ./cmd/api/
```

### Frontend
```
cd apps/web
npm install
npm run dev
```

### Database
```
docker compose up -d postgres
```

Migrations (Goose, run by hand after pulling; needed before starting the API):
```
cd services/game-api
goose -dir internal/db/migrations postgres "postgres://referee:referee@localhost:5432/referee_loop?sslmode=disable" up
```

## Stack decisions
- **Frontend:** React + Vite (not Next.js), TypeScript, Tailwind CSS
- **Backend:** Go + Gin (not Chi/Echo)
- **Database:** Postgres 16 + pgx, Goose for migrations
- **LLM:** OpenAI initially, via provider interface for swappability (narration/dialogue only)
- **Decisions:** Jev (`jev-1.16.0`, TypeSafe AI) classifies intent and difficulty; Go adjudicates. See `decision-engine-jev.md`
- **Architecture:** Modular monolith, not microservices

## Code conventions
- Go: idiomatic, `internal/` for private packages, domain types in `internal/domain/`
- TypeScript: strict mode, functional components
- No ORMs — raw SQL or SQLC
- JSONB for flexible game-specific fields in Postgres
- Append-only event log for all turn outcomes

## Key architectural rule
> Narration happens AFTER adjudication, dice, and state mutation. The LLM may decorate reality. It may not be the sole authority on reality.
