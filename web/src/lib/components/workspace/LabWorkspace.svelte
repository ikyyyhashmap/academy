<script lang="ts">
  import type { Unit } from '../../types/domain';
  import { store } from '../../stores/mockStore.svelte';
  import TerminalTabs, { type TerminalTabSpec } from '../TerminalTabs.svelte';
  import Icon from '../Icon.svelte';

  interface Props {
    unit: Unit;
  }

  let { unit }: Props = $props();

  const session = $derived(store.getSession(unit));
  let tabs = $state<TerminalTabSpec[]>([]);
  let activeTabId = $state('');
  let lastUnitSlug = '';
  let flagInput = $state('');
  let flagFeedback = $state<{ ok: boolean; message: string } | null>(null);
  let copiedIp = $state(false);

  $effect(() => {
    if (unit.slug === lastUnitSlug) return;
    lastUnitSlug = unit.slug;
    const initial = unit.ctf?.initialTerminalTabs ?? [
      { id: 'ws-1', label: 'WebShell', deviceKind: 'linux-webshell', prompt: 'student@webshell:~$ ' }
    ];
    tabs = initial.map((t) => ({ ...t }));
    activeTabId = tabs[0].id;
    flagInput = '';
    flagFeedback = null;
  });

  function formatTtl(sec: number): string {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }

  function addShellTab(): void {
    const id = `ws-${Date.now().toString().slice(-4)}`;
    tabs = [
      ...tabs,
      {
        id,
        label: `WebShell #${tabs.length + 1}`,
        deviceKind: 'linux-webshell',
        prompt: 'student@webshell:~$ '
      }
    ];
    activeTabId = id;
  }

  function closeTab(id: string): void {
    if (tabs.length <= 1) return;
    tabs = tabs.filter((t) => t.id !== id);
    if (activeTabId === id) activeTabId = tabs[0].id;
  }

  async function copyTargetIp(): Promise<void> {
    try {
      await navigator.clipboard.writeText(session.targetIp);
      copiedIp = true;
      window.setTimeout(() => {
        copiedIp = false;
      }, 1200);
    } catch {
      // Ignore clipboard failure in headless preview
    }
  }

  async function handleFlagSubmit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    flagFeedback = await store.submitFlag(unit.slug, flagInput);
  }
</script>

<div class="lab-workspace">
  <div class="lab-bar">
    <div class="flex flex-wrap items-center gap-2">
      <span
        class="badge font-mono"
        class:badge-pass={session.status === 'running'}
        class:badge-warn={session.status === 'booting'}
      >
        {session.status.toUpperCase()}
      </span>

      {#if session.status === 'running'}
        <button type="button" class="btn font-mono text-xs" onclick={copyTargetIp} title="Copy Target IP">
          <span>Target: {session.targetIp}</span>
          <Icon name={copiedIp ? 'check' : 'copy'} size={12} />
        </button>
        <span class="badge font-mono tabular-nums">
          <Icon name="clock" size={12} />
          <span>TTL {formatTtl(session.ttlSeconds)}</span>
        </span>
      {/if}
    </div>

    <div class="flex items-center gap-1.5">
      {#if session.status === 'stopped'}
        <button type="button" class="btn btn-primary" onclick={() => store.startLab(unit.slug)}>
          <Icon name="play" size={13} />
          <span>Start Lab</span>
        </button>
      {:else}
        <button type="button" class="btn" onclick={() => store.extendLabTtl(unit.slug)} disabled={session.status !== 'running'}>
          <span>+30m</span>
        </button>
        <button type="button" class="btn" onclick={() => store.resetLab(unit.slug)} disabled={session.status === 'booting'}>
          <Icon name="rotate" size={13} />
          <span>Reset</span>
        </button>
        <button type="button" class="btn btn-danger" onclick={() => store.stopLab(unit.slug)}>
          <Icon name="square" size={12} />
          <span>Stop</span>
        </button>
      {/if}
    </div>
  </div>

  <div class="lab-terminal-area">
    {#if session.status === 'running'}
      <TerminalTabs
        unitSlug={unit.slug}
        {tabs}
        {activeTabId}
        onSelectTab={(id) => {
          activeTabId = id;
        }}
        onCloseTab={closeTab}
        onAddTab={addShellTab}
      />
    {:else}
      <div class="stopped-overlay">
        <Icon name="terminal" size={24} />
        <p class="text-sm font-medium m-0">
          {session.status === 'booting' ? 'Provisioning rootless Podman lab & nftables policy...' : 'Lab instance is stopped.'}
        </p>
        {#if session.status === 'stopped'}
          <button type="button" class="btn btn-primary" onclick={() => store.startLab(unit.slug)}>
            <Icon name="play" size={13} />
            <span>Spawn Lab Environment</span>
          </button>
        {/if}
      </div>
    {/if}
  </div>

  <form class="flag-bar" onsubmit={handleFlagSubmit}>
    <label for="flag-input" class="sr-only">Submit Dynamic Flag</label>
    <div class="flex items-center gap-2 flex-1 min-w-0">
      <Icon name="flag" size={14} class="text-[var(--accent)] shrink-0" />
      <input
        id="flag-input"
        type="text"
        class="field-input font-mono flex-1 min-w-0"
        placeholder={`${unit.ctf?.flagPrefix ?? 'FLAG{'}...}`}
        bind:value={flagInput}
      />
      <button type="submit" class="btn btn-primary">Submit Flag</button>
    </div>

    {#if flagFeedback}
      <div
        class="text-xs font-mono"
        class:text-[var(--status-pass)]={flagFeedback.ok}
        class:text-[var(--status-fail)]={!flagFeedback.ok}
        role="status"
      >
        {flagFeedback.message}
      </div>
    {:else if store.solvedUnits[unit.slug]}
      <div class="badge badge-pass font-mono">
        <Icon name="check" size={12} />
        <span>Solved</span>
      </div>
    {/if}
  </form>
</div>

<style>
  .lab-workspace {
    display: flex;
    flex-direction: column;
    block-size: 100%;
    min-block-size: 0;
    background: var(--bg-surface);
  }

  .lab-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.45rem 0.75rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .lab-terminal-area {
    flex: 1;
    min-block-size: 0;
    position: relative;
  }

  .stopped-overlay {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.65rem;
    block-size: 100%;
    padding: 1.5rem;
    color: var(--text-muted);
    text-align: center;
  }

  .flag-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.6rem;
    padding: 0.55rem 0.75rem;
    border-block-start: 1px solid var(--border);
    background: var(--bg-elevated);
  }
</style>
