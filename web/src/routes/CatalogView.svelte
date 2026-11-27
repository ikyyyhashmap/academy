<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import SortableTable, { type TableColumn } from '../lib/components/SortableTable.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import type { Difficulty, Unit, UnitMode } from '../lib/types/domain';

  let searchQuery = $state('');
  let modeFilter = $state<'all' | UnitMode>('all');
  let sourceFilter = $state<'all' | 'course' | 'practice'>('all');
  let diffFilter = $state<'all' | Difficulty>('all');

  $effect(() => {
    if (router.current.section === 'practice') {
      sourceFilter = 'practice';
    }
  });

  const filteredUnits = $derived(
    store.units.filter((u) => {
      if (modeFilter !== 'all' && u.mode !== modeFilter) return false;
      if (sourceFilter !== 'all' && u.source !== sourceFilter) return false;
      if (diffFilter !== 'all' && u.difficulty !== diffFilter) return false;
      if (searchQuery.trim()) {
        const q = searchQuery.toLowerCase();
        const hay = `${u.title} ${u.category} ${u.tags.join(' ')} ${u.courseName ?? ''}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    })
  );

  const diffRank: Record<Difficulty, number> = { easy: 1, medium: 2, hard: 3 };

  type UnitRow = Unit & Record<string, unknown>;

  const columns: TableColumn<UnitRow>[] = [
    {
      key: 'title',
      label: 'Unit',
      isRowHeader: true,
      sortValue: (u) => u.title,
      cell: titleCell
    },
    {
      key: 'mode',
      label: 'Runner Tier',
      sortValue: (u) => u.mode,
      cell: modeCell
    },
    {
      key: 'category',
      label: 'Category',
      sortValue: (u) => u.category,
      cell: categoryCell
    },
    {
      key: 'difficulty',
      label: 'Difficulty',
      type: 'number',
      sortValue: (u) => diffRank[u.difficulty],
      cell: diffCell
    },
    {
      key: 'points',
      label: 'Points',
      type: 'number',
      sortValue: (u) => u.points,
      cell: pointsCell
    },
    {
      key: 'status',
      label: 'Status',
      sortValue: (u) => (store.solvedUnits[u.slug] ? '1-Solved' : '2-Open'),
      cell: statusCell
    },
    {
      key: 'action',
      label: 'Workspace',
      sortable: false,
      cell: actionCell
    }
  ];
</script>

{#snippet titleCell(u: UnitRow)}
  <div class="min-w-0">
    <a
      href={`/workspace/${u.slug}`}
      onclick={(e) => handleNavClick(e, `/workspace/${u.slug}`)}
      class="unit-link"
    >
      {u.title}
    </a>
    <div class="text-xs text-[var(--text-muted)]">
      {u.source === 'course' ? u.courseName : 'Practice / picoGym'}
    </div>
  </div>
{/snippet}

{#snippet modeCell(u: UnitRow)}
  <span class="badge font-mono">
    <Icon name={u.mode === 'code' ? 'code' : u.mode === 'ctf' ? 'terminal' : 'network'} size={12} />
    <span>{u.mode === 'code' ? 'Tier 1 Code' : u.mode === 'ctf' ? 'Tier 2 Lab' : 'Tier 3 Net'}</span>
  </span>
{/snippet}

{#snippet categoryCell(u: UnitRow)}
  <span class="font-mono text-xs">{u.category}</span>
{/snippet}

{#snippet diffCell(u: UnitRow)}
  <span
    class="badge font-mono"
    class:badge-pass={u.difficulty === 'easy'}
    class:badge-warn={u.difficulty === 'medium'}
    class:badge-fail={u.difficulty === 'hard'}
  >
    {u.difficulty}
  </span>
{/snippet}

{#snippet pointsCell(u: UnitRow)}
  <span class="font-mono tabular-nums">{u.points}</span>
{/snippet}

{#snippet statusCell(u: UnitRow)}
  {#if store.solvedUnits[u.slug]}
    <span class="badge badge-pass font-mono">
      <Icon name="check" size={11} />
      <span>Solved</span>
    </span>
  {:else if store.labSessions[u.slug]?.status === 'running'}
    <span class="badge badge-warn font-mono">Active</span>
  {:else}
    <span class="badge font-mono">Todo</span>
  {/if}
{/snippet}

{#snippet actionCell(u: UnitRow)}
  <a
    href={`/workspace/${u.slug}`}
    onclick={(e) => handleNavClick(e, `/workspace/${u.slug}`)}
    class="btn"
  >
    Open
  </a>
{/snippet}

<div class="page-shell">
  <div class="page-head">
    <div>
      <h1 class="text-lg font-semibold m-0">Courses &amp; Practice Catalog</h1>
      <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
        Unified Forgejo-synced modules, LeetCode-style judges, picoGym CTFs, and NetAcad/PNETLab topologies.
      </p>
    </div>

    <div class="font-mono text-xs tabular-nums text-[var(--text-muted)]">
      {Object.values(store.solvedUnits).filter(Boolean).length}/{store.units.length} units solved
    </div>
  </div>

  <div class="courses-strip">
    {#each store.courses as crs (crs.slug)}
      {@const totalSecs = crs.modules.reduce((acc, m) => acc + m.sections.length, 0)}
      <a
        href={`/courses/${crs.slug}`}
        onclick={(e) => handleNavClick(e, `/courses/${crs.slug}`)}
        class="course-pill"
      >
        <div class="flex items-center justify-between gap-2 mb-1">
          <span class="badge font-mono">{crs.track}</span>
          <span class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums">
            {crs.modules.length} modules · {totalSecs} sections
          </span>
        </div>
        <div class="text-sm font-semibold">{crs.title}</div>
      </a>
    {/each}
  </div>

  <div class="filter-bar">
    <div class="search-box">
      <Icon name="search" size={14} class="text-[var(--text-muted)]" />
      <label for="catalog-search" class="sr-only">Search catalog</label>
      <input
        id="catalog-search"
        type="search"
        class="field-input flex-1 border-none bg-transparent"
        placeholder="Filter by title, tag, or protocol (ospf, jwt, dijkstra)..."
        bind:value={searchQuery}
      />
    </div>

    <div class="grid grid-cols-1 sm:flex sm:flex-wrap sm:items-center gap-2 w-full sm:w-auto">
      <select aria-label="Filter by mode" class="field-input text-xs font-mono" bind:value={modeFilter}>
        <option value="all">All Modes</option>
        <option value="code">Code Judge (Tier 1)</option>
        <option value="ctf">CTF / Lab (Tier 2)</option>
        <option value="network">Network Topology (Tier 3)</option>
      </select>

      <select aria-label="Filter by source" class="field-input text-xs font-mono" bind:value={sourceFilter}>
        <option value="all">Courses + Practice</option>
        <option value="course">Structured Courses</option>
        <option value="practice">Practice Bank</option>
      </select>

      <select aria-label="Filter by difficulty" class="field-input text-xs font-mono" bind:value={diffFilter}>
        <option value="all">All Difficulties</option>
        <option value="easy">Easy</option>
        <option value="medium">Medium</option>
        <option value="hard">Hard</option>
      </select>
    </div>
  </div>

  <SortableTable
    id="catalog-table"
    caption={`Academy Units (${filteredUnits.length} shown)`}
    {columns}
    rows={filteredUnits as UnitRow[]}
  />
</div>

<style>
  .page-shell {
    max-inline-size: 1240px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.85rem;
  }

  .page-head {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: 0.75rem;
  }

  .filter-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.6rem;
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .search-box {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    flex: 1 1 200px;
    min-inline-size: 0;
    padding-inline: 0.5rem;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background: var(--bg-canvas);
  }

  .search-box input {
    outline: none;
    padding-inline: 0;
  }

  .unit-link {
    color: var(--text-primary);
    font-weight: 600;
    text-decoration: none;
  }

  .unit-link:hover {
    color: var(--accent);
    text-decoration: underline;
  }

  .courses-strip {
    display: grid;
    gap: 0.65rem;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
  }

  .course-pill {
    padding: 0.75rem 0.9rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
    color: var(--text-primary);
    text-decoration: none;
  }

  .course-pill:hover {
    border-color: var(--accent);
  }
</style>
