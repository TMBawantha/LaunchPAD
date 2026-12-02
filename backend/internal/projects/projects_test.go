package projects

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name       string
		display    string
		repo       string
		path       string
		wantFields []string
	}{
		{name: "valid", display: "My Project", repo: "my-project", path: "/var/www/projects/my-project"},
		{name: "blank display", display: "  ", repo: "my-project", path: "/srv/p", wantFields: []string{"displayName"}},
		{name: "long display", display: strings.Repeat("x", 129), repo: "my-project", path: "/srv/p", wantFields: []string{"displayName"}},
		{name: "bad repo uppercase", display: "P", repo: "MyRepo", path: "/srv/p", wantFields: []string{"repoName"}},
		{name: "bad repo single char", display: "P", repo: "a", path: "/srv/p", wantFields: []string{"repoName"}},
		{name: "relative path", display: "P", repo: "ok-name", path: "srv/p", wantFields: []string{"serverPath"}},
		{name: "root path", display: "P", repo: "ok-name", path: "/", wantFields: []string{"serverPath"}},
		{name: "dotdot path", display: "P", repo: "ok-name", path: "/srv/../etc", wantFields: []string{"serverPath"}},
		{name: "all bad", display: "", repo: "BAD", path: "x", wantFields: []string{"displayName", "repoName", "serverPath"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verr := Validate(tc.display, tc.repo, tc.path)
			if len(tc.wantFields) == 0 {
				if verr != nil {
					t.Fatalf("expected valid, got %v", verr)
				}
				return
			}
			if verr == nil {
				t.Fatalf("expected fields %v, got valid", tc.wantFields)
			}
			got := map[string]bool{}
			for _, f := range verr.Fields {
				got[f.Field] = true
			}
			for _, w := range tc.wantFields {
				if !got[w] {
					t.Errorf("missing field error %q in %v", w, verr.Fields)
				}
			}
		})
	}
}

func TestMemoryStoreCreateGetList(t *testing.T) {
	s := NewMemoryStore()
	a, err := s.Create("Alpha", "alpha", "/srv/alpha")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if a.Status != "Pending" || a.ID == "" {
		t.Fatalf("unexpected project: %+v", a)
	}
	if _, err := s.Create("Beta", "alpha", "/srv/beta"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate repo: want ErrConflict, got %v", err)
	}
	if _, err := s.Create("Beta", "beta", "/srv/alpha"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate path: want ErrConflict, got %v", err)
	}
	if _, err := s.Create("", "BAD", "x"); err == nil {
		t.Fatal("invalid input: want error, got nil")
	}
	got, err := s.Get(a.ID)
	if err != nil || got.RepoName != "alpha" {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err := s.Get("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: want ErrNotFound, got %v", err)
	}
	if list := s.List(); len(list) != 1 {
		t.Fatalf("list: want 1, got %d", len(list))
	}
}
