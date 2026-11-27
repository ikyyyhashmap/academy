<script lang="ts">
  import { PaneGroup, Pane, PaneResizer } from 'paneforge';
  import { SvelteFlow, Background, Controls, type Node, type Edge } from '@xyflow/svelte';
  import type { Unit, TopologyLink } from '../../types/domain';
  import { store } from '../../stores/mockStore.svelte';
  import { theme } from '../../utils/theme.svelte';
  import TopologyDeviceNode from '../flow/TopologyDeviceNode.svelte';
  import TerminalTabs, { type TerminalTabSpec } from '../TerminalTabs.svelte';
  import Icon from '../Icon.svelte';

  interface Props {
    unit: Unit;
  }

  let { unit }: Props = $props();

  const session = $derived(store.getSession(unit));
  let selectedLink = $state<TopologyLink | null>(null);
  let terminalTabs = $state<TerminalTabSpec[]>([]);
  let activeTabId = $state('');
  let graderPopoverEl = $state<HTMLDialogElement | null>(null);
  let lastScore = $state<{ passedWeight: number; totalWeight: number } | null>(null);

  const nodeTypes = {
    device: TopologyDeviceNode
  };

  function openDeviceTab(nodeId: string): void {
    const dev = unit.network?.nodes.find((n) => n.id === nodeId);
    if (!dev) return;

    const existing = terminalTabs.find((t) => t.id === `dev-${dev.id}`);
    if (existing) {
      activeTabId = existing.id;
      return;
    }

    const newTab: TerminalTabSpec = {
      id: `dev-${dev.id}`,
      label: dev.label,
      deviceKind: dev.kind,
      prompt: dev.kind === 'router' ? `${dev.label}# ` : `root@${dev.label.toLowerCase()}:~# `,
      banner: `Attached via Podman PTY (${dev.image}, ${dev.mgmtIp})`
    };
    terminalTabs = [...terminalTabs, newTab];
    activeTabId = newTab.id;
  }

  // Initialize first router/switch console on unit change
  $effect(() => {
    const nodes = unit.network?.nodes ?? [];
    const defaultNode = nodes.find((n) => n.kind === 'router' || n.kind === 'switch') ?? nodes[0];
    if (defaultNode) {
      terminalTabs = [
        {
          id: `dev-${defaultNode.id}`,
          label: defaultNode.label,
          deviceKind: defaultNode.kind,
          prompt:
            defaultNode.kind === 'router'
              ? `${defaultNode.label}# `
              : `root@${defaultNode.label.toLowerCase()}:~# `,
          banner: `Attached via Podman PTY (${defaultNode.image}, ${defaultNode.mgmtIp})`
        }
      ];
      activeTabId = `dev-${defaultNode.id}`;
    }
    selectedLink = unit.network?.links[1] ?? unit.network?.links[0] ?? null;
    lastScore = null;
  });

  const flowNodes = $derived<Node[]>(
    (unit.network?.nodes ?? []).map((n) => ({
      id: n.id,
      type: 'device',
      position: { x: n.x, y: n.y },
      data: {
        label: n.label,
        kind: n.kind,
        mgmtIp: n.mgmtIp,
        status:
          n.status === 'degraded' &&
          (session.fixedIssues['ospf-active'] ||
            session.fixedIssues['dmz-drop'] ||
            session.fixedIssues['vlan-trunk'])
            ? 'up'
            : n.status,
        activeTab: activeTabId === `dev-${n.id}`
      }
    }))
  );

  const flowEdges = $derived<Edge[]>(
    (unit.network?.links ?? []).map((l) => {
      const capturing = Boolean(session.activeCaptures[l.id]);
      return {
        id: l.id,
        source: l.source,
        target: l.target,
        type: 'smoothstep',
        animated: capturing,
        label: `${l.sourceIf} <-> ${l.targetIf}${capturing ? ' [PCAP]' : ''}`,
        style: capturing ? 'stroke: var(--status-info); stroke-width: 2.5px;' : undefined
      };
    })
  );

  function handleCheckResults(): void {
    lastScore = store.runObjectiveCheck(unit.slug);
    const el = graderPopoverEl as (HTMLDialogElement & { showPopover?: () => void }) | null;
    el?.showPopover?.();
  }

  function closeGraderDrawer(): void {
    const el = graderPopoverEl as (HTMLDialogElement & { hidePopover?: () => void }) | null;
    el?.hidePopover?.();
  }

  const objectives = $derived(unit.network?.objectives ?? []);
  const totalWeight = $derived(objectives.reduce((acc, o) => acc + o.weight, 0));
  const passedWeight = $derived(
    objectives.reduce((acc, o) => acc + (session.objectiveResults[o.id]?.passed ? o.weight : 0), 0)
  );
  const completionPct = $derived(totalWeight > 0 ? Math.round((passedWeight / totalWeight) * 100) : 0);

  function formatTtl(sec: number): string {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }
