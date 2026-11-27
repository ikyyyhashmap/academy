<script lang="ts">
  import type { Component } from 'svelte';
  import { PaneGroup, Pane, PaneResizer } from 'paneforge';
  import type { Unit, UnitMode } from '../lib/types/domain';
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import { isMobileLayout } from '../lib/utils/media.svelte';
  import LessonPane from '../lib/components/LessonPane.svelte';
  import Tabs from '../lib/components/Tabs.svelte';
  import Icon from '../lib/components/Icon.svelte';

  const slug = $derived(router.current.param ?? store.units[0].slug);
  const unit = $derived(store.getUnit(slug) ?? store.units[0]);

  let mobileTab = $state<'lesson' | 'runner'>('lesson');
  let ModeComponent = $state<Component<{ unit: Unit }> | null>(null);

  const modeLoaders: Record<UnitMode, () => Promise<{ default: Component<{ unit: Unit }> }>> = {
    code: () => import('../lib/components/workspace/CodeWorkspace.svelte'),
    ctf: () => import('../lib/components/workspace/LabWorkspace.svelte'),
    network: () => import('../lib/components/workspace/NetworkWorkspace.svelte')
  };

  $effect(() => {
    const mode = unit.mode;
    let cancelled = false;
    ModeComponent = null;
    void modeLoaders[mode]().then((mod) => {
      if (!cancelled) ModeComponent = mod.default;
    });
    return () => {
      cancelled = true;
    };
  });
</script>

<div class="workspace-shell">
  <div class="workspace-subbar">
    <div class="flex items-center gap-2.5 min-w-0">
      <a
        href="/courses"
        onclick={(e) => handleNavClick(e, '/courses')}
        class="btn btn-ghost text-xs"
      >
        <span>Catalog</span>
      </a>
      <Icon name="chevron-right" size={13} class="text-[var(--text-muted)] shrink-0" />
      <h1 class="text-sm font-semibold m-0 truncate">{unit.title}</h1>
      {#if store.solvedUnits[unit.slug]}
        <span class="badge badge-pass font-mono">
          <Icon name="check" size={11} />
          <span>Solved</span>
        </span>
      {/if}
    </div>

    <div class="w-full sm:w-auto shrink-0">
      <label for="unit-switcher" class="sr-only">Switch workspace unit</label>
      <select
        id="unit-switcher"
        class="field-input font-mono text-xs w-full sm:w-auto"
        value={unit.slug}
        onchange={(e) => router.navigate(`/workspace/${e.currentTarget.value}`)}
      >
        {#each store.units as u (u.slug)}
          <option value={u.slug}>[{u.mode}] {u.title}</option>
        {/each}
      </select>
    </div>
  </div>

  <div class="workspace-panes">
    {#if isMobileLayout.matches}
      <Tabs
        idPrefix="ws-mobile"
        ariaLabel="Workspace View"
        tabs={[
          { id: 'lesson', label: 'Lesson' },
          { id: 'runner', label: unit.mode === 'code' ? 'Code Editor' : unit.mode === 'ctf' ? 'Lab & Flag' : 'Topology & CLI' }
        ]}
        activeId={mobileTab}
        onchange={(id) => {
          mobileTab = id as 'lesson' | 'runner';
        }}
      >
        {#snippet panel(tabId)}
          {#if tabId === 'lesson'}
            <LessonPane {unit} />
          {:else if ModeComponent}
            <div class="mobile-runner-box">
              <ModeComponent {unit} />
            </div>
          {:else}
            <div class="p-4 font-mono text-xs text-[var(--text-muted)]">
              Loading {unit.mode} runner surface...
            </div>
          {/if}
        {/snippet}
      </Tabs>
    {:else}
      <PaneGroup direction="horizontal" autoSaveId="academy-workspace-split">
        <Pane defaultSize={40} minSize={24}>
          <LessonPane {unit} />
        </Pane>

        <PaneResizer class="resizer-v" />

        <Pane defaultSize={60} minSize={30}>
          {#if ModeComponent}
            <ModeComponent {unit} />
          {:else}
            <div class="p-4 font-mono text-xs text-[var(--text-muted)]">
              Loading {unit.mode} runner surface...
            </div>
          {/if}
        </Pane>
      </PaneGroup>
    {/if}
  </div>
</div>

<style>
  .workspace-shell {
    display: flex;
    flex-direction: column;
    block-size: calc(100dvh - 44px);
    min-block-size: 520px;
  }

  .workspace-subbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.4rem 0.75rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-surface);
  }

  .workspace-subbar select {
    max-inline-size: min(100%, 260px);
  }

  .mobile-runner-box {
    block-size: calc(100dvh - 150px);
    min-block-size: 420px;
  }

  .workspace-panes {
    flex: 1;
    min-block-size: 0;
  }

  :global(.resizer-v) {
    inline-size: 5px;
    background: var(--border);
    cursor: col-resize;
  }

  :global(.resizer-v:hover) {
    background: var(--accent);
  }
</style>
