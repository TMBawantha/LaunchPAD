import { afterEach, expect, test, vi } from 'vitest';
import { fetchHealth } from '../src/lib/api';

afterEach(() => vi.unstubAllGlobals());

test.each([[200, true], [503, false]])('health check handles HTTP %i', async (status, healthy) => {
  const fetch = vi.fn().mockResolvedValue(new Response(null, { status }));
  vi.stubGlobal('fetch', fetch);

  await expect(fetchHealth()).resolves.toBe(healthy);
  expect(fetch).toHaveBeenCalledWith('/healthz', { signal: expect.any(AbortSignal) });
});
