package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"launchpad-backend/internal/projects"
)

func newTestMux() (*http.ServeMux, projects.Store) {
	mux := http.NewServeMux()
	store := projects.NewMemoryStore()
	Routes(mux, store)
	return mux, store
}

func TestProjectsRoundTrip(t *testing.T) {
	mux, _ := newTestMux()

	// Create valid.
	req := httptest.NewRequest(http.MethodPost, "/api/projects",
		strings.NewReader(`{"displayName":"Alpha","repoName":"alpha","serverPath":"/srv/alpha"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: want 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	id, _ := created["id"].(string)
	if id == "" || created["status"] != "Pending" {
		t.Fatalf("unexpected created: %v", created)
	}

	// Create invalid -> 400 with field errors.
	req = httptest.NewRequest(http.MethodPost, "/api/projects",
		strings.NewReader(`{"displayName":"","repoName":"BAD","serverPath":"x"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid: want 400, got %d", rec.Code)
	}
	var verr map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &verr)
	if fields, _ := verr["fields"].([]any); len(fields) != 3 {
		t.Fatalf("want 3 field errors, got %v", verr)
	}

	// Duplicate repo -> 409.
	req = httptest.NewRequest(http.MethodPost, "/api/projects",
		strings.NewReader(`{"displayName":"Other","repoName":"alpha","serverPath":"/srv/other"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("conflict: want 409, got %d", rec.Code)
	}

	// Malformed JSON -> 400.
	req = httptest.NewRequest(http.MethodPost, "/api/projects", strings.NewReader(`{oops`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed: want 400, got %d", rec.Code)
	}

	// List shows the one project.
	req = httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var list struct {
		Projects []map[string]any `json:"projects"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Projects) != 1 {
		t.Fatalf("list: want 1, got %d", len(list.Projects))
	}

	// Get by id, then 404.
	req = httptest.NewRequest(http.MethodGet, "/api/projects/"+id, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get: want 200, got %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/projects/nope", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing: want 404, got %d", rec.Code)
	}

	// Wrong method.
	req = httptest.NewRequest(http.MethodDelete, "/api/projects", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method: want 405, got %d", rec.Code)
	}
}

func TestCreateProjectRequestBody(t *testing.T) {
	const valid = `{"displayName":"Alpha","repoName":"alpha","serverPath":"/srv/alpha"}`
	atLimit := valid + strings.Repeat(" ", (1<<20)-len(valid))
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"trailing whitespace", valid + "\n\t ", http.StatusCreated},
		{"second object", valid + "\n{}", http.StatusBadRequest},
		{"trailing text", valid + " trailing", http.StatusBadRequest},
		{"at limit", atLimit, http.StatusCreated},
		{"over limit", atLimit + " ", http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux, store := newTestMux()
			req := httptest.NewRequest(http.MethodPost, "/api/projects", strings.NewReader(tc.body))
			req.ContentLength = -1 // The handler must enforce the limit while reading.
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("want %d, got %d (%s)", tc.want, rec.Code, rec.Body.String())
			}
			if tc.want != http.StatusCreated && len(store.List()) != 0 {
				t.Fatal("rejected request created a project")
			}
		})
	}
}
