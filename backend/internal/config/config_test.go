package config

import (
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("PROJECTS_ROOT", "")
	t.Setenv("UDS_SOCKET_PATH", "")

	cfg := Load()
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.ProjectsRoot == "" || cfg.UDSSocketPath == "" {
		t.Fatalf("defaults must not be empty: %+v", cfg)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://example/db")
	t.Setenv("PUBLIC_BASE_PATH", "/custom/base")

	cfg := Load()
	if cfg.Port != "9090" {
		t.Fatalf("Port = %q, want 9090", cfg.Port)
	}
	if cfg.DatabaseURL != "postgres://example/db" {
		t.Fatalf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.PublicBasePath != "/custom/base" {
		t.Fatalf("PublicBasePath = %q, want /custom/base", cfg.PublicBasePath)
	}
}

func TestLoadPublicBasePathDefault(t *testing.T) {
	t.Setenv("PUBLIC_BASE_PATH", "")

	cfg := Load()
	if cfg.PublicBasePath != "/" {
		t.Fatalf("PublicBasePath = %q, want /", cfg.PublicBasePath)
	}
}
