<script lang="ts">
  import type { Component } from 'svelte';
  import { PaneGroup, Pane, PaneResizer } from 'paneforge';
  import type { Unit, UnitMode } from '../lib/types/domain';
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import { renderLessonMarkdown, safeSetHTML } from '../lib/utils/sanitize';
  import { attachClosedByFallback } from '../lib/utils/polyfills';
  import { isMobileLayout } from '../lib/utils/media.svelte';
  import LessonPane from '../lib/components/LessonPane.svelte';
  import Tabs from '../lib/components/Tabs.svelte';
  import Icon from '../lib/components/Icon.svelte';

  let mobileExamTab = $state<'lesson' | 'runner'>('lesson');
  let mobileReportTab = $state<'edit' | 'preview'>('edit');
  let ModeComponent = $state<Component<{ unit: Unit }> | null>(null);
  const modeLoaders: Record<UnitMode, () => Promise<{ default: Component<{ unit: Unit }> }>> = {
    code: () => import('../lib/components/workspace/CodeWorkspace.svelte'),
    ctf: () => import('../lib/components/workspace/LabWorkspace.svelte'),
    network: () => import('../lib/components/workspace/NetworkWorkspace.svelte')
  };

  const examId = $derived(router.current.param);
  const activeExam = $derived(store.exams.find((e) => e.id === examId) ?? null);
  let activeTaskIdx = $state(0);
  let showReportEditor = $state(false);
  let instructionsEl = $state<HTMLDivElement | null>(null);
  let reportPreviewEl = $state<HTMLDivElement | null>(null);
  let submitDialogEl = $state<HTMLDialogElement | null>(null);

  $effect(() => {
    activeExam?.id;
    activeTaskIdx = 0;
  });

  $effect(() => {
    const el = instructionsEl;
    const md = activeExam?.instructionsMarkdown;
    if (!el || !md) return;
    let cancelled = false;
    void (async () => {
      const html = await renderLessonMarkdown(md);
      if (!cancelled && el) await safeSetHTML(el, html);
    })();
    return () => {
      cancelled = true;
    };
  });

  $effect(() => {
    const dlg = submitDialogEl;
    if (!dlg) return;

    const detachFallback = attachClosedByFallback(dlg);
    const onClose = () => {
      if (dlg.returnValue === 'confirm' && activeExam) {
        store.submitExam(activeExam.id);
      }
      dlg.returnValue = '';
    };

    dlg.addEventListener('close', onClose);
    return () => {
      detachFallback();
      dlg.removeEventListener('close', onClose);
    };
  });

  function formatTimer(sec: number): string {
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    return [h, m, s].map((v) => String(v).padStart(2, '0')).join(':');
  }

  const currentTaskUnit = $derived(
    activeExam ? store.getUnit(activeExam.tasks[activeTaskIdx]?.unitSlug ?? '') : undefined
  );

  $effect(() => {
    const mode = currentTaskUnit?.mode;
    if (!mode) {
      ModeComponent = null;
      return;
    }
    let cancelled = false;
    ModeComponent = null;
    void modeLoaders[mode]().then((mod) => {
      if (!cancelled) ModeComponent = mod.default;
    });
    return () => {
      cancelled = true;
    };
  });
  $effect(() => {
    const el = reportPreviewEl;
    const draft = activeExam?.reportDraft;
    if (!el || !draft || !showReportEditor) return;
    let cancelled = false;
    void (async () => {
      const html = await renderLessonMarkdown(draft);
      if (!cancelled && el) await safeSetHTML(el, html);
    })();
    return () => {
      cancelled = true;
    };
  });
</script>

