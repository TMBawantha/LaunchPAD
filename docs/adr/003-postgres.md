# ADR-003: Postgres as system store

- Status: accepted
- Date: 2026-12-01

## Context

LaunchPAD is the source of truth linking project ID, GitHub repo ID, server path, runtime, deploy state.

## Decision

Postgres, plain-SQL migrations in `db/migrations/` (`NNNN_name.up/down.sql`). Store the GitHub **repo ID** (not just name) so renames don't break links.

## Consequences

- Reliable relational model; needs a Postgres instance per environment (`DATABASE_URL`).
- Never edit applied migrations; always add a new one with a down file.
