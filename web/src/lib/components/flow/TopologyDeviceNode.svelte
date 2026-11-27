<script lang="ts">
  import { Handle, Position, type NodeProps } from '@xyflow/svelte';
  import Icon from '../Icon.svelte';

  interface DeviceNodeData {
    label: string;
    kind: 'router' | 'switch' | 'server' | 'pc';
    mgmtIp: string;
    status: 'up' | 'degraded' | 'down';
    activeTab?: boolean;
  }

  let { data }: NodeProps & { data: DeviceNodeData } = $props();
</script>

<div class="device-node" class:is-active={Boolean(data.activeTab)}>
  <Handle type="target" position={Position.Left} />
  <div class="device-row">
    <span class="device-icon">
      <Icon name={data.kind} size={16} />
    </span>
    <div class="min-w-0 flex-1">
      <div class="device-label font-mono">{data.label}</div>
      <div class="device-ip font-mono">{data.mgmtIp}</div>
    </div>
    <span
      class="status-dot"
      class:dot-up={data.status === 'up'}
      class:dot-degraded={data.status === 'degraded'}
      class:dot-down={data.status === 'down'}
      title={`Status: ${data.status}`}
    ></span>
  </div>
  <Handle type="source" position={Position.Right} />
</div>

<style>
  .device-node {
    min-inline-size: 158px;
    padding: 0.45rem 0.6rem;
    border-radius: 5px;
    border: 1px solid var(--border-strong);
    background: var(--bg-surface);
    color: var(--text-primary);
    cursor: pointer;
  }

  .device-node:hover {
    border-color: var(--accent);
  }

  .device-node.is-active {
    border-color: var(--accent);
    background: var(--bg-elevated);
  }

  .device-row {
    display: flex;
    align-items: center;
    gap: 0.45rem;
  }

  .device-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    inline-size: 26px;
    block-size: 26px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg-elevated);
    color: var(--accent);
    flex-shrink: 0;
  }

  .device-label {
    font-size: 12px;
    font-weight: 600;
    line-height: 1.2;
  }

  .device-ip {
    font-size: 10.5px;
    color: var(--text-muted);
    line-height: 1.25;
  }

  .status-dot {
    inline-size: 8px;
    block-size: 8px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .dot-up { background: var(--status-pass); }
  .dot-degraded { background: var(--status-warn); }
  .dot-down { background: var(--status-fail); }
</style>
