<script>
  import TopBar from './lib/TopBar.svelte';
  import ProjectsPanel from './lib/ProjectsPanel.svelte';
  import ActivityPanel from './lib/ActivityPanel.svelte';
  import FooterLinks from './lib/FooterLinks.svelte';
</script>

<TopBar />

<main>
  <h1>Project console</h1>
  <p class="lede">
    Create projects, track stage and production, and watch every provisioning step.
  </p>
  <ProjectsPanel />
  <ActivityPanel />
</main>

<FooterLinks />
