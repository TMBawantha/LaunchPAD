# LaunchPAD

LaunchPAD is a self-hosted panel for managing our projects in one place.

Creating a project here does three things at once: it saves the project in the
database, creates the GitHub repo, and creates the folder on the server. All
three stay linked, so you can see every project, its repo, and its deploy
status from one screen instead of jumping between tools.

Deploy progress and logs stream live into the UI, and there's a small stats
view with charts on project and deployment activity.

## Local setup

Use Go, Node.js with npm, PostgreSQL and Make. Review the [architecture notes](docs/README.md) before connecting a GitHub App. Use a test account and an isolated directory because project creation writes to external systems.

1. Copy `.env.example` to `.env` and configure local values. Keep secrets out of Git.
2. Run `make test` from the repository root.
3. In one terminal run `cd backend && go run ./cmd/server` for the API on port 8080.
4. In a second terminal run `cd frontend && npm install && npm run dev` and open the URL it prints.

Read [the working standards](AGENTS.md) before changing code.

## Community

[Open an issue](https://github.com/TMBawantha/LaunchPAD/issues/new/choose) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Report a vulnerability privately](SECURITY.md)

## License

[MIT](LICENSE)
