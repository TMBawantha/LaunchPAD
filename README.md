# LaunchPAD

LaunchPAD is a self-hosted panel for managing our projects in one place.

Creating a project here does three things at once: it saves the project in the
database, creates the GitHub repo, and creates the folder on the server. All
three stay linked, so you can see every project, its repo, and its deploy
status from one screen instead of jumping between tools.

Deploy progress and logs stream live into the UI, and there's a small stats
view with charts on project and deployment activity.

## Run it

```bash
cp .env.example .env
make test
cd backend && go run ./cmd/server    # API on :8080
cd frontend && npm install && npm run dev   # UI on :5173
```

Read `AGENTS.md` before changing code.
