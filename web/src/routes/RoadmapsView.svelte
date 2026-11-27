<script lang="ts">
  import { SvelteFlow, Background, Controls, type Node, type Edge } from '@xyflow/svelte';
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import { theme } from '../lib/utils/theme.svelte';
  import RoadmapSkillNode from '../lib/components/flow/RoadmapSkillNode.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import type { NodeStatus } from '../lib/types/domain';

  const activeSlug = $derived(router.current.param ?? store.roadmaps[0].slug);
  const roadmap = $derived(store.getRoadmap(activeSlug));

  let selectedNodeId = $state<string | null>(null);
  let drawerEl = $state<HTMLDialogElement | null>(null);

  const nodeTypes = {
    skill: RoadmapSkillNode
  };

  const flowNodes = $derived<Node[]>(
    roadmap.nodes.map((n) => ({
      id: n.id,
      type: 'skill',
      position: { x: n.x, y: n.y },
      data: {
        title: n.title,
        status: store.getNodeStatus(roadmap, n.id),
        unitCount: n.unitSlugs.length,
        selected: selectedNodeId === n.id
      }
    }))
  );

  const flowEdges = $derived<Edge[]>(
    roadmap.edges.map((e) => ({
      id: e.id,
      source: e.source,
      target: e.target,
      type: 'smoothstep'
    }))
  );

  const selectedNode = $derived(
    roadmap.nodes.find((n) => n.id === selectedNodeId) ?? null
  );

  const selectedNodeStatus = $derived<NodeStatus>(
    selectedNode ? store.getNodeStatus(roadmap, selectedNode.id) : 'available'
  );

  const doneCount = $derived(
    roadmap.nodes.filter((n) => store.getNodeStatus(roadmap, n.id) === 'done').length
  );

  const progressPct = $derived(
    roadmap.nodes.length ? Math.round((doneCount / roadmap.nodes.length) * 100) : 0
  );

  function openNodeDrawer(nodeId: string): void {
    selectedNodeId = nodeId;
    const el = drawerEl as (HTMLDialogElement & { showPopover?: () => void }) | null;
    el?.showPopover?.();
  }

  function closeNodeDrawer(): void {
    const el = drawerEl as (HTMLDialogElement & { hidePopover?: () => void }) | null;
    el?.hidePopover?.();
  }
</script>

