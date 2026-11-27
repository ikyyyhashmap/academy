<script module lang="ts">
  import type { Snippet } from 'svelte';

  export interface TableColumn<RowType> {
    key: string;
    label: string;
    type?: 'string' | 'number';
    sortable?: boolean;
    isRowHeader?: boolean;
    sortValue?: (row: RowType) => string | number;
    cell: Snippet<[RowType, TableColumn<RowType>]>;
  }
</script>

<script lang="ts" generics="T extends Record<string, unknown>">
  import Icon from './Icon.svelte';

  interface Props {
    id: string;
    caption: string;
    columns: TableColumn<T>[];
    rows: T[];
    stackOnMobile?: boolean;
    onRowClick?: (row: T) => void;
  }

  let { id, caption, columns, rows, stackOnMobile = true, onRowClick }: Props = $props();

  let tableEl = $state<HTMLTableElement | null>(null);
  let statusText = $state('');

  const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });

  function sortByButton(button: HTMLButtonElement): void {
    if (!tableEl) return;
    const th = button.closest('th');
    const tbody = tableEl.tBodies[0];
    if (!th || !tbody || !tableEl.tHead) return;

    const direction = th.getAttribute('aria-sort') === 'ascending' ? 'descending' : 'ascending';
    for (const header of tableEl.tHead.rows[0].cells) {
      header.removeAttribute('aria-sort');
    }
    th.setAttribute('aria-sort', direction);

    const index = th.cellIndex;
    const type = th.dataset.type ?? 'string';
    const factor = direction === 'ascending' ? 1 : -1;
    const currentRows = [...tbody.rows];

    const readValue = (row: HTMLTableRowElement): string => {
      const cell = row.cells[index];
      return cell?.dataset.value ?? cell?.textContent?.trim() ?? '';
    };

    currentRows.sort((a, b) => {
      const va = readValue(a);
      const vb = readValue(b);
      if (type === 'number') {
        return factor * (Number(va) - Number(vb));
      }
      return factor * collator.compare(va, vb);
    });

    const reorder = () => {
      const withMove = tbody as HTMLElement & {
        moveBefore?: (node: Node, child: Node | null) => void;
      };
      for (const row of currentRows) {
        if (typeof withMove.moveBefore === 'function') {
          withMove.moveBefore(row, null);
        } else {
          tbody.appendChild(row);
        }
      }
    };

    const withTransition = tableEl as HTMLTableElement & {
      startViewTransition?: (cb: () => void) => void;
    };
    if (
      currentRows.length <= 80 &&
      typeof withTransition.startViewTransition === 'function' &&
      !window.matchMedia('(prefers-reduced-motion: reduce)').matches
    ) {
      withTransition.startViewTransition(reorder);
    } else {
      reorder();
    }

    statusText = `Sorted by ${button.textContent?.trim() ?? ''}, ${direction}, ${currentRows.length} rows`;
  }

  $effect(() => {
    const table = tableEl;
    if (!table) return;

    const onCommand = (event: Event) => {
      const e = event as Event & { command?: string; source?: HTMLElement | null };
      if (e.command === '--sort' && e.source instanceof HTMLButtonElement) {
        sortByButton(e.source);
      }
    };

    table.addEventListener('command', onCommand);

    const clickCleanups: Array<() => void> = [];
    if (!('commandForElement' in HTMLButtonElement.prototype) && table.tHead) {
      for (const btn of table.tHead.querySelectorAll<HTMLButtonElement>('button[command="--sort"]')) {
        const handler = () => sortByButton(btn);
        btn.addEventListener('click', handler);
        clickCleanups.push(() => btn.removeEventListener('click', handler));
      }
    }

    return () => {
      table.removeEventListener('command', onCommand);
      for (const cleanup of clickCleanups) cleanup();
    };
  });

  // Reset active sort indicators whenever the filtered dataset changes
  $effect(() => {
    rows.length;
    if (tableEl?.tHead) {
      for (const header of tableEl.tHead.rows[0].cells) {
        header.removeAttribute('aria-sort');
      }
    }
  });
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div class="table-wrapper scroller" tabindex="0" role="region" aria-labelledby={`${id}-caption`}>
  <table bind:this={tableEl} {id} class="data-table" class:stack-mobile={stackOnMobile}>
    <caption id={`${id}-caption`}>{caption}</caption>
    <thead>
      <tr>
        {#each columns as col (col.key)}
          <th scope="col" data-type={col.type ?? 'string'}>
            {#if col.sortable !== false}
              <button type="button" commandfor={id} command="--sort">
                <span>{col.label}</span>
                <span class="sort-icon"><Icon name="arrow-up" size={12} /></span>
              </button>
            {:else}
              {col.label}
            {/if}
          </th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each rows as row, rowIdx (rowIdx)}
        <tr
          class:clickable-row={Boolean(onRowClick)}
          onclick={() => onRowClick?.(row)}
        >
          {#each columns as col (col.key)}
            {@const raw = col.sortValue ? col.sortValue(row) : undefined}
            {#if col.isRowHeader}
              <th scope="row" data-label={col.label} data-value={raw !== undefined ? String(raw) : undefined}>
                {@render col.cell(row, col)}
              </th>
            {:else}
              <td data-label={col.label} data-value={raw !== undefined ? String(raw) : undefined}>
                {@render col.cell(row, col)}
              </td>
            {/if}
          {/each}
        </tr>
      {:else}
        <tr>
          <td colspan={columns.length} class="empty-cell">No matching records.</td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<div class="sr-only" role="status" aria-live="polite">{statusText}</div>

<style>
  .clickable-row {
    cursor: pointer;
  }

  .empty-cell {
    padding: 1.5rem;
    text-align: center;
    color: var(--text-muted);
  }
</style>
