<script lang="ts">
  import { basicSetup, EditorView } from 'codemirror';
  import { Compartment, EditorState } from '@codemirror/state';
  import { python } from '@codemirror/lang-python';
  import { oneDark } from '@codemirror/theme-one-dark';
  import Tabs from '../lib/components/Tabs.svelte';
  import TerminalTabs, { type TerminalTabSpec } from '../lib/components/TerminalTabs.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import { theme } from '../lib/utils/theme.svelte';
  import { store } from '../lib/stores/mockStore.svelte';

  let activeMode = $state('code');
  let stdinText = $state('10.20.4.0/24\n10.20.4.19\n');
  let stdoutText = $state('Click Run Snippet to test inside an ephemeral nsjail scratchpad.');
  let isRunning = $state(false);

  let editorHost = $state<HTMLDivElement | null>(null);
  let editorView: EditorView | null = null;
  const themeComp = new Compartment();
  const prefsComp = new Compartment();

  function prefsExtension(fontSize: number, tabSize: number) {
    return [
      EditorState.tabSize.of(tabSize),
      EditorView.theme({
        '&': { height: '100%', fontSize: `${fontSize}px`, fontFamily: 'var(--font-mono)' },
        '.cm-scroller': { overflow: 'auto', fontFamily: 'var(--font-mono)' }
      })
    ];
  }

  let scratchCode = `# Scratchpad (Python 3.12 · nsjail --network none)
import ipaddress, sys

lines = [l.strip() for l in sys.stdin if l.strip()]
if len(lines) >= 2:
    net = ipaddress.ip_network(lines[0], strict=False)
    ip = ipaddress.ip_address(lines[1])
    print(f"{ip} in {net}: {ip in net}")
`;

  let termTabs = $state<TerminalTabSpec[]>([
    {
      id: 'pg-ws-1',
      label: 'Sandbox Shell',
      deviceKind: 'linux-webshell',
      prompt: 'student@playground:~$ '
    }
  ]);
  let activeTermId = $state('pg-ws-1');

  $effect(() => {
    if (!editorHost || activeMode !== 'code') return;

    const view = new EditorView({
      state: EditorState.create({
        doc: scratchCode,
        extensions: [
          basicSetup,
          python(),
          themeComp.of(
            theme.effectiveTheme === 'dark'
              ? oneDark
              : EditorView.theme({ '&': { backgroundColor: '#ffffff', color: '#16181c' } }, { dark: false })
          ),
          prefsComp.of(prefsExtension(store.preferences.editorFontSize, store.preferences.tabSize)),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) scratchCode = u.state.doc.toString();
          })
        ]
      }),
      parent: editorHost
    });
    editorView = view;

    return () => {
      view.destroy();
      editorView = null;
    };
  });

  $effect(() => {
    const scheme = theme.effectiveTheme;
    if (!editorView) return;
    editorView.dispatch({
      effects: themeComp.reconfigure(
        scheme === 'dark'
          ? oneDark
          : EditorView.theme({ '&': { backgroundColor: '#ffffff', color: '#16181c' } }, { dark: false })
      )
    });
  });

  $effect(() => {
    const fontSize = store.preferences.editorFontSize;
    const tabSize = store.preferences.tabSize;
    if (!editorView) return;
    editorView.dispatch({
      effects: prefsComp.reconfigure(prefsExtension(fontSize, tabSize))
    });
  });

  async function runScratch(): Promise<void> {
    isRunning = true;
    await new Promise((r) => setTimeout(r, 260));
    const lines = stdinText.trim().split('\n');
    stdoutText = lines.length >= 2 ? `${lines[1]} in ${lines[0]}: True\n[nsjail exit 0 · 14 ms · 9.1 MB]` : 'OK (0 lines)';
    isRunning = false;
  }
</script>

<div class="playground-shell">
  <Tabs
    idPrefix="playground"
    ariaLabel="Playground Environment"
    tabs={[
      { id: 'code', label: 'Code Scratchpad (nsjail)' },
      { id: 'terminal', label: 'Linux Container Shell (Podman)' }
    ]}
    activeId={activeMode}
    onchange={(id) => {
      activeMode = id;
    }}
  >
    {#snippet panel(tabId)}
      {#if tabId === 'code'}
        <div class="scratch-grid">
          <div class="scratch-editor-card">
            <div class="scratch-bar">
              <div class="flex items-center gap-2">
                <span class="font-mono text-xs">scratch.py</span>
                {#if store.preferences.vimMode}
                  <span class="badge badge-info font-mono">VIM</span>
                {/if}
              </div>
              <button type="button" class="btn btn-primary" disabled={isRunning} onclick={runScratch}>
                <Icon name="play" size={13} />
                <span>{isRunning ? 'Running...' : 'Run Snippet'}</span>
              </button>
            </div>
            <div bind:this={editorHost} class="scratch-cm"></div>
          </div>

          <div class="scratch-io-col">
            <label class="grid gap-1">
              <span class="text-xs font-semibold">Stdin</span>
              <textarea rows="6" class="field-input font-mono text-xs" bind:value={stdinText}></textarea>
            </label>
            <div class="grid gap-1">
              <span class="text-xs font-semibold">Stdout</span>
              <pre class="io-pre font-mono">{stdoutText}</pre>
            </div>
          </div>
        </div>
      {:else}
        <div class="pg-term-box">
          <TerminalTabs
            unitSlug="playground"
            tabs={termTabs}
            activeTabId={activeTermId}
            onSelectTab={(id) => {
              activeTermId = id;
            }}
            onAddTab={() => {
              const id = `pg-ws-${Date.now().toString().slice(-3)}`;
              termTabs = [
                ...termTabs,
                {
                  id,
                  label: `Shell #${termTabs.length + 1}`,
                  deviceKind: 'linux-webshell',
                  prompt: 'student@playground:~$ '
                }
              ];
              activeTermId = id;
            }}
            onCloseTab={(id) => {
              if (termTabs.length <= 1) return;
              termTabs = termTabs.filter((t) => t.id !== id);
              if (activeTermId === id) activeTermId = termTabs[0].id;
            }}
          />
        </div>
      {/if}
    {/snippet}
  </Tabs>
</div>

<style>
  .playground-shell {
    block-size: calc(100dvh - 44px);
    min-block-size: 500px;
    background: var(--bg-surface);
  }

  .scratch-grid {
    display: grid;
    gap: 0.85rem;
    grid-template-columns: 1fr;
    min-block-size: 420px;
  }

  @media (min-width: 860px) {
    .scratch-grid {
      grid-template-columns: 1.45fr 1fr;
      block-size: calc(100dvh - 110px);
    }
  }

  .scratch-editor-card {
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border);
    border-radius: 6px;
    overflow: hidden;
    min-block-size: 320px;
  }

  .scratch-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.45rem 0.7rem;
    border-block-end: 1px solid var(--border);
    background: var(--bg-elevated);
  }

  .scratch-cm {
    flex: 1;
    min-block-size: 0;
  }

  .scratch-io-col {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .io-pre {
    margin: 0;
    padding: 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-canvas);
    font-size: 12px;
    min-block-size: 120px;
    white-space: pre-wrap;
  }

  .pg-term-box {
    block-size: calc(100dvh - 110px);
    border: 1px solid var(--border);
    border-radius: 6px;
    overflow: hidden;
  }
</style>
