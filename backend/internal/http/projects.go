package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"launchpad-backend/internal/projects"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, errCode, msg string) {
	writeJSON(w, code, map[string]string{"code": errCode, "message": msg})
}

// RegisterProjectRoutes adds the V1 register+list slice. Provisioning,
// auth, and SSE land in later bulks.
func RegisterProjectRoutes(mux *http.ServeMux, store projects.Store) {
	mux.HandleFunc("/api/projects", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"projects": store.List()})
		case http.MethodPost:
			var in struct {
				DisplayName string `json:"displayName"`
				RepoName    string `json:"repoName"`
				ServerPath  string `json:"serverPath"`
			}
			const maxBodyBytes = 1 << 20
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeErr(w, http.StatusRequestEntityTooLarge, "request_too_large", "request body exceeds 1 MiB")
				return
			}
			if err != nil || json.Unmarshal(body, &in) != nil {
				writeErr(w, http.StatusBadRequest, "bad_request", "request body must be JSON")
				return
			}
			p, err := store.Create(in.DisplayName, in.RepoName, in.ServerPath)
			if err != nil {
				var verr *projects.ValidationError
				switch {
				case errors.As(err, &verr):
					writeJSON(w, http.StatusBadRequest, map[string]any{"code": "validation_error", "fields": verr.Fields})
				case errors.Is(err, projects.ErrConflict):
					writeErr(w, http.StatusConflict, "conflict", err.Error())
				default:
					writeErr(w, http.StatusInternalServerError, "internal", "could not register project")
				}
				return
			}
			writeJSON(w, http.StatusCreated, p)
		default:
			writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET or POST")
		}
	})
	mux.HandleFunc("/api/projects/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET")
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/api/projects/")
		if id == "" || strings.Contains(id, "/") {
			writeErr(w, http.StatusNotFound, "not_found", "unknown project route")
			return
		}
		p, err := store.Get(id)
		if err != nil {
			if errors.Is(err, projects.ErrNotFound) {
				writeErr(w, http.StatusNotFound, "not_found", "project not found")
				return
			}
			writeErr(w, http.StatusInternalServerError, "internal", "could not load project")
			return
		}
		writeJSON(w, http.StatusOK, p)
	})
}
