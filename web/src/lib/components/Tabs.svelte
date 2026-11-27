<script lang="ts">
  import type { Snippet } from 'svelte';

  export interface TabItem {
    id: string;
    label: string;
    badge?: string;
  }

  interface Props {
    idPrefix: string;
    ariaLabel: string;
    tabs: TabItem[];
    activeId: string;
    onchange: (id: string) => void;
    panel: Snippet<[string]>;
  }

  let { idPrefix, ariaLabel, tabs, activeId, onchange, panel }: Props = $props();

  let buttonRefs = $state<Record<string, HTMLButtonElement | null>>({});

  function selectTab(id: string): void {
    onchange(id);
    const btn = buttonRefs[id];
    btn?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }

  function onKeyDown(event: KeyboardEvent, index: number): void {
    if (tabs.length === 0) return;
    let nextIndex = -1;
    if (event.key === 'ArrowRight') nextIndex = (index + 1) % tabs.length;
    else if (event.key === 'ArrowLeft') nextIndex = (index - 1 + tabs.length) % tabs.length;
    else if (event.key === 'Home') nextIndex = 0;
    else if (event.key === 'End') nextIndex = tabs.length - 1;

    if (nextIndex >= 0) {
      event.preventDefault();
      const target = tabs[nextIndex];
      selectTab(target.id);
      buttonRefs[target.id]?.focus();
    }
  }
</script>

<div class="tabs-shell">
  <div
    class="tabs-bar"
    role="tablist"
    aria-label={ariaLabel}
    {...({ focusgroup: 'tablist nomemory' } as Record<string, unknown>)}
  >
    {#each tabs as tab, idx (tab.id)}
      {@const selected = tab.id === activeId}
      <button
        bind:this={buttonRefs[tab.id]}
        type="button"
        role="tab"
        id={`${idPrefix}-tab-${tab.id}`}
        aria-selected={selected ? 'true' : 'false'}
        tabindex={selected ? 0 : -1}
        {...({ focusgroupstart: selected ? '' : undefined } as Record<string, unknown>)}
        onclick={() => selectTab(tab.id)}
        onkeydown={(e) => onKeyDown(e, idx)}
      >
        <span>{tab.label}</span>
        {#if tab.badge}
          <span class="tab-badge font-mono">{tab.badge}</span>
        {/if}
      </button>
    {/each}
  </div>

  {#each tabs as tab (tab.id)}
    {@const selected = tab.id === activeId}
    <div
      role="tabpanel"
      id={`${idPrefix}-panel-${tab.id}`}
      aria-labelledby={`${idPrefix}-tab-${tab.id}`}
      hidden={!selected}
      tabindex={selected ? 0 : undefined}
      class="tab-panel scroller"
    >
      {#if selected}
        <div class="tab-panel-inner">
          {@render panel(tab.id)}
        </div>
      {/if}
    </div>
  {/each}
</div>

<style>
  .tabs-shell {
    display: flex;
    flex-direction: column;
    block-size: 100%;
    min-block-size: 0;
  }

  .tab-panel {
    flex: 1;
    overflow: auto;
    min-block-size: 0;
  }

  .tab-badge {
    margin-inline-start: 0.35rem;
    padding: 0 0.3rem;
    border-radius: 3px;
    background: var(--bg-canvas);
    border: 1px solid var(--border);
    font-size: 10.5px;
    color: var(--text-muted);
  }
</style>
