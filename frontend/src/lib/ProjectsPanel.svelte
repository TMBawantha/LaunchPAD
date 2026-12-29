<script lang="ts">
  import { onMount } from 'svelte';
  import { listProjects, createProject, ValidationError, type Project } from './api';

  let showForm = $state(false);
  let projects = $state<Project[]>([]);
  let loading = $state(true);
  let loadError = $state('');
  let formError = $state('');
  let fieldErrors = $state<Record<string, string>>({});
  let saving = $state(false);

  let displayName = $state('');
  let repoName = $state('');
  let serverPath = $state('');

  async function load() {
    loading = true;
    try {
      loadError = '';
      const listed = await listProjects();
      // Keep projects created while the request was in flight.
      const ids = new Set(projects.map((p) => p.id));
      projects = [...listed.filter((p) => !ids.has(p.id)), ...projects];
    } catch (e) {
      if (projects.length) return;
      loadError = e instanceof Error ? e.message : 'Could not load projects';
    } finally {
      loading = false;
    }
  }

  function resetForm() {
    displayName = '';
    repoName = '';
    serverPath = '';
    formError = '';
    fieldErrors = {};
  }

  async function submit() {
    saving = true;
    formError = '';
    fieldErrors = {};
    try {
      const p = await createProject({ displayName, repoName, serverPath });
      loadError = '';
      projects = [...projects.filter((item) => item.id !== p.id), p];
      showForm = false;
      resetForm();
    } catch (e) {
      if (e instanceof ValidationError) {
        fieldErrors = Object.fromEntries(e.fields.map((f) => [f.field, f.message]));
      } else {
        formError = e instanceof Error ? e.message : 'Create failed';
      }
    } finally {
      saving = false;
    }
  }

  onMount(load);
</script>

<section class="panel">
  <div class="panel-head">
    <div>
      <h2>Projects</h2>
      <p>One project → one repo → stage + production environments.</p>
    </div>
    <button
      type="button"
      class="primary"
      onclick={() => {
        resetForm();
        showForm = true;
      }}
    >
      New project
    </button>
  </div>

  {#if showForm}
    <div
      class="modal-backdrop"
      role="presentation"
      onclick={() => (showForm = false)}
      onkeydown={(e) => {
        if (e.key === 'Escape') showForm = false;
      }}
    >
      <div
        class="modal"
        role="dialog"
        aria-modal="true"
        aria-label="New project"
        tabindex="-1"
        onclick={(e) => e.stopPropagation()}
        onkeydown={(e) => e.stopPropagation()}
      >
        <h3>New project</h3>
        <label>
          Project name
          <input type="text" bind:value={displayName} placeholder="my-project" autocomplete="off" />
          {#if fieldErrors.displayName}<span class="err">{fieldErrors.displayName}</span>{/if}
        </label>
        <label>
          Repository name
          <input type="text" bind:value={repoName} placeholder="my-project" autocomplete="off" />
          {#if fieldErrors.repoName}<span class="err">{fieldErrors.repoName}</span>{/if}
        </label>
        <label>
          Server path
          <input
            type="text"
            bind:value={serverPath}
            placeholder="/var/www/projects/my-project"
            autocomplete="off"
          />
          {#if fieldErrors.serverPath}<span class="err">{fieldErrors.serverPath}</span>{/if}
        </label>
        {#if formError}<p class="err">{formError}</p>{/if}
        <div class="actions">
          <button type="button" onclick={() => (showForm = false)}>Close</button>
          <button type="button" class="primary" disabled={saving} onclick={submit}>
            {saving ? 'Creating…' : 'Create'}
          </button>
        </div>
      </div>
    </div>
  {/if}

  {#if loadError}
    <p class="err">{loadError}</p>
    <button type="button" onclick={load}>Retry</button>
  {:else if loading && projects.length === 0}
    <p role="status">Loading projects…</p>
  {:else if projects.length === 0}
    <div class="empty">
      <p class="empty-title">No projects yet</p>
      <p>Create your first project to provision a repo, directories, and environments.</p>
    </div>
  {:else}
    <ul class="list">
      {#each projects as p (p.id)}
        <li>
          <strong>{p.displayName}</strong>
          <span class="meta">{p.repoName} · {p.serverPath}</span>
          <span class="status">{p.status}</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .panel {
    padding: 28px;
    text-align: left;
  }
  .panel-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 20px;
  }
  .primary {
    background: var(--accent);
    color: #fff;
    border: none;
    border-radius: 6px;
    padding: 8px 16px;
    font-size: 15px;
    cursor: pointer;
    white-space: nowrap;
  }
  .primary:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  .empty {
    border: 1px dashed var(--border);
    border-radius: 8px;
    padding: 40px 24px;
    text-align: center;
  }
  .empty-title {
    color: var(--text-h);
    font-weight: 600;
    margin-bottom: 6px;
  }
  .list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .list li {
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 12px 16px;
    display: flex;
    align-items: baseline;
    gap: 12px;
  }
  .meta {
    color: var(--text);
    font-size: 13px;
  }
  .status {
    margin-left: auto;
    font-size: 13px;
    color: var(--text-h);
  }
  .err {
    color: #c0392b;
    font-size: 13px;
  }
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.45);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 50;
  }
  .modal {
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 24px;
    width: 380px;
    max-width: calc(100vw - 48px);
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .modal h3 {
    margin: 0;
    color: var(--text-h);
  }
  .modal label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 14px;
  }
  .modal input {
    padding: 8px 10px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--text-h);
    font-size: 15px;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  .actions button:not(.primary) {
    background: transparent;
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 8px 16px;
    color: var(--text-h);
    cursor: pointer;
  }
</style>