</script>

<div class="net-workspace">
  <div class="net-toolbar">
    <div class="flex flex-wrap items-center gap-2">
      <span
        class="badge font-mono"
        class:badge-pass={session.status === 'running'}
        class:badge-warn={session.status === 'booting'}
      >
        {session.status.toUpperCase()}
      </span>
      <span class="badge font-mono tabular-nums">
        <Icon name="clock" size={12} />
        <span>TTL {formatTtl(session.ttlSeconds)}</span>
      </span>

      {#if selectedLink}
        {@const capturing = Boolean(session.activeCaptures[selectedLink.id])}
        <div class="link-pill font-mono">
          <span>{selectedLink.sourceIf}&harr;{selectedLink.targetIf} ({selectedLink.subnet})</span>
          <button
            type="button"
            class="btn"
            class:btn-primary={capturing}
            onclick={() => selectedLink && store.toggleLinkCapture(unit.slug, selectedLink.id)}
          >
            <Icon name="capture" size={12} />
            <span>{capturing ? 'Stop PCAP' : 'Capture'}</span>
          </button>
          <button
            type="button"
            class="btn"
            onclick={() => selectedLink && store.downloadMockPcap(`${unit.slug}-${selectedLink.id}.pcap`)}
            title="Download PCAP"
          >
            <Icon name="download" size={12} />
            <span>.pcap</span>
          </button>
        </div>
      {/if}
    </div>

    <div class="flex items-center gap-1.5">
      <button type="button" class="btn" onclick={() => store.resetLab(unit.slug)}>
        <Icon name="rotate" size={13} />
        <span>Reset</span>
      </button>
      <button type="button" class="btn btn-primary" onclick={handleCheckResults}>
        <Icon name="check" size={13} />
        <span>Check Results ({completionPct}%)</span>
      </button>
    </div>
  </div>

  <div class="net-panes">
    <PaneGroup direction="vertical">
      <Pane defaultSize={52} minSize={24}>
        <div class="flow-wrap">
          <div class="canvas-hint font-mono">
            Click node to open CLI · Click link to capture PCAP
          </div>
          <SvelteFlow
            nodes={flowNodes}
            edges={flowEdges}
            {nodeTypes}
            fitView
            nodesConnectable={false}
            forceColorMode={theme.effectiveTheme}
            proOptions={{ hideAttribution: true }}
            onnodeclick={({ node }) => openDeviceTab(node.id)}
            onedgeclick={({ edge }) => {
              selectedLink = unit.network?.links.find((l) => l.id === edge.id) ?? null;
            }}
          >
            <Background />
            <Controls showLock={false} />
          </SvelteFlow>
        </div>
      </Pane>

      <PaneResizer class="resizer-h" />

      <Pane defaultSize={48} minSize={22}>
        {#if session.status === 'running'}
          <TerminalTabs
            unitSlug={unit.slug}
            tabs={terminalTabs}
            {activeTabId}
            onSelectTab={(id) => {
              activeTabId = id;
            }}
            onCloseTab={(id) => {
              if (terminalTabs.length <= 1) return;
              terminalTabs = terminalTabs.filter((t) => t.id !== id);
              if (activeTabId === id) activeTabId = terminalTabs[0].id;
            }}
          />
        {:else}
          <div class="flex items-center justify-center h-full text-xs text-[var(--text-muted)]">
            Booting container topology & veth links...
          </div>
        {/if}
      </Pane>
    </PaneGroup>
  </div>
</div>

<!-- NetAcad-style Non-Modal Objective Grader Drawer -->
<dialog
  bind:this={graderPopoverEl}
  popover="auto"
  class="drawer-popover scroller"
  aria-labelledby="grader-drawer-title"
>
  <div class="drawer-header">
    <div>
      <h2 id="grader-drawer-title" class="text-sm font-semibold m-0">Objective Grader (`grade.sh`)</h2>
      <div class="font-mono text-xs text-[var(--text-muted)] tabular-nums">
        Completion: {completionPct}% ({passedWeight}/{totalWeight} pts)
        {#if session.lastCheckedAt} · Checked {session.lastCheckedAt}{/if}
      </div>
    </div>
    <button type="button" class="btn btn-ghost" onclick={closeGraderDrawer} aria-label="Close grader drawer">
      <Icon name="x" size={15} />
    </button>
  </div>

  <div class="drawer-body">
    <div class="progress-track" aria-hidden="true">
      <div class="progress-fill" style={`width: ${completionPct}%`}></div>
    </div>

    {#if lastScore && lastScore.passedWeight < lastScore.totalWeight && unit.slug === 'ospf-area0-repair'}
      <div class="hint-banner">
        <div class="text-xs font-medium mb-1">Tip for this lab:</div>
        <div class="text-xs text-[var(--text-muted)]">
          Click <strong>R2-Core</strong> and run <code>configure terminal</code> → <code>router ospf</code> → <code>no passive-interface eth1</code>, then re-run Check Results.
        </div>
      </div>
    {/if}

    <div class="grid gap-2.5">
      {#each objectives as obj (obj.id)}
        {@const res = session.objectiveResults[obj.id]}
        <div class="obj-card">
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-center gap-2">
              <span class="badge font-mono" class:badge-pass={res?.passed} class:badge-fail={res && !res.passed}>
                {res?.passed ? 'PASS' : 'FAIL'}
              </span>
              <span class="text-xs font-semibold">{obj.description}</span>
            </div>
            <span class="font-mono text-xs tabular-nums text-[var(--text-muted)]">{obj.weight} pts</span>
          </div>
          <pre class="obj-cmd font-mono">{res?.output ?? obj.checkCmd}</pre>
        </div>
      {/each}
    </div>
  </div>
</dialog>

<style>
  .net-workspace {
    display: flex;
    flex-direction: column;
    block-size: 100%;
    min-block-size: 0;
    background: var(--bg-surface);
  }

  .net-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.45rem 0.75rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .link-pill {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.35rem;
    padding: 0.15rem 0.35rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-surface);
    font-size: 11px;
    max-inline-size: 100%;
  }

  .link-pill .btn {
    padding: 0.2rem 0.45rem;
    font-size: 11px;
  }

  .net-panes {
    flex: 1;
    min-block-size: 0;
  }

  .flow-wrap {
    position: relative;
    block-size: 100%;
    inline-size: 100%;
  }

  .canvas-hint {
    display: none;
    position: absolute;
    top: 8px;
    left: 10px;
    z-index: 5;
    padding: 0.2rem 0.45rem;
    border: 1px solid var(--border);
    border-radius: 3px;
    background: var(--bg-surface);
    font-size: 11px;
    color: var(--text-muted);
    pointer-events: none;
  }

  @media (min-width: 640px) {
    .canvas-hint {
      display: block;
    }
  }

  .drawer-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.85rem 1rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .drawer-body {
    padding: 1rem;
    display: grid;
    gap: 0.9rem;
  }

  .progress-track {
    block-size: 6px;
    border-radius: 3px;
    background: var(--bg-elevated);
    overflow: hidden;
  }

  .progress-fill {
    block-size: 100%;
    background: var(--status-pass);
    transition: width 180ms ease;
  }

  .hint-banner {
    padding: 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }

  .obj-card {
    padding: 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }

  .obj-cmd {
    margin: 0.45rem 0 0;
    padding: 0.35rem 0.5rem;
    border-radius: 3px;
    background: var(--bg-canvas);
    font-size: 11px;
    color: var(--text-muted);
    overflow-x: auto;
  }

  :global(.resizer-h) {
    block-size: 5px;
    background: var(--border);
    cursor: row-resize;
  }

  :global(.resizer-h:hover) {
    background: var(--accent);
  }
</style>