{#if !activeExam}
  <div class="exam-index">
    <div class="flex items-end justify-between gap-4">
      <div>
        <h1 class="text-lg font-semibold m-0">Timed Skills Assessments &amp; Exams</h1>
        <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
          Commit-pinned PTSA practical assessments and timed algorithmic sprints.
        </p>
      </div>
    </div>

    <div class="exam-grid">
      {#each store.exams as ex (ex.id)}
        <div class="exam-card">
          <div class="flex items-start justify-between gap-2">
            <div>
              <h2 class="text-base font-semibold m-0">{ex.title}</h2>
              <p class="text-xs text-[var(--text-muted)] mt-1 mb-0">{ex.description}</p>
            </div>
            <span
              class="badge font-mono"
              class:badge-pass={ex.submitted}
              class:badge-warn={ex.started && !ex.submitted}
            >
              {ex.submitted ? `Scored ${ex.score} pts` : ex.started ? 'In Progress' : 'Ready'}
            </span>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-[var(--border)]">
            <div class="flex items-center gap-3 font-mono text-xs text-[var(--text-muted)] tabular-nums">
              <span>{ex.durationMinutes} min</span>
              <span>{ex.tasks.length} tasks</span>
              <span>commit {ex.commitSha}</span>
            </div>
            <a
              href={`/exams/${ex.id}`}
              onclick={(e) => handleNavClick(e, `/exams/${ex.id}`)}
              class="btn btn-primary"
            >
              {ex.submitted ? 'Review' : ex.started ? 'Resume Exam' : 'Open Exam'}
            </a>
          </div>
        </div>
      {/each}
    </div>
  </div>
{:else if !activeExam.started}
  <div class="exam-lobby">
    <div class="lobby-card">
      <div class="flex items-center justify-between gap-2 pb-3 border-b border-[var(--border)]">
        <span class="badge font-mono">Pinned Commit: {activeExam.commitSha}</span>
        <span class="badge font-mono tabular-nums">Duration: {activeExam.durationMinutes} min</span>
      </div>

      <div bind:this={instructionsEl} class="lesson-prose my-4"></div>

      <div class="flex items-center justify-between gap-3 pt-3 border-t border-[var(--border)]">
        <a href="/exams" onclick={(e) => handleNavClick(e, '/exams')} class="btn">Back to Exams</a>
        <button
          type="button"
          class="btn btn-primary"
          onclick={() => store.startExam(activeExam.id)}
        >
          <Icon name="play" size={14} />
          <span>Start Timed Attempt</span>
        </button>
      </div>
    </div>
  </div>
{:else}
  <div class="exam-active-shell">
    <div class="exam-bar">
      <div class="flex flex-wrap items-center gap-2 min-w-0">
        <span class="text-sm font-semibold truncate">{activeExam.title}</span>
        <span class="badge font-mono hidden sm:inline-flex">sha:{activeExam.commitSha}</span>
        <div class="flex flex-wrap items-center gap-1">
          {#each activeExam.tasks as t, idx (t.unitSlug)}
            {@const solved = Boolean(store.solvedUnits[t.unitSlug])}
            <button
              type="button"
              class="btn text-xs font-mono"
              class:btn-primary={!showReportEditor && idx === activeTaskIdx}
              onclick={() => {
                showReportEditor = false;
                activeTaskIdx = idx;
              }}
            >
              {#if solved}<Icon name="check" size={11} />{/if}
              <span>Task {idx + 1} ({t.points}p)</span>
            </button>
          {/each}
          <button
            type="button"
            class="btn text-xs font-mono"
            class:btn-primary={showReportEditor}
            onclick={() => {
              showReportEditor = true;
            }}
          >
            <Icon name="file-text" size={12} />
            <span>Written Report</span>
          </button>
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <span
          class="badge font-mono tabular-nums"
          class:badge-warn={!activeExam.submitted}
          class:badge-pass={activeExam.submitted}
        >
          <Icon name="clock" size={12} />
          <span>
            {activeExam.submitted ? `Submitted (${activeExam.score} pts)` : formatTimer(activeExam.remainingSeconds)}
          </span>
        </span>
        {#if !activeExam.submitted}
          <button
            type="button"
            class="btn btn-danger"
            onclick={() => submitDialogEl?.showModal()}
          >
            Submit Exam
          </button>
        {:else}
          <a href="/exams" onclick={(e) => handleNavClick(e, '/exams')} class="btn">Exit</a>
        {/if}
      </div>
    </div>

    {#if showReportEditor}
      <div class="exam-body">
        {#if isMobileLayout.matches}
          <Tabs
            idPrefix="exam-rep-mob"
            ariaLabel="Exam Report"
            tabs={[
              { id: 'edit', label: 'Edit report.md' },
              { id: 'preview', label: 'Preview' }
            ]}
            activeId={mobileReportTab}
            onchange={(id) => {
              mobileReportTab = id as 'edit' | 'preview';
            }}
          >
            {#snippet panel(tabId)}
              {#if tabId === 'edit'}
                <div class="flex flex-col gap-2">
                  <button
                    type="button"
                    class="btn text-xs self-end"
                    onclick={() => store.downloadArtifact(`${activeExam.id}-report.md`, activeExam.reportDraft)}
                  >
                    <Icon name="download" size={12} />
                    <span>Export .md</span>
                  </button>
                  <textarea
                    rows="14"
                    aria-label="Exam Written Report Markdown"
                    class="field-input font-mono text-xs w-full"
                    value={activeExam.reportDraft}
                    oninput={(e) => store.updateExamReport(activeExam.id, e.currentTarget.value)}
                  ></textarea>
                </div>
              {:else}
                <div bind:this={reportPreviewEl} class="lesson-prose"></div>
              {/if}
            {/snippet}
          </Tabs>
        {:else}
          <PaneGroup direction="horizontal" autoSaveId="academy-exam-report-split">
            <Pane defaultSize={50} minSize={28}>
              <div class="flex flex-col h-full bg-[var(--bg-surface)]">
                <div class="flex items-center justify-between px-3 py-2 border-b border-[var(--border)] bg-[var(--bg-elevated)]">
                  <span class="font-mono text-xs font-semibold">report.md</span>
                  <button
                    type="button"
                    class="btn text-xs"
                    onclick={() => store.downloadArtifact(`${activeExam.id}-report.md`, activeExam.reportDraft)}
                  >
                    <Icon name="download" size={12} />
                    <span>Export .md</span>
                  </button>
                </div>
                <textarea
                  aria-label="Exam Written Report Markdown"
                  class="flex-1 p-3 border-none bg-[var(--bg-canvas)] text-[var(--text-primary)] font-mono text-xs resize-none outline-none"
                  value={activeExam.reportDraft}
                  oninput={(e) => store.updateExamReport(activeExam.id, e.currentTarget.value)}
                ></textarea>
              </div>
            </Pane>
            <PaneResizer class="resizer-v" />
            <Pane defaultSize={50} minSize={28}>
              <div class="h-full overflow-y-auto p-4 bg-[var(--bg-surface)] scroller">
                <div bind:this={reportPreviewEl} class="lesson-prose"></div>
              </div>
            </Pane>
          </PaneGroup>
        {/if}
      </div>
    {:else if currentTaskUnit}
      <div class="exam-body">
        {#if isMobileLayout.matches}
          <Tabs
            idPrefix="exam-task-mob"
            ariaLabel="Exam Task"
            tabs={[
              { id: 'lesson', label: 'Instructions' },
              { id: 'runner', label: 'Workspace' }
            ]}
            activeId={mobileExamTab}
            onchange={(id) => {
              mobileExamTab = id as 'lesson' | 'runner';
            }}
          >
            {#snippet panel(tabId)}
              {#if tabId === 'lesson'}
                <LessonPane unit={currentTaskUnit} />
              {:else if ModeComponent}
                <div style="block-size: calc(100dvh - 165px); min-block-size: 400px;">
                  <ModeComponent unit={currentTaskUnit} />
                </div>
              {:else}
                <div class="p-4 font-mono text-xs text-[var(--text-muted)]">
                  Loading {currentTaskUnit.mode} task runner...
                </div>
              {/if}
            {/snippet}
          </Tabs>
        {:else}
          <PaneGroup direction="horizontal" autoSaveId="academy-exam-split">
            <Pane defaultSize={38} minSize={24}>
              <LessonPane unit={currentTaskUnit} />
            </Pane>
            <PaneResizer class="resizer-v" />
            <Pane defaultSize={62} minSize={30}>
              {#if ModeComponent}
                <ModeComponent unit={currentTaskUnit} />
              {:else}
                <div class="p-4 font-mono text-xs text-[var(--text-muted)]">
                  Loading {currentTaskUnit.mode} task runner...
                </div>
              {/if}
            </Pane>
          </PaneGroup>
        {/if}
      </div>
    {/if}
  </div>
{/if}

<dialog bind:this={submitDialogEl} aria-labelledby="submit-exam-title">
  <div class="modal-head">
    <h1 id="submit-exam-title" class="text-base font-semibold m-0">Submit Timed Exam?</h1>
  </div>
  <div class="modal-body">
    <p class="text-sm m-0 text-[var(--text-muted)]">
      Submitting locks all task attempts for <strong>{activeExam?.title}</strong> and finalizes your gradebook score. You cannot resume after submission.
    </p>
  </div>
  <form method="dialog" class="modal-foot">
    <!-- svelte-ignore a11y_autofocus -->
    <button value="cancel" autofocus class="btn">Cancel</button>
    <button value="confirm" class="btn btn-danger">Confirm Final Submit</button>
  </form>
</dialog>

<style>
  .exam-index,
  .exam-lobby {
    max-inline-size: 980px;
    margin-inline: auto;
    padding: 1.25rem 1rem;
    display: grid;
    gap: 1rem;
  }

  .exam-grid {
    display: grid;
    gap: 0.85rem;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
  }

  .exam-card,
  .lobby-card {
    padding: 1rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
    display: grid;
    gap: 0.85rem;
  }

  .exam-active-shell {
    display: flex;
    flex-direction: column;
    block-size: calc(100dvh - 44px);
    min-block-size: 520px;
  }

  .exam-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.45rem 0.75rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-surface);
  }

  .exam-body {
    flex: 1;
    min-block-size: 0;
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

  :global(.resizer-v) {
    inline-size: 5px;
    background: var(--border);
    cursor: col-resize;
  }
</style>