<div class="roadmap-page">
  <div class="roadmap-header">
    <div class="flex flex-wrap items-center gap-3 min-w-0 flex-1">
      <select
        aria-label="Select Roadmap"
        class="field-input font-mono text-xs w-full sm:hidden"
        value={roadmap.slug}
        onchange={(e) => {
          selectedNodeId = null;
          router.navigate(`/roadmaps/${e.currentTarget.value}`);
        }}
      >
        {#each store.roadmaps as rm (rm.slug)}
          <option value={rm.slug}>{rm.title}</option>
        {/each}
      </select>

      <div class="hidden sm:flex flex-wrap items-center gap-1.5" role="group" aria-label="Select Roadmap">
        {#each store.roadmaps as rm (rm.slug)}
          <a
            href={`/roadmaps/${rm.slug}`}
            onclick={(e) => {
              selectedNodeId = null;
              handleNavClick(e, `/roadmaps/${rm.slug}`);
            }}
            class="btn"
            class:btn-primary={rm.slug === roadmap.slug}
          >
            <Icon name="map" size={14} />
            <span>{rm.title}</span>
          </a>
        {/each}
      </div>
      <span class="text-xs text-[var(--text-muted)] hidden md:inline">{roadmap.description}</span>
    </div>

    <div class="flex items-center gap-3 shrink-0">
      <div class="font-mono text-xs tabular-nums">
        {doneCount}/{roadmap.nodes.length} nodes ({progressPct}%)
      </div>
      <div class="mini-progress" aria-hidden="true">
        <div class="mini-progress-fill" style={`width: ${progressPct}%`}></div>
      </div>
    </div>
  </div>

  <div class="roadmap-canvas">
    <div class="canvas-legend font-mono">
      Click any skill node to open drawer, curated docs, and linked labs
    </div>
    <SvelteFlow
      nodes={flowNodes}
      edges={flowEdges}
      {nodeTypes}
      fitView
      nodesConnectable={false}
      forceColorMode={theme.effectiveTheme}
      proOptions={{ hideAttribution: true }}
      onnodeclick={({ node }) => openNodeDrawer(node.id)}
    >
      <Background />
      <Controls showLock={false} />
    </SvelteFlow>
  </div>
</div>

<dialog
  bind:this={drawerEl}
  popover="auto"
  class="drawer-popover scroller"
  aria-labelledby="node-drawer-title"
>
  {#if selectedNode}
    <div class="drawer-head">
      <div class="min-w-0">
        <div class="font-mono text-[11px] text-[var(--text-muted)]">{roadmap.track}</div>
        <h2 id="node-drawer-title" class="text-base font-semibold m-0 mt-0.5">{selectedNode.title}</h2>
      </div>
      <button type="button" class="btn btn-ghost" onclick={closeNodeDrawer} aria-label="Close node drawer">
        <Icon name="x" size={15} />
      </button>
    </div>

    <div class="drawer-body">
      <p class="text-sm m-0">{selectedNode.summary}</p>

      <div class="drawer-block">
        <label class="grid gap-1.5">
          <span class="text-xs font-semibold">Progress State</span>
          <select
            class="field-input font-mono text-xs"
            value={selectedNodeStatus}
            onchange={(e) => {
              store.setRoadmapNodeStatus(roadmap.slug, selectedNode.id, e.currentTarget.value as NodeStatus);
            }}
          >
            <option value="available">Available</option>
            <option value="in_progress">In Progress</option>
            <option value="done">Done</option>
            <option value="skipped">Skipped</option>
            <option value="locked" disabled>Locked (prereqs incomplete)</option>
          </select>
        </label>
      </div>

      {#if selectedNode.prereqIds.length}
        <div class="drawer-block">
          <div class="text-xs font-semibold mb-1.5">Prerequisites</div>
          <div class="flex flex-wrap gap-1.5">
            {#each selectedNode.prereqIds as pid (pid)}
              {@const pNode = roadmap.nodes.find((n) => n.id === pid)}
              {@const pStatus = store.getNodeStatus(roadmap, pid)}
              <button
                type="button"
                class="badge font-mono cursor-pointer"
                class:badge-pass={pStatus === 'done'}
                onclick={() => openNodeDrawer(pid)}
              >
                {pNode?.title ?? pid}
              </button>
            {/each}
          </div>
        </div>
      {/if}

      <div class="drawer-block">
        <div class="text-xs font-semibold mb-1.5">Hands-on Units (Auto-Verifies Node)</div>
        <div class="grid gap-2">
          {#each selectedNode.unitSlugs as slug (slug)}
            {@const unit = store.getUnit(slug)}
            {#if unit}
              {@const solved = Boolean(store.solvedUnits[slug])}
              <a
                href={`/workspace/${unit.slug}`}
                onclick={(e) => {
                  closeNodeDrawer();
                  handleNavClick(e, `/workspace/${unit.slug}`);
                }}
                class="unit-launch-card"
              >
                <div class="min-w-0">
                  <div class="text-xs font-semibold truncate">{unit.title}</div>
                  <div class="font-mono text-[11px] text-[var(--text-muted)]">
                    {unit.mode.toUpperCase()} · {unit.difficulty} · {unit.points} pts
                  </div>
                </div>
                <span class="badge font-mono" class:badge-pass={solved}>
                  {solved ? 'Solved' : 'Launch'}
                </span>
              </a>
            {/if}
          {/each}
        </div>
      </div>

      {#if selectedNode.bestPractices.length}
        <div class="drawer-block">
          <div class="text-xs font-semibold mb-1.5">Best Practices</div>
          <ul class="m-0 ps-4 text-xs text-[var(--text-muted)] grid gap-1">
            {#each selectedNode.bestPractices as bp (bp)}
              <li>{bp}</li>
            {/each}
          </ul>
        </div>
      {/if}

      {#if selectedNode.resources.length}
        <div class="drawer-block">
          <div class="text-xs font-semibold mb-1.5">Reference Resources</div>
          <div class="grid gap-1.5">
            {#each selectedNode.resources as res (res.url)}
              <a
                href={res.url}
                target="_blank"
                rel="noopener noreferrer"
                class="res-link"
              >
                <span class="badge font-mono">{res.kind.toUpperCase()}</span>
                <span class="text-xs flex-1 truncate">{res.title}</span>
                <Icon name="external" size={13} />
              </a>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</dialog>

<style>
  .roadmap-page {
    display: flex;
    flex-direction: column;
    block-size: calc(100dvh - 44px);
    min-block-size: 480px;
  }

  .roadmap-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.6rem 0.875rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-surface);
  }

  .mini-progress {
    inline-size: 110px;
    block-size: 6px;
    border-radius: 3px;
    background: var(--bg-elevated);
    overflow: hidden;
  }

  .mini-progress-fill {
    block-size: 100%;
    background: var(--status-pass);
  }

  .roadmap-canvas {
    position: relative;
    flex: 1;
    min-block-size: 0;
  }

  .canvas-legend {
    display: none;
    position: absolute;
    top: 10px;
    left: 12px;
    z-index: 5;
    padding: 0.25rem 0.5rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-surface);
    font-size: 11px;
    color: var(--text-muted);
    pointer-events: none;
  }

  @media (min-width: 640px) {
    .canvas-legend {
      display: block;
    }
  }

  .drawer-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.9rem 1rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .drawer-body {
    padding: 1rem;
    display: grid;
    gap: 1rem;
  }

  .drawer-block {
    padding-block-start: 0.75rem;
    border-block-start: 1px solid var(--border);
  }

  .unit-launch-card {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.55rem 0.65rem;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background: var(--bg-elevated);
    color: var(--text-primary);
    text-decoration: none;
  }

  .unit-launch-card:hover {
    border-color: var(--accent);
  }

  .res-link {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.45rem 0.55rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
    color: var(--text-primary);
    text-decoration: none;
  }

  .res-link:hover {
    border-color: var(--accent);
  }
</style>
