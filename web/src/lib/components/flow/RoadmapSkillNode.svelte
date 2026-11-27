<script lang="ts">
  import { Handle, Position, type NodeProps } from '@xyflow/svelte';
  import Icon from '../Icon.svelte';
  import type { NodeStatus } from '../../types/domain';

  interface SkillNodeData {
    title: string;
    status: NodeStatus;
    unitCount: number;
    selected?: boolean;
  }

  let { data }: NodeProps & { data: SkillNodeData } = $props();

  const statusMeta: Record<NodeStatus, { label: string; cls: string }> = {
    done: { label: 'Done', cls: 'badge-pass' },
    in_progress: { label: 'Active', cls: 'badge-warn' },
    available: { label: 'Ready', cls: 'badge-info' },
    locked: { label: 'Locked', cls: '' },
    skipped: { label: 'Skipped', cls: '' }
  };

  const meta = $derived(statusMeta[data.status]);
</script>

<div
  class="skill-node"
  class:is-done={data.status === 'done'}
  class:is-locked={data.status === 'locked'}
  class:is-selected={Boolean(data.selected)}
>
  <Handle type="target" position={Position.Left} />
  <div class="node-head">
    <span class={`badge font-mono ${meta.cls}`}>
      {#if data.status === 'done'}
        <Icon name="check" size={11} />
      {:else if data.status === 'locked'}
        <Icon name="lock" size={11} />
      {/if}
      <span>{meta.label}</span>
    </span>
    <span class="font-mono text-[10.5px] text-[var(--text-muted)]">
      {data.unitCount} {data.unitCount === 1 ? 'unit' : 'units'}
    </span>
  </div>
  <div class="node-title">{data.title}</div>
  <Handle type="source" position={Position.Right} />
</div>

<style>
  .skill-node {
    min-inline-size: 205px;
    max-inline-size: 230px;
    padding: 0.55rem 0.7rem;
    border-radius: 5px;
    border: 1px solid var(--border-strong);
    background: var(--bg-surface);
    color: var(--text-primary);
    cursor: pointer;
  }

  .skill-node:hover {
    border-color: var(--accent);
  }

  .skill-node.is-selected {
    border-color: var(--accent);
    outline: 2px solid var(--accent);
    outline-offset: 1px;
  }

  .skill-node.is-done {
    border-color: color-mix(in srgb, var(--status-pass) 55%, var(--border-strong));
  }

  .skill-node.is-locked {
    opacity: 0.72;
  }

  .node-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    margin-block-end: 0.35rem;
  }

  .node-title {
    font-size: 12.5px;
    font-weight: 600;
    line-height: 1.3;
  }
</style>
