// @vitest-environment jsdom
import { mount, unmount, flushSync } from 'svelte';
import { afterEach, expect, test, vi } from 'vitest';
import Panel from '../src/lib/ProjectsPanel.svelte';

// LaunchPAD QA fixture, stale_get_after_create and retry_after_503
const alpha = {
  id: 'prj-0001', displayName: 'Alpha', repoName: 'alpha',
  serverPath: '/srv/alpha', status: 'Pending', createdAt: '2026-12-27T04:00:00Z',
};
let panel;
function start(fetch) {
  vi.stubGlobal('fetch', fetch);
  panel = mount(Panel, { target: document.body });
  flushSync();
}
afterEach(async () => {
  await unmount(panel);
  vi.unstubAllGlobals();
});

test('a late empty list preserves a newly created project', async () => {
  const pending = Promise.withResolvers();
  const fetch = vi.fn().mockReturnValueOnce(pending.promise)
    .mockResolvedValueOnce(Response.json(alpha, { status: 201 }));
  start(fetch);
  expect(document.body.textContent).toContain('Loading projects');
  expect(document.body.textContent).not.toContain('No projects yet');
  document.querySelector('.panel-head button').click();
  flushSync();
  const values = [alpha.displayName, alpha.repoName, alpha.serverPath];
  document.querySelectorAll('input').forEach((input, i) => {
    input.value = values[i];
    input.dispatchEvent(new Event('input'));
  });
  document.querySelector('.modal button.primary').click();
  await vi.waitFor(() => expect(document.querySelector('.list strong')?.textContent).toBe('Alpha'));
  expect(fetch.mock.calls[1][1].method).toBe('POST');
  expect(document.querySelector('[role=dialog]')).toBeNull();
  pending.resolve(Response.json({ projects: [] }));
  await new Promise(resolve => setTimeout(resolve, 0));
  expect(document.querySelector('.list strong')?.textContent).toBe('Alpha');
});

test('retry clears a 503 and loads the project list', async () => {
  const fetch = vi.fn().mockResolvedValueOnce(new Response(null, { status: 503 }))
    .mockResolvedValueOnce(Response.json({ projects: [alpha] }));
  start(fetch);
  await vi.waitFor(() => expect(document.body.textContent).toContain('503'));
  document.querySelector('.err + button').click();
  await vi.waitFor(() => expect(document.body.textContent).toContain('Alpha'));
  expect(fetch.mock.calls).toEqual([['/api/projects'], ['/api/projects']]);
  expect(document.querySelector('.err')).toBeNull();
});
