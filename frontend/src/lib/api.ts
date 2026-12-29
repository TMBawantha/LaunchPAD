/** Backend API client for the V1 register+list slice. */

export interface Project {
  id: string;
  displayName: string;
  repoName: string;
  serverPath: string;
  status: string;
  createdAt: string;
}

export interface FieldError {
  field: string;
  message: string;
}

export class ValidationError extends Error {
  fields: FieldError[];
  constructor(fields: FieldError[]) {
    super('Invalid project input');
    this.fields = fields;
  }
}

/** Lists registered projects. */
export async function listProjects(options?: { signal?: AbortSignal }): Promise<Project[]> {
  const res = await fetch('/api/projects', { signal: options?.signal });
  if (!res.ok) {
    const data = await res.json().catch(() => null);
    options?.signal?.throwIfAborted();
    throw new Error(data?.message ?? `List failed: ${res.status}`);
  }
  const data = await res.json();
  return data.projects ?? [];
}

/** Registers a project. Throws ValidationError on 400 with field errors. */
export async function createProject(input: {
  displayName: string;
  repoName: string;
  serverPath: string;
}): Promise<Project> {
  const res = await fetch('/api/projects', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  });
  const data = await res.json().catch(() => ({}));
  if (res.status === 400 && Array.isArray(data.fields)) {
    throw new ValidationError(data.fields);
  }
  if (!res.ok) {
    throw new Error(data.message ?? `Create failed: ${res.status}`);
  }
  return data as Project;
}

export interface HealthStatus {
  ok: boolean;
}

/** Returns true when the backend answers GET /healthz within the timeout. */
export async function fetchHealth(timeoutMs = 3000): Promise<boolean> {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), timeoutMs);
  try {
    const res = await fetch('/healthz', { signal: ctrl.signal });
    return res.ok;
  } catch {
    return false;
  } finally {
    clearTimeout(timer);
  }
}
