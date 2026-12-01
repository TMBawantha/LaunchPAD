package config

import "os"

type Config struct {
	Port           string
	DatabaseURL    string
	ProjectsRoot   string
	UDSSocketPath  string
	PublicBasePath string
}

func Load() Config {
	return Config{
		Port:           envOr("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		ProjectsRoot:   envOr("PROJECTS_ROOT", "/var/www/projects"),
		UDSSocketPath:  envOr("UDS_SOCKET_PATH", "/run/launchpad/backend.sock"),
		PublicBasePath: envOr("PUBLIC_BASE_PATH", "/"),
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
