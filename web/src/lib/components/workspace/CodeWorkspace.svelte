<script lang="ts">
  import { PaneGroup, Pane, PaneResizer } from 'paneforge';
  import { basicSetup, EditorView } from 'codemirror';
  import { Compartment, EditorState } from '@codemirror/state';
  import { python } from '@codemirror/lang-python';
  import { cpp } from '@codemirror/lang-cpp';
  import { go } from '@codemirror/lang-go';
  import { oneDark } from '@codemirror/theme-one-dark';
  import type { CodeLanguage, Submission, Unit } from '../../types/domain';
  import { store } from '../../stores/mockStore.svelte';
  import { theme } from '../../utils/theme.svelte';
  import { renderLessonMarkdown, safeSetHTML } from '../../utils/sanitize';
  import Tabs from '../Tabs.svelte';
  import Icon from '../Icon.svelte';

  interface Props {
    unit: Unit;
  }

  let { unit }: Props = $props();

  const availableLangs = $derived(unit.code?.languages ?? ['python']);
  let selectedLang = $state<CodeLanguage>('python');
  let drafts = $state<Record<string, string>>({});
  let activePanelTab = $state('tests');
  let customCases = $state<Array<{ id: string; label: string; input: string; expected: string }>>([]);
  let activeCaseId = $state('case-0');
  let revealEditorial = $state(false);
  let editorialEl = $state<HTMLDivElement | null>(null);
  let isRunning = $state(false);
  let isSubmitting = $state(false);
  let runOutput = $state<{
    passed: boolean;
    stdout: string;
    expected: string;
    runtimeMs: number;
  } | null>(null);
  let lastSubmission = $state<Submission | null>(null);

  let editorHost = $state<HTMLDivElement | null>(null);
  let editorView: EditorView | null = null;
  const langCompartment = new Compartment();
  const themeCompartment = new Compartment();
  const prefsCompartment = new Compartment();

  function prefsExtension(fontSize: number, tabSize: number) {
    return [
      EditorState.tabSize.of(tabSize),
      EditorView.theme({
        '&': { height: '100%', fontSize: `${fontSize}px`, fontFamily: 'var(--font-mono)' },
        '.cm-scroller': { overflow: 'auto', fontFamily: 'var(--font-mono)' }
      })
    ];
  }

  function langExtension(lang: CodeLanguage) {
    if (lang === 'cpp') return cpp();
    if (lang === 'go') return go();
    return python();
  }

  function themeExtension(scheme: 'light' | 'dark') {
    if (scheme === 'dark') return oneDark;
    return EditorView.theme(
      {
        '&': { backgroundColor: '#ffffff', color: '#16181c' },
        '.cm-gutters': { backgroundColor: '#f6f6f3', color: '#5a606c', borderRight: '1px solid #d8d8d0' }
      },
      { dark: false }
    );
  }

  function draftKey(lang: CodeLanguage): string {
    return `${unit.slug}:${lang}`;
  }

  function getCode(lang: CodeLanguage): string {
    const k = draftKey(lang);
    return drafts[k] ?? unit.code?.templates[lang] ?? '';
  }

  // Sync defaults when switching units
  $effect(() => {
    const langs = unit.code?.languages ?? ['python'];
    if (!langs.includes(selectedLang)) {
      selectedLang = langs[0];
    }
    const samples = unit.code?.sampleTests ?? [];
    customCases = samples.map((s, idx) => ({
      id: `case-${idx}`,
      label: `Case ${idx + 1}`,
      input: s.input,
      expected: s.expectedOutput
    }));
    activeCaseId = customCases[0]?.id ?? 'case-0';
    revealEditorial = false;
    runOutput = null;
    lastSubmission = null;
  });

  $effect(() => {
    const el = editorialEl;
    const isVisible = activePanelTab === 'editorial' && (revealEditorial || Boolean(store.solvedUnits[unit.slug]));
    if (!el || !isVisible) return;
    let cancelled = false;
    void (async () => {
      const html = await renderLessonMarkdown(store.getCodeEditorial(unit.slug));
      if (!cancelled && el) await safeSetHTML(el, html);
    })();
    return () => {
      cancelled = true;
    };
  });

  // Mount CodeMirror 6 editor
  $effect(() => {
    const host = editorHost;
    if (!host) return;

    const initialDoc = getCode(selectedLang);
    const view = new EditorView({
      state: EditorState.create({
        doc: initialDoc,
        extensions: [
          basicSetup,
          langCompartment.of(langExtension(selectedLang)),
          themeCompartment.of(themeExtension(theme.effectiveTheme)),
          prefsCompartment.of(prefsExtension(store.preferences.editorFontSize, store.preferences.tabSize)),
          EditorView.updateListener.of((update) => {
            if (update.docChanged) {
              drafts[draftKey(selectedLang)] = update.state.doc.toString();
            }
          })
        ]
      }),
      parent: host
    });

    editorView = view;
    return () => {
      view.destroy();
      editorView = null;
    };
  });

  // Reconfigure language & document when unit/language changes
  $effect(() => {
    const lang = selectedLang;
    const slug = unit.slug;
    if (!editorView) return;
    const expectedText = drafts[`${slug}:${lang}`] ?? unit.code?.templates[lang] ?? '';
    const currentText = editorView.state.doc.toString();

    editorView.dispatch({
      effects: langCompartment.reconfigure(langExtension(lang)),
      ...(currentText !== expectedText
        ? { changes: { from: 0, to: currentText.length, insert: expectedText } }
        : {})
    });
  });

  // Reconfigure theme when user switches Light/Dark mode
  $effect(() => {
    const scheme = theme.effectiveTheme;
    if (!editorView) return;
    editorView.dispatch({
      effects: themeCompartment.reconfigure(themeExtension(scheme))
    });
  });

  // Reconfigure fontSize & tabSize from Settings
  $effect(() => {
    const fontSize = store.preferences.editorFontSize;
    const tabSize = store.preferences.tabSize;
    if (!editorView) return;
    editorView.dispatch({
      effects: prefsCompartment.reconfigure(prefsExtension(fontSize, tabSize))
    });
  });

  function resetTemplate(): void {
    const tpl = unit.code?.templates[selectedLang] ?? '';
    drafts[draftKey(selectedLang)] = tpl;
    if (editorView) {
      editorView.dispatch({
        changes: { from: 0, to: editorView.state.doc.length, insert: tpl }
      });
    }
  }

  const activeCase = $derived(customCases.find((c) => c.id === activeCaseId) ?? customCases[0]);

  function addCustomCase(): void {
    const nextIdx = customCases.length + 1;
    const id = `case-${Date.now().toString().slice(-3)}`;
    customCases = [
      ...customCases,
      { id, label: `Case ${nextIdx}`, input: customCases[0]?.input ?? '', expected: '' }
    ];
    activeCaseId = id;
  }

  async function handleRun(): Promise<void> {
    isRunning = true;
    activePanelTab = 'output';
    runOutput = await store.runSampleTests(unit.slug, selectedLang, getCode(selectedLang), activeCase?.input);
    isRunning = false;
  }

  async function handleSubmit(): Promise<void> {
    isSubmitting = true;
    activePanelTab = 'output';
    lastSubmission = await store.submitCode(unit.slug, selectedLang, getCode(selectedLang));
    isSubmitting = false;
  }

  const unitSubmissions = $derived(store.submissions.filter((s) => s.unitSlug === unit.slug));
