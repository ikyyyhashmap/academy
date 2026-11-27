<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import type { CourseSection } from '../lib/types/domain';

  const slug = $derived(router.current.param);
  const course = $derived(
    store.courses.find((c) => c.slug === slug) ?? store.courses[0]
  );

  function isSectionDone(sec: CourseSection): boolean {
    if (sec.unitSlug) return Boolean(store.solvedUnits[sec.unitSlug]);
    if (sec.examId) return Boolean(store.exams.find((e) => e.id === sec.examId)?.submitted);
    return false;
  }

  const allSections = $derived(course.modules.flatMap((m) => m.sections));
  const doneCount = $derived(allSections.filter(isSectionDone).length);
  const progressPct = $derived(
    allSections.length ? Math.round((doneCount / allSections.length) * 100) : 0
  );
</script>

<div class="page-shell">
  <div class="flex items-center gap-2 text-xs">
    <a href="/courses" onclick={(e) => handleNavClick(e, '/courses')} class="btn btn-ghost text-xs">
      <span>Courses &amp; Catalog</span>
    </a>
    <Icon name="chevron-right" size={13} class="text-[var(--text-muted)]" />
    <span class="font-mono text-[var(--text-muted)]">{course.track}</span>
  </div>

  <div class="course-hero">
    <div class="min-w-0 flex-1">
      <div class="flex items-center gap-2 mb-1">
        <span class="badge font-mono">{course.difficulty}</span>
        <span class="badge font-mono tabular-nums">{course.modules.length} modules</span>
      </div>
      <h1 class="text-lg font-semibold m-0">{course.title}</h1>
      <p class="text-xs text-[var(--text-muted)] m-0 mt-1">{course.summary}</p>
    </div>

    <div class="progress-box">
      <div class="font-mono text-xs tabular-nums mb-1.5">
        {doneCount}/{allSections.length} sections ({progressPct}%)
      </div>
      <div class="track" aria-hidden="true">
        <div class="fill" style={`width: ${progressPct}%`}></div>
      </div>
    </div>
  </div>

  <div class="modules-list">
    {#each course.modules as mod (mod.id)}
      {@const modDone = mod.sections.filter(isSectionDone).length}
      <details class="module-card" open>
        <summary class="module-summary">
          <div>
            <div class="text-sm font-semibold">{mod.title}</div>
            <div class="text-xs text-[var(--text-muted)]">{mod.description}</div>
          </div>
          <span class="badge font-mono tabular-nums">{modDone}/{mod.sections.length}</span>
        </summary>

        <div class="section-list">
          {#each mod.sections as sec (sec.id)}
            {@const done = isSectionDone(sec)}
            {@const href = sec.examId ? `/exams/${sec.examId}` : `/workspace/${sec.unitSlug}`}
            <a {href} onclick={(e) => handleNavClick(e, href)} class="section-row">
              <div class="flex items-center gap-2.5 min-w-0">
                <span class="badge font-mono" class:badge-pass={done}>
                  {#if done}
                    <Icon name="check" size={11} />
                  {:else}
                    <Icon name={sec.kind === 'assessment' ? 'shield' : sec.kind === 'lab' ? 'network' : 'book'} size={11} />
                  {/if}
                  <span>{sec.kind}</span>
                </span>
                <span class="text-xs font-medium truncate">{sec.title}</span>
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <span class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums">
                  {sec.durationMin}m
                </span>
                <Icon name="chevron-right" size={13} class="text-[var(--text-muted)]" />
              </div>
            </a>
          {/each}
        </div>
      </details>
    {/each}
  </div>
</div>

<style>
  .page-shell {
    max-inline-size: 960px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.9rem;
  }

  .course-hero {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 1rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .progress-box {
    min-inline-size: 190px;
  }

  .track {
    block-size: 6px;
    border-radius: 3px;
    background: var(--bg-elevated);
    overflow: hidden;
  }

  .fill {
    block-size: 100%;
    background: var(--status-pass);
  }

  .modules-list {
    display: grid;
    gap: 0.75rem;
  }

  .module-card {
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
    overflow: hidden;
  }

  .module-summary {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.75rem 0.9rem;
    background: var(--bg-elevated);
    cursor: pointer;
    list-style: none;
  }

  .section-list {
    display: grid;
    border-block-start: 1px solid var(--border);
  }

  .section-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.6rem 0.9rem;
    border-block-end: 1px solid var(--border);
    color: var(--text-primary);
    text-decoration: none;
  }

  .section-row:last-child {
    border-block-end: none;
  }

  .section-row:hover {
    background: var(--bg-elevated);
  }
</style>
