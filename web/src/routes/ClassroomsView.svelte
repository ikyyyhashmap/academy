<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import { attachClosedByFallback } from '../lib/utils/polyfills';
  import SortableTable, { type TableColumn } from '../lib/components/SortableTable.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import type { Assignment, GradebookEntry, StudentRecord } from '../lib/types/domain';

  const selectedId = $derived(router.current.param ?? store.classrooms[0]?.id ?? '');
  const classroom = $derived(
    store.classrooms.find((c) => c.id === selectedId) ?? store.classrooms[0]
  );

  let joinDialogEl = $state<HTMLDialogElement | null>(null);
  let createDialogEl = $state<HTMLDialogElement | null>(null);
  let assignDialogEl = $state<HTMLDialogElement | null>(null);
  let inspectorPopoverEl = $state<HTMLDialogElement | null>(null);

  let inviteCodeInput = $state('');
  let joinError = $state('');
  let newClassName = $state('');
  let newClassTerm = $state('Spring 2027');
  let assignUnitSlug = $state(store.units[0].slug);
  let assignDueDate = $state('2026-12-18');
  let copiedInvite = $state(false);

  let inspectedCell = $state<{
    student: StudentRecord;
    assignment: Assignment;
    entry: GradebookEntry | undefined;
  } | null>(null);

  $effect(() => {
    const dialogs = [joinDialogEl, createDialogEl, assignDialogEl].filter(
      (d): d is HTMLDialogElement => d !== null
    );
    const cleanups: Array<() => void> = [];

    for (const dlg of dialogs) {
      cleanups.push(attachClosedByFallback(dlg));
      const onClose = () => {
        dlg.returnValue = '';
      };
      dlg.addEventListener('close', onClose);
      cleanups.push(() => dlg.removeEventListener('close', onClose));
    }

    return () => {
      for (const fn of cleanups) fn();
    };
  });

  async function submitJoin(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    const res = await store.joinClassroomByCode(inviteCodeInput);
    if (!res.ok) {
      joinError = res.error ?? 'Invalid code';
      return;
    }
    joinError = '';
    inviteCodeInput = '';
    joinDialogEl?.close('joined');
  }

  async function submitCreate(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    const created = await store.createClassroom(newClassName, newClassTerm);
    newClassName = '';
    createDialogEl?.close('created');
    router.navigate(`/classrooms/${created.id}`);
  }

  async function submitAssign(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (!classroom) return;
    await store.assignUnitToClassroom(classroom.id, assignUnitSlug, assignDueDate);
    assignDialogEl?.close('assigned');
  }

  async function copyInviteCode(): Promise<void> {
    try {
      await navigator.clipboard.writeText(classroom.inviteCode);
      copiedInvite = true;
      window.setTimeout(() => {
        copiedInvite = false;
      }, 1200);
    } catch {
      // Ignore clipboard restriction
    }
  }

  function findGrade(studentId: string, assignmentId: string): GradebookEntry | undefined {
    return classroom.grades.find(
      (g) => g.studentId === studentId && g.assignmentId === assignmentId
    );
  }

  function studentTotalScore(studentId: string): number {
    return classroom.assignments.reduce(
      (sum, a) => sum + (findGrade(studentId, a.id)?.score ?? 0),
      0
    );
  }

  const maxTotalPoints = $derived(
    classroom.assignments.reduce((sum, a) => sum + a.maxPoints, 0)
  );

  const avgClassPct = $derived.by(() => {
    if (!classroom.students.length || maxTotalPoints === 0) return 0;
    const totalEarned = classroom.students.reduce((acc, s) => acc + studentTotalScore(s.id), 0);
    return Math.round((totalEarned / (classroom.students.length * maxTotalPoints)) * 100);
  });

  const gradedCount = $derived(classroom.grades.filter((g) => g.status === 'graded').length);
  const completionRate = $derived(
    classroom.grades.length ? Math.round((gradedCount / classroom.grades.length) * 100) : 0
  );

  // Student assignment table
  type StudentAssignRow = Assignment & Record<string, unknown>;
  const studentColumns: TableColumn<StudentAssignRow>[] = [
    {
      key: 'title',
      label: 'Assignment',
      isRowHeader: true,
      sortValue: (a) => a.title,
      cell: assignTitleCell
    },
    {
      key: 'due',
      label: 'Due Date',
      sortValue: (a) => a.dueDate,
      cell: assignDueCell
    },
    {
      key: 'score',
      label: 'Score',
      type: 'number',
      sortValue: (a) => findGrade(store.activeUser.id, a.id)?.score ?? 0,
      cell: assignScoreCell
    },
    {
      key: 'status',
      label: 'Status',
      sortValue: (a) => findGrade(store.activeUser.id, a.id)?.status ?? 'missing',
      cell: assignStatusCell
    },
    {
      key: 'open',
      label: 'Launch',
      sortable: false,
      cell: assignOpenCell
    }
  ];

  // Teacher gradebook matrix columns
  type GradebookRow = StudentRecord & Record<string, unknown>;
  const teacherColumns = $derived<TableColumn<GradebookRow>[]>([
    {
      key: 'student',
      label: 'Student',
      isRowHeader: true,
      sortValue: (s) => s.name,
      cell: stuNameCell
    },
    ...classroom.assignments.map(
      (a): TableColumn<GradebookRow> => ({
        key: a.id,
        label: a.title.split(':')[0],
        type: 'number',
        sortValue: (s) => findGrade(s.id, a.id)?.score ?? 0,
        cell: gradeCell
      })
    ),
    {
      key: 'total',
      label: 'Total %',
      type: 'number',
      sortValue: (s) =>
        maxTotalPoints ? Math.round((studentTotalScore(s.id) / maxTotalPoints) * 100) : 0,
      cell: stuTotalCell
    }
  ]);

  function openInspector(student: StudentRecord, assignment: Assignment): void {
    inspectedCell = {
      student,
      assignment,
      entry: findGrade(student.id, assignment.id)
    };
    const el = inspectorPopoverEl as (HTMLDialogElement & { showPopover?: () => void }) | null;
    el?.showPopover?.();
  }
