<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import SortableTable, { type TableColumn } from '../lib/components/SortableTable.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import type { ActiveLabMonitorRow } from '../lib/types/domain';

  type LabRow = ActiveLabMonitorRow & Record<string, unknown>;

  let liveJoinPopoverEl = $state<HTMLDialogElement | null>(null);
  let inspectedLab = $state<ActiveLabMonitorRow | null>(null);

  function openLiveJoin(row: ActiveLabMonitorRow): void {
    inspectedLab = row;
    const el = liveJoinPopoverEl as (HTMLDialogElement & { showPopover?: () => void }) | null;
    el?.showPopover?.();
  }

  function formatTtl(sec: number): string {
    const m = Math.floor(sec / 60);
    return `${m}m`;
  }

  const columns: TableColumn<LabRow>[] = [
    { key: 'student', label: 'Student', isRowHeader: true, sortValue: (r) => r.studentName, cell: stuCell },
    { key: 'unit', label: 'Lab Unit', sortValue: (r) => r.unitTitle, cell: unitCell },
    { key: 'node', label: 'Worker Node', sortValue: (r) => r.workerNode, cell: nodeCell },
    { key: 'mem', label: 'Memory', type: 'number', sortValue: (r) => r.memoryMb, cell: memCell },
    { key: 'ttl', label: 'TTL', type: 'number', sortValue: (r) => r.ttlSeconds, cell: ttlCell },
    { key: 'actions', label: 'Controls', sortable: false, cell: actionsCell }
  ];
</script>

{#snippet stuCell(r: LabRow)}
  <div>
    <div class="font-medium">{r.studentName}</div>
    <div class="font-mono text-[11px] text-[var(--text-muted)]">@{r.studentHandle}</div>
  </div>
{/snippet}

{#snippet unitCell(r: LabRow)}
  <div class="flex items-center gap-1.5">
    <span class="badge font-mono">{r.mode}</span>
    <span class="text-xs">{r.unitTitle}</span>
  </div>
{/snippet}

{#snippet nodeCell(r: LabRow)}
  <span class="font-mono text-xs">{r.workerNode}</span>
{/snippet}

{#snippet memCell(r: LabRow)}
  <span class="font-mono text-xs tabular-nums">{r.memoryMb} MB</span>
{/snippet}

{#snippet ttlCell(r: LabRow)}
  <span class="badge font-mono tabular-nums" class:badge-pass={r.status === 'running'}>
    {r.status === 'running' ? formatTtl(r.ttlSeconds) : 'stopped'}
  </span>
{/snippet}

{#snippet actionsCell(r: LabRow)}
  <div class="flex items-center gap-1.5">
    <button
      type="button"
      class="btn text-xs"
      disabled={r.status !== 'running'}
      onclick={() => openLiveJoin(r)}
    >
      <Icon name="eye" size={12} />
      <span>Live Join</span>
    </button>
    <button
      type="button"
      class="btn text-xs"
      disabled={r.status !== 'running'}
      onclick={() => store.extendMonitoredLab(r.id)}
    >
      +30m
    </button>
    <button
      type="button"
      class="btn btn-danger text-xs"
      disabled={r.status !== 'running'}
      onclick={() => store.stopMonitoredLab(r.id)}
    >
      Stop
    </button>
  </div>
{/snippet}

<div class="page-shell">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="text-lg font-semibold m-0">Admin &amp; Forgejo Content Sync</h1>
      <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
        GitOps catalog synchronization (`172.16.1.52`) and live `runnerd` lab container monitor.
      </p>
    </div>

    <button type="button" class="btn btn-primary" onclick={() => void store.triggerSync()}>
      <Icon name="rotate" size={13} />
      <span>Trigger Webhook Sync</span>
    </button>
  </div>

  <section class="panel" aria-labelledby="sync-title">
    <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
      <h2 id="sync-title" class="panel-title m-0">Forgejo Git Sync History</h2>
      <span class="badge badge-pass font-mono">0 DAG cycles · table inet academy_labs active</span>
    </div>
    <div class="grid gap-2">
      {#each store.syncLogs as log (log.id)}
        <div class="sync-row">
          <div class="flex items-center gap-2 min-w-0">
            <span
              class="badge font-mono"
              class:badge-pass={log.status === 'ok'}
              class:badge-warn={log.status === 'warning'}
            >
              {log.commitSha}
            </span>
            <span class="text-xs truncate">{log.summary}</span>
          </div>
          <span class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums shrink-0">
            {log.trigger} · {log.timestamp}
          </span>
        </div>
      {/each}
    </div>
  </section>

  <section class="panel" aria-labelledby="authoring-title">
    <div class="flex flex-wrap items-center justify-between gap-2 mb-2">
      <h2 id="authoring-title" class="panel-title m-0">Teacher Authoring &amp; CLI</h2>
      <span class="badge font-mono">docs/TEACHER_AUTHORING_GUIDE.md</span>
    </div>
    <p class="text-xs text-[var(--text-muted)] m-0">
      Validate curriculum before pushing: <code class="font-mono">go run ./cmd/server sync --dir ./testdata/content --dry-run</code>
      · Promote instructor: <code class="font-mono">/app/server promote --user &lt;handle&gt; --role instructor</code>
    </p>
  </section>

  <SortableTable
    id="admin-labs-table"
    caption="Active Student Labs (Tier 2/3 runnerd)"
    {columns}
    rows={store.activeLabsMonitor as LabRow[]}
  />
</div>

<dialog
  bind:this={liveJoinPopoverEl}
  popover="auto"
  class="drawer-popover scroller"
  aria-labelledby="live-join-title"
>
  {#if inspectedLab}
    <div class="drawer-head">
      <div>
        <h2 id="live-join-title" class="text-sm font-semibold m-0">
          Instructor Live-Join: {inspectedLab.studentName}
        </h2>
        <div class="font-mono text-xs text-[var(--text-muted)]">
          {inspectedLab.unitSlug} on {inspectedLab.workerNode}
        </div>
      </div>
      <button
        type="button"
        class="btn btn-ghost"
        onclick={() => (liveJoinPopoverEl as HTMLDialogElement & { hidePopover?: () => void })?.hidePopover?.()}
        aria-label="Close live join preview"
      >
        <Icon name="x" size={15} />
      </button>
    </div>
    <div class="p-4 grid gap-3">
      <div class="badge badge-info font-mono">Read-only PTY mirror (Phase 4 interactive attach)</div>
      <pre class="pty-mirror font-mono">{`R2-Core# show ip ospf neighbor
% No OSPF neighbors active (eth1 is configured passive-interface)
R2-Core# configure terminal
R2-Core(config)# router ospf
R2-Core(config-router)# `}</pre>
    </div>
  {/if}
</dialog>

<style>
  .page-shell {
    max-inline-size: 1180px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.9rem;
  }

  .panel {
    padding: 0.9rem 1rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .panel-title {
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-muted);
  }

  .sync-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.5rem 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }

  .drawer-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.85rem 1rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .pty-mirror {
    margin: 0;
    padding: 0.75rem;
    border-radius: 4px;
    background: #111214;
    color: #eceef2;
    font-size: 12px;
    overflow-x: auto;
  }
</style>