</script>

<div class="code-workspace">
  <div class="code-toolbar">
    <div class="flex items-center gap-2">
      <label for="lang-select" class="sr-only">Language</label>
      <select
        id="lang-select"
        class="field-input font-mono text-xs"
        bind:value={selectedLang}
      >
        {#each availableLangs as lang (lang)}
          <option value={lang}>{lang}</option>
        {/each}
      </select>
      <button type="button" class="btn btn-ghost text-xs" onclick={resetTemplate}>
        <Icon name="rotate" size={13} />
        <span>Reset Stub</span>
      </button>
      {#if store.preferences.vimMode}
        <span class="badge badge-info font-mono" title="Vim keybindings preference enabled">VIM</span>
      {/if}
    </div>

    <div class="flex items-center gap-2">
      <button
        type="button"
        class="btn"
        disabled={isRunning || isSubmitting}
        onclick={handleRun}
      >
        <Icon name="play" size={13} />
        <span>{isRunning ? 'Running...' : 'Run'}</span>
      </button>
      <button
        type="button"
        class="btn btn-primary"
        disabled={isRunning || isSubmitting}
        onclick={handleSubmit}
      >
        <Icon name="check" size={13} />
        <span>{isSubmitting ? 'Judging (nsjail)...' : 'Submit'}</span>
      </button>
    </div>
  </div>

  <div class="code-panes">
    <PaneGroup direction="vertical">
      <Pane defaultSize={62} minSize={25}>
        <div bind:this={editorHost} class="editor-host"></div>
      </Pane>

      <PaneResizer class="resizer-h" />

      <Pane defaultSize={38} minSize={20}>
        <Tabs
          idPrefix="code-bottom"
          ariaLabel="Execution Panels"
          tabs={[
            { id: 'tests', label: 'Test Cases', badge: String(customCases.length) },
            {
              id: 'output',
              label: 'Output & Verdicts',
              badge: lastSubmission?.verdict
            },
            {
              id: 'history',
              label: 'Submissions',
              badge: String(unitSubmissions.length)
            },
            { id: 'editorial', label: 'Editorial' }
          ]}
          activeId={activePanelTab}
          onchange={(id) => {
            activePanelTab = id;
          }}
        >
          {#snippet panel(tabId)}
            {#if tabId === 'tests'}
              <div class="grid gap-2.5">
                <div class="flex flex-wrap items-center gap-1.5">
                  {#each customCases as tc (tc.id)}
                    <button
                      type="button"
                      class="btn text-xs font-mono"
                      class:btn-primary={tc.id === activeCaseId}
                      onclick={() => {
                        activeCaseId = tc.id;
                      }}
                    >
                      {tc.label}
                    </button>
                  {/each}
                  <button type="button" class="btn btn-ghost text-xs font-mono" onclick={addCustomCase}>
                    <Icon name="plus" size={12} />
                    <span>Add Case</span>
                  </button>
                </div>
                {#if activeCase}
                  <label class="grid gap-1">
                    <span class="text-xs font-semibold">Stdin ({activeCase.label})</span>
                    <textarea
                      rows="4"
                      class="field-input font-mono text-xs"
                      bind:value={activeCase.input}
                    ></textarea>
                  </label>
                  {#if activeCase.expected}
                    <div class="text-xs">
                      <span class="font-semibold">Expected Output:</span>
                      <pre class="sample-box font-mono">{activeCase.expected}</pre>
                    </div>
                  {/if}
                {/if}
              </div>
            {:else if tabId === 'output'}
              <div class="grid gap-3">
                {#if isRunning || isSubmitting}
                  <div class="badge badge-warn font-mono">
                    Executing inside nsjail sandbox (zero network, cgroups enforced)...
                  </div>
                {:else if lastSubmission}
                  <div class="verdict-card">
                    <div class="flex items-center justify-between gap-2 mb-2">
                      <span
                        class="badge font-mono"
                        class:badge-pass={lastSubmission.verdict === 'AC'}
                        class:badge-fail={lastSubmission.verdict !== 'AC'}
                      >
                        Verdict: {lastSubmission.verdict}
                      </span>
                      <span class="font-mono text-xs tabular-nums text-[var(--text-muted)]">
                        {lastSubmission.passedTests}/{lastSubmission.totalTests} tests · {lastSubmission.runtimeMs} ms · {lastSubmission.memoryMb} MB
                      </span>
                    </div>
                    {#if lastSubmission.verdict === 'AC'}
                      <div class="grid sm:grid-cols-2 gap-2 mb-2 text-[11px] font-mono tabular-nums">
                        <div class="p-2 rounded border border-[var(--border)] bg-[var(--bg-canvas)]">
                          Runtime: {lastSubmission.runtimeMs} ms · Beats 84.2%
                        </div>
                        <div class="p-2 rounded border border-[var(--border)] bg-[var(--bg-canvas)]">
                          Memory: {lastSubmission.memoryMb} MB · Beats 79.6%
                        </div>
                      </div>
                    {/if}
                    <pre class="sample-box font-mono">{lastSubmission.stdout}</pre>
                  </div>
                {:else if runOutput}
                  <div class="verdict-card">
                    <div class="flex items-center justify-between gap-2 mb-2">
                      <span
                        class="badge font-mono"
                        class:badge-pass={runOutput.passed}
                        class:badge-fail={!runOutput.passed}
                      >
                        {runOutput.passed ? 'Sample Passed' : 'Sample Mismatch'}
                      </span>
                      <span class="font-mono text-xs tabular-nums text-[var(--text-muted)]">
                        {runOutput.runtimeMs} ms
                      </span>
                    </div>
                    <div class="grid md:grid-cols-2 gap-2">
                      <div>
                        <div class="text-[11px] font-semibold text-[var(--text-muted)] mb-1">Actual Stdout</div>
                        <pre class="sample-box font-mono">{runOutput.stdout}</pre>
                      </div>
                      <div>
                        <div class="text-[11px] font-semibold text-[var(--text-muted)] mb-1">Expected</div>
                        <pre class="sample-box font-mono">{runOutput.expected}</pre>
                      </div>
                    </div>
                  </div>
                {:else}
                  <div class="text-xs text-[var(--text-muted)]">
                    Click <strong>Run</strong> to test sample/custom input or <strong>Submit</strong> to evaluate hidden tests.
                  </div>
                {/if}
              </div>
            {:else if tabId === 'history'}
              <div class="grid gap-2">
                {#each unitSubmissions as sub (sub.id)}
                  <div class="sub-row">
                    <div class="flex items-center gap-2">
                      <span
                        class="badge font-mono"
                        class:badge-pass={sub.verdict === 'AC'}
                        class:badge-fail={sub.verdict !== 'AC'}
                      >
                        {sub.verdict}
                      </span>
                      <span class="font-mono text-xs">{sub.language}</span>
                      <span class="font-mono text-xs tabular-nums text-[var(--text-muted)]">
                        {sub.passedTests}/{sub.totalTests}
                      </span>
                    </div>
                    <div class="font-mono text-xs tabular-nums text-[var(--text-muted)]">
                      {sub.runtimeMs} ms · {sub.memoryMb} MB · {sub.timestamp}
                    </div>
                  </div>
                {:else}
                  <div class="text-xs text-[var(--text-muted)]">No submissions recorded yet.</div>
                {/each}
              </div>
            {:else}
              {#if revealEditorial || store.solvedUnits[unit.slug]}
                <div bind:this={editorialEl} class="lesson-prose"></div>
              {:else}
                <div class="flex items-center justify-between gap-2 p-3 border border-[var(--border)] rounded bg-[var(--bg-elevated)]">
                  <span class="text-xs text-[var(--text-muted)]">
                    Editorial is hidden until Accepted (AC).
                  </span>
                  <button type="button" class="btn text-xs" onclick={() => { revealEditorial = true; }}>
                    Reveal Editorial
                  </button>
                </div>
              {/if}
            {/if}
          {/snippet}
        </Tabs>
      </Pane>
    </PaneGroup>
  </div>
</div>

<style>
  .code-workspace {
    display: flex;
    flex-direction: column;
    block-size: 100%;
    min-block-size: 0;
    background: var(--bg-surface);
  }

  .code-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.45rem 0.75rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .code-panes {
    flex: 1;
    min-block-size: 0;
  }

  .editor-host {
    block-size: 100%;
    overflow: hidden;
  }

  .sample-box {
    margin: 0.25rem 0 0;
    padding: 0.5rem 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-canvas);
    font-size: 12px;
    overflow-x: auto;
  }

  .verdict-card {
    padding: 0.6rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }

  .sub-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.45rem 0.6rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }

  :global(.resizer-h) {
    block-size: 5px;
    background: var(--border);
    cursor: row-resize;
  }

  :global(.resizer-h:hover) {
    background: var(--accent);
  }
</style>
