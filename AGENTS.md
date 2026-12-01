# AGENTS.md — LaunchPAD working standards

Read this before changing code. Stack: Go + Postgres + UDS backend, Svelte + TypeScript + Tailwind v4 + ECharts frontend, SSE for live updates.

## Scope guard

Projects-only: LaunchPAD DB row + GitHub repo + server dir. Do NOT touch users/SSH/sandbox, web/SSL/proxy, DB-engine provisioning, runtime installs.

## Branches + commits + PRs

- One branch per logical bulk, PR into `main`, squash-merge. No direct pushes to `main`.
- Conventional commits: `feat|fix|chore|docs|refactor|test(scope): subject`. Scope = `backend`, `frontend`, `db`, `docs`.
- Force-push only to rewrite a mistake on an unreviewed branch; use `--force-with-lease`. Never rewrite `main` without asking.
- Never commit secrets (`.pem`, tokens, `.env`) or local notes (`chat.md` — gitignored).

## Backend (Go)

- Layout: `backend/cmd/server`, `backend/internal/<config,http,projects,github,orchestrator,sse,uds>`.
- Config only via env (see `.env.example`); no hardcoded paths/ports/creds.
- Before push: `cd backend && gofmt -l . && go vet ./... && go test ./...`. `golangci-lint run` when installed (config: `.golangci.yml`).
- Tests: table-driven `*_test.go` next to code; cover every new handler/orchestrator path incl. error + rollback paths.

## Frontend (Svelte + TS)

- `cd frontend && npm run check && npm run build`. Format: `npx prettier --write .` (config: `frontend/.prettierrc`).
- Keep components small; API + SSE client code lives in `src/lib`.

## DB

- Postgres. Migrations are plain SQL in `db/migrations/` named `NNNN_description.up.sql` / `.down.sql`. Every migration must have a down file. Never edit an applied migration — add a new one.

## Docs

- Index: [`docs/README.md`](./docs/README.md). Decisions: [`docs/adr/`](./docs/adr/) (see ADR-001…006). Update the index when adding docs.
