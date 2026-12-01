<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchHealth } from './api';

  let backendUp: boolean | null = $state(null);

  onMount(async () => {
    backendUp = await fetchHealth();
  });
</script>

<header class="topbar">
  <div class="brand">
    <span class="logo" aria-hidden="true">▲</span>
    <span class="name">LaunchPAD</span>
    <span class="env">local</span>
  </div>
  <div class="status">
    <span
      class="dot"
      class:up={backendUp === true}
      class:down={backendUp === false}
      title={backendUp === null
        ? 'Checking backend…'
        : backendUp
          ? 'Backend reachable'
          : 'Backend unreachable'}
    ></span>
    <span class="status-text">
      {backendUp === null ? 'Checking…' : backendUp ? 'Backend up' : 'Backend down'}
    </span>
  </div>
</header>

<style>
  .topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 28px;
    border-bottom: 1px solid var(--border);
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .logo {
    color: var(--accent);
    font-size: 20px;
  }
  .name {
    font-weight: 650;
    font-size: 19px;
    color: var(--text-h);
    letter-spacing: -0.2px;
  }
  .env {
    font-size: 12px;
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid var(--border);
    color: var(--text);
  }
  .status {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
  }
  .dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--border);
  }
  .dot.up {
    background: #16a34a;
  }
  .dot.down {
    background: #dc2626;
  }
</style>
