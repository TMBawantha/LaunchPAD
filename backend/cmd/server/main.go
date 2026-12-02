package main

import (
	"log"
	"net/http"

	"launchpad-backend/internal/config"
	lhttp "launchpad-backend/internal/http"
	"launchpad-backend/internal/projects"
)

func main() {
	cfg := config.Load()
	mux := http.NewServeMux()
	// MemoryStore backs local dev; Postgres wiring lands in the db bulk.
	lhttp.Routes(mux, projects.NewMemoryStore())
	addr := ":" + cfg.Port
	log.Printf("launchpad-backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
