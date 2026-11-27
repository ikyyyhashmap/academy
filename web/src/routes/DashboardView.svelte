<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { handleNavClick } from '../lib/router.svelte';
  import Icon from '../lib/components/Icon.svelte';

  const solvedCount = $derived(Object.values(store.solvedUnits).filter(Boolean).length);
  const totalUnits = $derived(store.units.length);

  const activeSessions = $derived(
    Object.values(store.labSessions)
      .filter((s) => s.status === 'running')
      .map((s) => ({ session: s, unit: store.getUnit(s.unitSlug) }))
      .filter((x) => x.unit !== undefined)
  );

  const categoryStats = $derived.by(() => {
    const map = new Map<string, { solved: number; total: number }>();
    for (const u of store.units) {
      const cur = map.get(u.category) ?? { solved: 0, total: 0 };
      cur.total += 1;
      if (store.solvedUnits[u.slug]) cur.solved += 1;
      map.set(u.category, cur);
    }
    return [...map.entries()].map(([category, counts]) => ({
      category,
      ...counts,
      pct: Math.round((counts.solved / counts.total) * 100)
    }));
  });
</script>

<div class="dash-shell">
  <div class="dash-head">
    <div>
      <h1 class="text-lg font-semibold m-0">Workbench Overview — {store.activeUser.name}</h1>
      <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
        @{store.activeUser.handle} · {solvedCount}/{totalUnits} units verified · {store.submissions.length} code submissions
      </p>
    </div>

    <div class="flex items-center gap-2">
      <a href="/roadmaps" onclick={(e) => handleNavClick(e, '/roadmaps')} class="btn">
        <Icon name="map" size={14} />
        <span>Roadmaps</span>
      </a>
      <a href="/courses" onclick={(e) => handleNavClick(e, '/courses')} class="btn btn-primary">
        <Icon name="code" size={14} />
        <span>Browse Units</span>
      </a>
    </div>
  </div>

  <div class="dash-grid">
    <section class="panel" aria-labelledby="continue-title">
      <h2 id="continue-title" class="panel-title">Active Lab Sessions</h2>
      <div class="grid gap-2">
        {#each activeSessions as item (item.session.unitSlug)}
          <a
            href={`/workspace/${item.session.unitSlug}`}
            onclick={(e) => handleNavClick(e, `/workspace/${item.session.unitSlug}`)}
            class="item-row"
          >
            <div class="min-w-0">
              <div class="text-xs font-semibold truncate">{item.unit?.title}</div>
              <div class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums">
                {item.unit?.mode.toUpperCase()} · target {item.session.targetIp}
              </div>
            </div>
            <span class="badge badge-pass font-mono">Resume</span>
          </a>
        {:else}
          <div class="text-xs text-[var(--text-muted)]">No running containers. Launch any CTF or Network lab from Courses.</div>
        {/each}
      </div>
    </section>

    <section class="panel" aria-labelledby="mastery-title">
      <h2 id="mastery-title" class="panel-title">Domain Mastery</h2>
      <div class="grid gap-2.5">
        {#each categoryStats as cat (cat.category)}
          <div class="grid gap-1">
            <div class="flex items-center justify-between text-xs">
              <span class="font-medium">{cat.category}</span>
              <span class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums">
                {cat.solved}/{cat.total} ({cat.pct}%)
              </span>
            </div>
            <div class="bar-track" aria-hidden="true">
              <div class="bar-fill" style={`width: ${cat.pct}%`}></div>
            </div>
          </div>
        {/each}
      </div>
    </section>
  </div>

  <section class="panel" aria-labelledby="heatmap-title">
    <div class="flex items-center justify-between mb-2.5">
      <h2 id="heatmap-title" class="panel-title m-0">12-Week Lab &amp; Judge Activity</h2>
      <span class="font-mono text-[11px] text-[var(--text-muted)]">84 days</span>
    </div>
    <div class="heatmap-grid" role="img" aria-label="84-day activity heatmap">
      {#each store.activityHeatmap as cell (cell.date)}
        <div
          class="heat-cell"
          data-level={Math.min(cell.count, 4)}
          title={`${cell.date}: ${cell.count} verified actions`}
        ></div>
      {/each}
    </div>
  </section>

  <section class="panel" aria-labelledby="recent-subs-title">
    <h2 id="recent-subs-title" class="panel-title">Recent Code Judge Verdicts</h2>
    <div class="grid gap-2">
      {#each store.submissions.slice(0, 4) as sub (sub.id)}
        <a
          href={`/workspace/${sub.unitSlug}`}
          onclick={(e) => handleNavClick(e, `/workspace/${sub.unitSlug}`)}
          class="item-row"
        >
          <div class="flex items-center gap-2 min-w-0">
            <span
              class="badge font-mono"
              class:badge-pass={sub.verdict === 'AC'}
              class:badge-fail={sub.verdict !== 'AC'}
            >
              {sub.verdict}
            </span>
            <span class="text-xs font-medium truncate">{store.getUnit(sub.unitSlug)?.title ?? sub.unitSlug}</span>
          </div>
          <span class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums shrink-0">
            {sub.language} · {sub.runtimeMs} ms · {sub.timestamp}
          </span>
        </a>
      {/each}
    </div>
  </section>
</div>

<style>
  .dash-shell {
    max-inline-size: 1160px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.9rem;
  }

  .dash-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
  }

  .dash-grid {
    display: grid;
    gap: 0.9rem;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
  }

  .panel {
    padding: 0.9rem 1rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .panel-title {
    margin: 0 0 0.7rem;
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-muted);
  }

  .item-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
    color: var(--text-primary);
    text-decoration: none;
  }

  .item-row:hover {
    border-color: var(--accent);
  }

  .bar-track {
    block-size: 5px;
    border-radius: 3px;
    background: var(--bg-elevated);
    overflow: hidden;
  }

  .bar-fill {
    block-size: 100%;
    background: var(--accent);
  }

  .heatmap-grid {
    display: grid;
    grid-template-columns: repeat(14, minmax(0, 1fr));
    gap: 3px;
  }

  @media (min-width: 640px) {
    .heatmap-grid {
      grid-template-columns: repeat(28, minmax(0, 1fr));
    }
  }

  .heat-cell {
    aspect-ratio: 1;
    border-radius: 2px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
  }

  .heat-cell[data-level='1'] { background: color-mix(in srgb, var(--status-pass) 25%, var(--bg-elevated)); }
  .heat-cell[data-level='2'] { background: color-mix(in srgb, var(--status-pass) 50%, var(--bg-elevated)); }
  .heat-cell[data-level='3'] { background: color-mix(in srgb, var(--status-pass) 75%, var(--bg-elevated)); }
  .heat-cell[data-level='4'] { background: var(--status-pass); }
</style>
