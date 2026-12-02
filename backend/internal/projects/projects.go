package projects

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound  = errors.New("project not found")
	ErrConflict  = errors.New("project already exists")
	nameRe       = regexp.MustCompile(`^[a-z0-9][a-z0-9-_]{0,62}[a-z0-9]$`)
	reservedDirs = map[string]bool{".": true, "..": true}
)

// Project is the V1 register+list slice of a LaunchPAD project.
// Provisioning fields (GitHub ID, branches, runs) land in later bulks.
type Project struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"displayName"`
	RepoName    string    `json:"repoName"`
	ServerPath  string    `json:"serverPath"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

// FieldError reports one invalid input field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError carries per-field failures for the create form.
type ValidationError struct {
	Fields []FieldError `json:"fields"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid project input: %d field(s)", len(e.Fields))
}

// Validate checks create inputs before any resource changes.
func Validate(displayName, repoName, serverPath string) *ValidationError {
	var fields []FieldError
	if strings.TrimSpace(displayName) == "" {
		fields = append(fields, FieldError{Field: "displayName", Message: "display name is required"})
	} else if len(displayName) > 128 {
		fields = append(fields, FieldError{Field: "displayName", Message: "display name must be 128 characters or fewer"})
	}
	if !nameRe.MatchString(repoName) {
		fields = append(fields, FieldError{Field: "repoName", Message: "use 2-64 lowercase letters, digits, - or _"})
	}
	if err := validateServerPath(serverPath); err != nil {
		fields = append(fields, FieldError{Field: "serverPath", Message: err.Error()})
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func validateServerPath(p string) error {
	if !strings.HasPrefix(p, "/") {
		return errors.New("server path must be absolute")
	}
	if len(p) < 2 {
		return errors.New("server path must name a directory")
	}
	for _, seg := range strings.Split(p, "/") {
		if reservedDirs[seg] {
			return errors.New("server path must not contain . or ..")
		}
	}
	return nil
}

// Store persists registered projects. MemoryStore backs local dev;
// the Postgres implementation lands with the db wiring bulk.
type Store interface {
	Create(displayName, repoName, serverPath string) (Project, error)
	Get(id string) (Project, error)
	List() []Project
}

// MemoryStore is a concurrency-safe in-memory Store.
type MemoryStore struct {
	mu     sync.Mutex
	byID   map[string]Project
	byRepo map[string]string
	byPath map[string]string
	next   int
	now    func() time.Time
	newID  func(n int) string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID:   make(map[string]Project),
		byRepo: make(map[string]string),
		byPath: make(map[string]string),
		now:    time.Now,
		newID:  func(n int) string { return fmt.Sprintf("prj-%04d", n) },
	}
}

func (s *MemoryStore) Create(displayName, repoName, serverPath string) (Project, error) {
	if verr := Validate(displayName, repoName, serverPath); verr != nil {
		return Project{}, verr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byRepo[repoName]; ok {
		return Project{}, fmt.Errorf("%w: repo name %q", ErrConflict, repoName)
	}
	if _, ok := s.byPath[serverPath]; ok {
		return Project{}, fmt.Errorf("%w: server path %q", ErrConflict, serverPath)
	}
	s.next++
	p := Project{
		ID:          s.newID(s.next),
		DisplayName: strings.TrimSpace(displayName),
		RepoName:    repoName,
		ServerPath:  serverPath,
		Status:      "Pending",
		CreatedAt:   s.now().UTC(),
	}
	s.byID[p.ID] = p
	s.byRepo[repoName] = p.ID
	s.byPath[serverPath] = p.ID
	return p, nil
}

func (s *MemoryStore) Get(id string) (Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.byID[id]
	if !ok {
		return Project{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return p, nil
}

func (s *MemoryStore) List() []Project {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Project, 0, len(s.byID))
	for _, p := range s.byID {
		out = append(out, p)
	}
	return out
}