</script>

{#snippet assignTitleCell(a: StudentAssignRow)}
  <div>
    <div class="font-medium">{a.title}</div>
    <div class="font-mono text-[11px] text-[var(--text-muted)]">{a.targetType.toUpperCase()} · {a.targetSlug}</div>
  </div>
{/snippet}

{#snippet assignDueCell(a: StudentAssignRow)}
  <span class="font-mono text-xs tabular-nums">{a.dueDate}</span>
{/snippet}

{#snippet assignScoreCell(a: StudentAssignRow)}
  {@const g = findGrade(store.activeUser.id, a.id)}
  <span class="font-mono tabular-nums">{g?.score ?? 0}/{a.maxPoints}</span>
{/snippet}

{#snippet assignStatusCell(a: StudentAssignRow)}
  {@const st = findGrade(store.activeUser.id, a.id)?.status ?? 'missing'}
  <span
    class="badge font-mono"
    class:badge-pass={st === 'graded'}
    class:badge-warn={st === 'in_progress'}
  >
    {st}
  </span>
{/snippet}

{#snippet assignOpenCell(a: StudentAssignRow)}
  {@const href = a.targetType === 'exam' ? `/exams/${a.targetSlug}` : `/workspace/${a.targetSlug}`}
  <a {href} onclick={(e) => handleNavClick(e, href)} class="btn">Open</a>
{/snippet}

{#snippet stuNameCell(s: GradebookRow)}
  <div>
    <div class="font-medium">{s.name}</div>
    <div class="font-mono text-[11px] text-[var(--text-muted)]">@{s.handle}</div>
  </div>
{/snippet}

{#snippet gradeCell(s: GradebookRow, col: TableColumn<GradebookRow>)}
  {@const a = classroom.assignments.find((x) => x.id === col.key)}
  {#if a}
    {@const entry = findGrade(s.id, a.id)}
    <button
      type="button"
      class="grade-cell-btn font-mono tabular-nums"
      class:is-pass={entry?.status === 'graded' && entry.score === a.maxPoints}
      class:is-partial={entry?.status === 'graded' && entry.score < a.maxPoints}
      class:is-active={entry?.status === 'in_progress'}
      onclick={() => openInspector(s, a)}
    >
      {entry?.score ?? 0}/{a.maxPoints}
    </button>
  {/if}
{/snippet}

{#snippet stuTotalCell(s: GradebookRow)}
  {@const pct = maxTotalPoints ? Math.round((studentTotalScore(s.id) / maxTotalPoints) * 100) : 0}
  <span class="font-mono font-semibold tabular-nums">{pct}%</span>
{/snippet}

<div class="page-shell">
  <div class="class-header">
    <div class="w-full sm:w-auto sm:flex sm:flex-wrap sm:items-center sm:gap-2">
      <select
        aria-label="Select Classroom"
        class="field-input font-mono text-xs w-full sm:hidden"
        value={classroom.id}
        onchange={(e) => router.navigate(`/classrooms/${e.currentTarget.value}`)}
      >
        {#each store.classrooms as cls (cls.id)}
          <option value={cls.id}>{cls.name}</option>
        {/each}
      </select>

      <div class="hidden sm:flex flex-wrap items-center gap-2">
        {#each store.classrooms as cls (cls.id)}
          <a
            href={`/classrooms/${cls.id}`}
            onclick={(e) => handleNavClick(e, `/classrooms/${cls.id}`)}
            class="btn"
            class:btn-primary={cls.id === classroom.id}
          >
            <Icon name="users" size={14} />
            <span>{cls.name}</span>
          </a>
        {/each}
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      {#if store.role === 'student'}
        <button type="button" class="btn btn-primary" onclick={() => joinDialogEl?.showModal()}>
          <Icon name="plus" size={14} />
          <span>Join by Code</span>
        </button>
      {:else}
        <button type="button" class="btn" onclick={() => assignDialogEl?.showModal()}>
          <Icon name="plus" size={14} />
          <span>Assign Unit</span>
        </button>
        <button type="button" class="btn btn-primary" onclick={() => createDialogEl?.showModal()}>
          <Icon name="plus" size={14} />
          <span>New Classroom</span>
        </button>
      {/if}
    </div>
  </div>

  <div class="summary-strip">
    <div>
      <h1 class="text-base font-semibold m-0">{classroom.name}</h1>
      <div class="text-xs text-[var(--text-muted)]">
        {classroom.term} · {classroom.instructorName}
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-3">
      <button type="button" class="btn font-mono text-xs" onclick={copyInviteCode}>
        <span>Invite: {classroom.inviteCode}</span>
        <Icon name={copiedInvite ? 'check' : 'copy'} size={12} />
      </button>
      {#if store.role === 'instructor'}
        <span class="badge font-mono tabular-nums">{classroom.students.length} students</span>
        <span class="badge font-mono tabular-nums">Avg: {avgClassPct}%</span>
        <span class="badge font-mono tabular-nums">Completion: {completionRate}%</span>
      {/if}
    </div>
  </div>

  {#if store.role === 'student'}
    <SortableTable
      id="student-assignments-table"
      caption={`Assigned Coursework for ${store.activeUser.name}`}
      columns={studentColumns}
      rows={classroom.assignments as StudentAssignRow[]}
    />
  {:else}
    <SortableTable
      id="teacher-gradebook-table"
      caption="Cohort Gradebook Matrix (click any cell to inspect submission details)"
      columns={teacherColumns}
      rows={classroom.students as GradebookRow[]}
      stackOnMobile={false}
    />
  {/if}
</div>

<!-- Student: Join Classroom Modal -->
<dialog bind:this={joinDialogEl} closedby="any" aria-labelledby="join-modal-title">
  <div class="modal-head">
    <h1 id="join-modal-title" class="text-base font-semibold m-0">Join Classroom Cohort</h1>
  </div>
  <form onsubmit={submitJoin}>
    <div class="modal-body grid gap-2">
      <label class="grid gap-1">
        <span class="text-xs font-semibold">Invite Code</span>
        <!-- svelte-ignore a11y_autofocus -->
        <input
          type="text"
          class="field-input font-mono"
          placeholder="e.g. NETSEC-410-K9 or SYS-302-M4"
          autofocus
          bind:value={inviteCodeInput}
        />
      </label>
      {#if joinError}
        <div class="text-xs text-[var(--status-fail)]">{joinError}</div>
      {/if}
    </div>
    <div class="modal-foot">
      <button type="button" class="btn" onclick={() => joinDialogEl?.close('cancel')}>Cancel</button>
      <button type="submit" class="btn btn-primary">Join Classroom</button>
    </div>
  </form>
</dialog>

<!-- Teacher: Create Classroom Modal -->
<dialog bind:this={createDialogEl} closedby="any" aria-labelledby="create-modal-title">
  <div class="modal-head">
    <h1 id="create-modal-title" class="text-base font-semibold m-0">Create Classroom</h1>
  </div>
  <form onsubmit={submitCreate}>
    <div class="modal-body grid gap-3">
      <label class="grid gap-1">
        <span class="text-xs font-semibold">Classroom Name</span>
        <!-- svelte-ignore a11y_autofocus -->
        <input type="text" class="field-input" placeholder="e.g. CS-450 Offensive Security" autofocus bind:value={newClassName} required />
      </label>
      <label class="grid gap-1">
        <span class="text-xs font-semibold">Term</span>
        <input type="text" class="field-input font-mono" bind:value={newClassTerm} required />
      </label>
    </div>
    <div class="modal-foot">
      <button type="button" class="btn" onclick={() => createDialogEl?.close('cancel')}>Cancel</button>
      <button type="submit" class="btn btn-primary">Create Cohort</button>
    </div>
  </form>
</dialog>

<!-- Teacher: Assign Unit Modal -->
<dialog bind:this={assignDialogEl} closedby="any" aria-labelledby="assign-modal-title">
  <div class="modal-head">
    <h1 id="assign-modal-title" class="text-base font-semibold m-0">Assign Unit to {classroom.name}</h1>
  </div>
  <form onsubmit={submitAssign}>
    <div class="modal-body grid gap-3">
      <label class="grid gap-1">
        <span class="text-xs font-semibold">Catalog Unit</span>
        <select class="field-input font-mono text-xs" bind:value={assignUnitSlug}>
          {#each store.units as u (u.slug)}
            <option value={u.slug}>[{u.mode}] {u.title} ({u.points} pts)</option>
          {/each}
        </select>
      </label>
      <label class="grid gap-1">
        <span class="text-xs font-semibold">Due Date</span>
        <input type="date" class="field-input font-mono" bind:value={assignDueDate} />
      </label>
    </div>
    <div class="modal-foot">
      <button type="button" class="btn" onclick={() => assignDialogEl?.close('cancel')}>Cancel</button>
      <button type="submit" class="btn btn-primary">Assign</button>
    </div>
  </form>
</dialog>

<!-- Teacher: Submission Inspector Non-Modal Popover Drawer -->
<dialog
  bind:this={inspectorPopoverEl}
  popover="auto"
  class="drawer-popover scroller"
  aria-labelledby="inspector-title"
>
  {#if inspectedCell}
    <div class="modal-head flex items-center justify-between">
      <div>
        <h2 id="inspector-title" class="text-sm font-semibold m-0">{inspectedCell.student.name}</h2>
        <div class="font-mono text-xs text-[var(--text-muted)]">@{inspectedCell.student.handle}</div>
      </div>
      <button
        type="button"
        class="btn btn-ghost"
        onclick={() => (inspectorPopoverEl as HTMLDialogElement & { hidePopover?: () => void })?.hidePopover?.()}
        aria-label="Close submission inspector"
      >
        <Icon name="x" size={15} />
      </button>
    </div>
    <div class="modal-body grid gap-3">
      <div class="text-xs font-semibold">{inspectedCell.assignment.title}</div>
      <div class="flex items-center gap-2">
        <span class="badge font-mono">
          {inspectedCell.entry?.status ?? 'missing'}
        </span>
        <span class="font-mono text-xs tabular-nums">
          Score: {inspectedCell.entry?.score ?? 0}/{inspectedCell.assignment.maxPoints}
        </span>
      </div>
      <div class="text-xs text-[var(--text-muted)]">
        Submitted: {inspectedCell.entry?.submittedAt ?? 'Not submitted'}
      </div>
      <div class="detail-box font-mono text-xs">
        {inspectedCell.entry?.detail ?? 'No execution record yet.'}
      </div>
    </div>
  {/if}
</dialog>

<style>
  .page-shell {
    max-inline-size: 1240px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.85rem;
  }

  .class-header,
  .summary-strip {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
  }

  .summary-strip {
    padding: 0.75rem 0.9rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .grade-cell-btn {
    padding: 0.25rem 0.5rem;
    border-radius: 3px;
    border: 1px solid var(--border);
    background: var(--bg-elevated);
    color: var(--text-muted);
    font-size: 12px;
    cursor: pointer;
  }

  .grade-cell-btn:hover {
    border-color: var(--accent);
    color: var(--text-primary);
  }

  .grade-cell-btn.is-pass {
    border-color: color-mix(in srgb, var(--status-pass) 45%, transparent);
    background: var(--status-pass-soft);
    color: var(--status-pass);
  }

  .grade-cell-btn.is-partial {
    border-color: color-mix(in srgb, var(--status-info) 45%, transparent);
    background: var(--status-info-soft);
    color: var(--status-info);
  }

  .grade-cell-btn.is-active {
    border-color: color-mix(in srgb, var(--status-warn) 45%, transparent);
    background: var(--status-warn-soft);
    color: var(--status-warn);
  }

  .modal-head {
    padding: 0.9rem 1rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .modal-body {
    padding: 1rem;
  }

  .modal-foot {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
    padding: 0.75rem 1rem;
    border-block-start: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .detail-box {
    padding: 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }
</style>
