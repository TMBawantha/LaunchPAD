# ADR-002: Svelte + TypeScript + Tailwind frontend

- Status: accepted
- Date: 2026-12-01

## Context

Internal ops GUI: project list, create form, detail with deploy status, charts. Small surface, needs speed over ecosystem size.

## Decision

Svelte + TypeScript (Vite), Tailwind CSS v4 via `@tailwindcss/vite`, Apache ECharts for charts.

## Consequences

- Small bundles, fast iteration. Prettier with `prettier-plugin-svelte`; `npm run check` gates types.
- Team must know Svelte idioms (runes) instead of React.
