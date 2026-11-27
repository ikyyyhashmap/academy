<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { theme } from '../lib/utils/theme.svelte';
  import Icon from '../lib/components/Icon.svelte';

  let sshKey = $state('ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... mlin@workstation');
  let savedNotice = $state(false);

  const selectedThemePref = $derived<'system' | 'light' | 'dark'>(
    theme.storedOverride ?? 'system'
  );

  function saveProfile(e: SubmitEvent): void {
    e.preventDefault();
    savedNotice = true;
    window.setTimeout(() => {
      savedNotice = false;
    }, 1500);
  }
</script>

<div class="settings-shell">
  <div>
    <h1 class="text-lg font-semibold m-0">Settings &amp; Profile</h1>
    <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
      Appearance preferences, CodeMirror / xterm defaults, and lab SSH access keys.
    </p>
  </div>

  <section class="panel" aria-labelledby="theme-pref-title">
    <h2 id="theme-pref-title" class="panel-title">Appearance (Color Scheme)</h2>
    <div class="grid gap-2 sm:grid-cols-3" role="radiogroup" aria-labelledby="theme-pref-title">
      <button
        type="button"
        role="radio"
        aria-checked={selectedThemePref === 'system'}
        class="pref-card"
        class:is-selected={selectedThemePref === 'system'}
        onclick={() => theme.setPreference('system')}
      >
        <span class="text-xs font-semibold">System</span>
        <span class="font-mono text-[11px] text-[var(--text-muted)]">
          Currently {theme.systemDark ? 'dark' : 'light'}
        </span>
      </button>

      <button
        type="button"
        role="radio"
        aria-checked={selectedThemePref === 'light'}
        class="pref-card"
        class:is-selected={selectedThemePref === 'light'}
        onclick={() => theme.setPreference('light')}
      >
        <span class="text-xs font-semibold">Light</span>
        <span class="font-mono text-[11px] text-[var(--text-muted)]">Architectural paper</span>
      </button>

      <button
        type="button"
        role="radio"
        aria-checked={selectedThemePref === 'dark'}
        class="pref-card"
        class:is-selected={selectedThemePref === 'dark'}
        onclick={() => theme.setPreference('dark')}
      >
        <span class="text-xs font-semibold">Dark</span>
        <span class="font-mono text-[11px] text-[var(--text-muted)]">Graphite workbench</span>
      </button>
    </div>
  </section>

  <section class="panel" aria-labelledby="editor-pref-title">
    <h2 id="editor-pref-title" class="panel-title">Editor &amp; Terminal</h2>
    <div class="grid gap-3 sm:grid-cols-3">
      <label class="grid gap-1">
        <span class="text-xs font-medium">Font Size (px)</span>
        <select class="field-input font-mono text-xs" bind:value={store.preferences.editorFontSize}>
          <option value={12}>12 px</option>
          <option value={13}>13 px</option>
          <option value={14}>14 px</option>
          <option value={15}>15 px</option>
        </select>
      </label>

      <label class="grid gap-1">
        <span class="text-xs font-medium">Tab Size</span>
        <select class="field-input font-mono text-xs" bind:value={store.preferences.tabSize}>
          <option value={2}>2 spaces</option>
          <option value={4}>4 spaces</option>
        </select>
      </label>

      <label class="flex items-center gap-2 pt-4 cursor-pointer">
        <input type="checkbox" bind:checked={store.preferences.vimMode} />
        <span class="text-xs font-medium">Enable Vim Keybindings</span>
      </label>
    </div>
  </section>

  <form class="panel grid gap-3" onsubmit={saveProfile}>
    <h2 class="panel-title m-0">Lab SSH &amp; Profile</h2>
    <label class="grid gap-1">
      <span class="text-xs font-medium">SSH Public Key (injected into Tier 2/3 lab containers)</span>
      <textarea rows="2" class="field-input font-mono text-xs" bind:value={sshKey}></textarea>
    </label>
    <div class="flex items-center justify-between gap-2">
      <span class="text-xs text-[var(--status-pass)] font-mono">
        {savedNotice ? 'Preferences saved locally.' : ''}
      </span>
      <button type="submit" class="btn btn-primary">
        <Icon name="check" size={13} />
        <span>Save Profile</span>
      </button>
    </div>
  </form>
</div>

<style>
  .settings-shell {
    max-inline-size: 820px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.9rem;
  }

  .panel {
    padding: 0.95rem 1rem;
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

  .pref-card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.2rem;
    padding: 0.65rem 0.75rem;
    border: 1px solid var(--border-strong);
    border-radius: 5px;
    background: var(--bg-elevated);
    color: var(--text-primary);
    cursor: pointer;
    text-align: start;
  }

  .pref-card.is-selected {
    border-color: var(--accent);
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
</style>
