-- LaunchPAD V1 micro-slice: project register + list.
-- Identity + inputs only; provisioning columns land in later migrations.
CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  repo_name TEXT NOT NULL UNIQUE,
  server_path TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending', 'Provisioning', 'Active', 'Failed')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
