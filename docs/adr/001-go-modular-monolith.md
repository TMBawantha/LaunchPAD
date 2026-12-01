# ADR-001: Go modular monolith for the backend

- Status: accepted
- Date: 2026-12-01

## Context

LaunchPAD provisions projects (DB row + GitHub repo + server dir) from one backend. Team is small; traffic is internal.

## Decision

One Go binary, modular monolith: `config`, `http`, `projects`, `github`, `orchestrator`, `sse`, `uds` packages behind an internal orchestrator. No separate agent service, no shell-script provisioning — plain `os.MkdirAll` and Go HTTP clients.

## Consequences

- Simple build/deploy, shared types, easy to extract a privileged agent later.
- Must keep module boundaries clean so a future split is cheap.
