.PHONY: dev test backend-test frontend-test frontend-check backend-lint frontend-format migrate-up

dev:
	@echo "backend + frontend run targets land with their services"

test: backend-test frontend-check

backend-test:
	cd backend && gofmt -l . && go vet ./... && go test ./...

backend-lint:
	cd backend && golangci-lint run ./...

frontend-check:
	cd frontend && npm run check && npm run build

frontend-format:
	cd frontend && npx prettier --write .

migrate-up:
	@echo "migrations runner TBD (bulk: db model)"
