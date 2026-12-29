# LaunchPAD

LaunchPAD is a self-hosted panel for managing our projects in one place.

## Current status (V1 local slice)

Use the Svelte ProjectsPanel or `/api/projects` to register and list projects.
The backend keeps records in memory (`MemoryStore`). Restarting the backend
clears all projects. Repository names and server paths are stored as metadata.

## Planned

Future versions will persist projects in PostgreSQL, create GitHub repositories
and provision server folders. Live deployment logs via SSE and activity charts
with ECharts are also planned.

## Local setup

Use Go, Node.js with npm and Make. See the [architecture notes](docs/README.md)
for the planned integrations.

1. Copy `.env.example` to `.env` and configure local values. Keep secrets out of Git.
2. Run `make test` from the repository root.
3. In one terminal run `cd backend && go run ./cmd/server` for the API on port 8080.
4. In a second terminal run `cd frontend && npm install && npm run dev` and open the URL it prints.

Read [the working standards](AGENTS.md) before changing code.

## Community

[Open an issue](https://github.com/TMBawantha/LaunchPAD/issues/new/choose) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Report a vulnerability privately](SECURITY.md)

## License

[MIT](LICENSE)
