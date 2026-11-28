<script lang="ts">
  import type { Component } from 'svelte';
  import TopBar from './lib/components/TopBar.svelte';
  import { router } from './lib/router.svelte';
  import { store } from './lib/stores/mockStore.svelte';

  let ActiveView = $state<Component | null>(null);

  const loaders: Record<string, () => Promise<{ default: Component }>> = {
    dashboard: () => import('./routes/DashboardView.svelte'),
    roadmaps: () => import('./routes/RoadmapsView.svelte'),
    courses: () => import('./routes/CatalogView.svelte'),
    courseDetail: () => import('./routes/CourseDetailView.svelte'),
    practice: () => import('./routes/CatalogView.svelte'),
    workspace: () => import('./routes/WorkspaceView.svelte'),
    exams: () => import('./routes/ExamView.svelte'),
    classrooms: () => import('./routes/ClassroomsView.svelte'),
    playground: () => import('./routes/PlaygroundView.svelte'),
    blog: () => import('./routes/BlogView.svelte'),
    leaderboard: () => import('./routes/LeaderboardView.svelte'),
    settings: () => import('./routes/SettingsView.svelte'),
    admin: () => import('./routes/AdminView.svelte'),
    login: () => import('./routes/LoginView.svelte')
  };

  $effect(() => {
    const { section, param } = router.current;
    const isConnected = store.backendStatus === 'connected';
    const checked = store.authChecked;
    const authed = store.authenticatedUser !== null;

    if (isConnected && !checked) {
      ActiveView = null;
      return;
    }

    let key = section === 'courses' && param ? 'courseDetail' : section;
    if (isConnected && !authed) {
      key = 'login';
    } else if (isConnected && key === 'admin' && store.role !== 'instructor') {
      key = 'dashboard';
    }

    const load = loaders[key] ?? loaders.dashboard;
    let cancelled = false;
    void load().then((mod) => {
      if (!cancelled) ActiveView = mod.default;
    });
    return () => {
      cancelled = true;
    };
  });
</script>

<div class="app-root">
  <TopBar />

  <main class="app-main">
    {#if store.backendStatus === 'connected' && !store.authChecked}
      <div class="loading-shell font-mono text-xs">Checking session...</div>
    {:else if ActiveView}
      <ActiveView />
    {:else}
      <div class="loading-shell font-mono text-xs">Loading workbench view...</div>
    {/if}
  </main>
</div>

<style>
  .app-root {
    min-block-size: 100dvh;
    display: flex;
    flex-direction: column;
  }

  .app-main {
    flex: 1;
    min-block-size: 0;
  }

  .loading-shell {
    padding: 1.5rem;
    color: var(--text-muted);
  }
</style>
