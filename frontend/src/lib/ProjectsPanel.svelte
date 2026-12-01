<script lang="ts">
  let showForm = $state(false);
</script>

<section class="panel">
  <div class="panel-head">
    <div>
      <h2>Projects</h2>
      <p>One project → one repo → stage + production environments.</p>
    </div>
    <button type="button" class="primary" onclick={() => (showForm = true)}>New project</button>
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
          <input type="text" name="name" placeholder="goko" autocomplete="off" />
        </label>
        <label>
          Server path
          <input type="text" name="path" placeholder="/var/www/projects/goko" autocomplete="off" />
        </label>
        <label>
          Runtime
          <select name="runtime">
            <option value="node">Node.js</option>
            <option value="php">PHP</option>
            <option value="go">Go</option>
            <option value="python">Python</option>
            <option value="static">Static site</option>
          </select>
        </label>
        <label>
          Domain <span class="optional">(optional)</span>
          <input type="text" name="domain" placeholder="goko.example.com" autocomplete="off" />
        </label>
        <p class="note">Project creation API is not wired yet — this form is a preview.</p>
        <div class="actions">
          <button type="button" onclick={() => (showForm = false)}>Close</button>
          <button type="button" class="primary" disabled title="Coming soon">
            Create (coming soon)
          </button>
        </div>
      </div>
    </div>
  {/if}

  <div class="empty">
    <p class="empty-title">No projects yet</p>
    <p>Create your first project to provision a repo, directories, and environments.</p>
  </div>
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
  .modal input,
  .modal select {
    padding: 8px 10px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--text-h);
    font-size: 15px;
  }
  .optional {
    color: var(--text);
    font-weight: 400;
  }
  .note {
    font-size: 13px;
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
