<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import Tabs from '../lib/components/Tabs.svelte';
  import SortableTable, { type TableColumn } from '../lib/components/SortableTable.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import type { LeaderboardEntry } from '../lib/types/domain';

  let activeTab = $state('users');
  let cohortFilter = $state('all');

  type LbRow = LeaderboardEntry & Record<string, unknown>;

  const filteredRows = $derived(
    (activeTab === 'users' ? store.leaderboardUsers : store.leaderboardTeams).filter((r) =>
      cohortFilter === 'all' ? true : r.cohort === cohortFilter
    ) as LbRow[]
  );

  const columns: TableColumn<LbRow>[] = [
    { key: 'rank', label: 'Rank', type: 'number', sortValue: (r) => r.rank, cell: rankCell },
    { key: 'name', label: 'Competitor', isRowHeader: true, sortValue: (r) => r.name, cell: nameCell },
    { key: 'cohort', label: 'Cohort', sortValue: (r) => r.cohort, cell: cohortCell },
    { key: 'solved', label: 'Solved', type: 'number', sortValue: (r) => r.solvedCount, cell: solvedCell },
    { key: 'bloods', label: 'First Bloods', type: 'number', sortValue: (r) => r.firstBloods, cell: bloodCell },
    { key: 'points', label: 'Points', type: 'number', sortValue: (r) => r.points, cell: pointsCell },
    { key: 'lastSolve', label: 'Last Solve', sortValue: (r) => r.lastSolve, cell: lastCell }
  ];
</script>

{#snippet rankCell(r: LbRow)}
  <span class="font-mono font-semibold tabular-nums">#{r.rank}</span>
{/snippet}

{#snippet nameCell(r: LbRow)}
  <div>
    <div class="font-medium">{r.name}</div>
    <div class="font-mono text-[11px] text-[var(--text-muted)]">
      @{r.handle}{r.members ? ` (${r.members.join(', ')})` : ''}
    </div>
  </div>
{/snippet}

{#snippet cohortCell(r: LbRow)}
  <span class="badge font-mono">{r.cohort}</span>
{/snippet}

{#snippet solvedCell(r: LbRow)}
  <span class="font-mono tabular-nums">{r.solvedCount}</span>
{/snippet}

{#snippet bloodCell(r: LbRow)}
  <span class="font-mono tabular-nums">{r.firstBloods}</span>
{/snippet}

{#snippet pointsCell(r: LbRow)}
  <span class="font-mono font-semibold tabular-nums text-[var(--accent)]">{r.points}</span>
{/snippet}

{#snippet lastCell(r: LbRow)}
  <span class="font-mono text-xs tabular-nums text-[var(--text-muted)]">{r.lastSolve}</span>
{/snippet}

<div class="page-shell">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="text-lg font-semibold m-0 flex items-center gap-2">
        <Icon name="trophy" size={18} class="text-[var(--accent)]" />
        <span>Scoreboard &amp; Rankings</span>
      </h1>
      <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
        Live cohort standings across Code Judge, Dynamic-Flag CTFs, and Network PTSA challenges.
      </p>
    </div>

    <select aria-label="Filter by cohort" class="field-input font-mono text-xs" bind:value={cohortFilter}>
      <option value="all">All Cohorts</option>
      <option value="CS-410">CS-410</option>
      <option value="CS-302">CS-302</option>
    </select>
  </div>

  <Tabs
    idPrefix="lb-tabs"
    ariaLabel="Leaderboard Mode"
    tabs={[
      { id: 'users', label: 'Individual', badge: String(store.leaderboardUsers.length) },
      { id: 'teams', label: 'Teams', badge: String(store.leaderboardTeams.length) }
    ]}
    activeId={activeTab}
    onchange={(id) => {
      activeTab = id;
    }}
  >
    {#snippet panel(_tabId)}
      <SortableTable
        id="leaderboard-table"
        caption={activeTab === 'users' ? 'Individual Standings' : 'Team Standings'}
        {columns}
        rows={filteredRows}
      />
    {/snippet}
  </Tabs>
</div>

<style>
  .page-shell {
    max-inline-size: 1120px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.85rem;
  }
</style>
