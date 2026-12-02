package http

import (
	"encoding/json"
	"net/http"

	"launchpad-backend/internal/projects"
)

func Routes(mux *http.ServeMux, store projects.Store) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "launchpad-backend"})
	})
	RegisterProjectRoutes(mux, store)
}
