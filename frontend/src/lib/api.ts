/** Backend API client. Add endpoint functions here as the backend grows. */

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
