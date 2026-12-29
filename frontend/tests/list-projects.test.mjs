import assert from 'node:assert/strict';
import test from 'node:test';
import { listProjects } from '../src/lib/api.ts';

test('forwards cancellation to the projects request', async (t) => {
  const controller = new AbortController();
  t.mock.method(globalThis, 'fetch', (url, { signal }) => {
    assert.equal(url, '/api/projects');
    assert.equal(signal, controller.signal);
    return new Promise((_, reject) => {
      signal.addEventListener('abort', () => reject(signal.reason), { once: true });
    });
  });
  const pending = listProjects({ signal: controller.signal });
  controller.abort();
  await assert.rejects(pending, { name: 'AbortError' });
});

test('uses the server message and falls back for non-JSON errors', async (t) => {
  const responses = [
    Response.json({ message: 'Store unavailable' }, { status: 503 }),
    new Response('Bad gateway', { status: 502 }),
  ];
  t.mock.method(globalThis, 'fetch', async () => responses.shift());
  await assert.rejects(listProjects(), { message: 'Store unavailable' });
  await assert.rejects(listProjects(), { message: 'List failed: 502' });
});
