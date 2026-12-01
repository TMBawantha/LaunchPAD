# ADR-004: GitHub App for repo provisioning

- Status: accepted
- Date: 2026-12-01

## Context

Creating repos needs automation without personal tokens. Private org repos only.

## Decision

One private GitHub App (`GITHUB_APP_ID`, `.pem`, `GITHUB_INSTALLATION_ID`): backend mints JWT → installation token → creates empty private repos. All logic encapsulated in the `github` package; webhooks deferred to the deploy phase.

## Consequences

- No user tokens in the system; least-privilege repo creation.
- `.pem` and tokens are secrets — env/volume only, never logged or committed.
