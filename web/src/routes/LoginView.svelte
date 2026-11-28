<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { router } from '../lib/router.svelte';
  import Icon from '../lib/components/Icon.svelte';

  let mode = $state<'login' | 'register'>('login');
  let identifier = $state('mlin@academy.lan');
  let handle = $state('');
  let email = $state('');
  let displayName = $state('');
  let password = $state('');
  let errorMsg = $state('');
  let busy = $state(false);

  async function handleSubmit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    errorMsg = '';
    busy = true;
    try {
      if (mode === 'register') {
        if (!handle.trim() || !email.trim() || !displayName.trim() || !password.trim()) {
          errorMsg = 'Complete all registration fields.';
          return;
        }
        const res = await store.register(handle, email, displayName, password);
        if (!res.ok) {
          errorMsg = res.error ?? 'Registration failed';
          return;
        }
        router.navigate('/');
        return;
      }

      if (!identifier.trim() || !password.trim()) {
        errorMsg = 'Enter both handle/email and password, or use a Demo Sign-In below.';
        return;
      }
      const res = await store.login(identifier, password);
      if (!res.ok) {
        errorMsg = res.error ?? 'Invalid credentials';
        return;
      }
      router.navigate(store.role === 'instructor' ? '/classrooms' : '/');
    } finally {
      busy = false;
    }
  }

  async function demoSignIn(role: 'student' | 'instructor'): Promise<void> {
    errorMsg = '';
    if (store.backendStatus === 'connected') {
      busy = true;
      try {
        const id = role === 'instructor' ? 'evance' : 'mlin';
        const res = await store.login(id, 'academy-dev-pass');
        if (!res.ok) {
          errorMsg = res.error ?? 'Seeded dev login failed';
          return;
        }
      } finally {
        busy = false;
      }
    } else {
      store.role = role;
    }
    router.navigate(role === 'instructor' ? '/classrooms' : '/');
  }
</script>

<div class="login-shell">
  <div class="login-card">
    <div class="flex items-center gap-2 mb-1">
      <Icon name="shield" size={18} class="text-[var(--accent)]" />
      <h1 class="text-base font-semibold m-0">Sign In to Academy Workbench</h1>
    </div>
    <div class="flex items-center justify-between gap-2 mb-3">
      <p class="text-xs text-[var(--text-muted)] m-0">
        {store.backendStatus === 'connected'
          ? 'Connected to Go Control Plane (Argon2id + HTTP-only cookie).'
          : 'Offline prototype mode — using local store.'}
      </p>
      <button
        type="button"
        class="btn btn-ghost text-xs shrink-0"
        onclick={() => {
          mode = mode === 'login' ? 'register' : 'login';
          errorMsg = '';
        }}
      >
        {mode === 'login' ? 'Create account' : 'Back to Sign In'}
      </button>
    </div>

    <form class="grid gap-3" onsubmit={handleSubmit}>
      {#if mode === 'register'}
        <label class="grid gap-1">
          <span class="text-xs font-medium">Handle</span>
          <input type="text" class="field-input font-mono text-xs" bind:value={handle} placeholder="jdoe" />
        </label>
        <label class="grid gap-1">
          <span class="text-xs font-medium">Display Name</span>
          <input type="text" class="field-input text-xs" bind:value={displayName} placeholder="Jordan Doe" />
        </label>
        <label class="grid gap-1">
          <span class="text-xs font-medium">Email</span>
          <input type="email" class="field-input font-mono text-xs" bind:value={email} placeholder="jdoe@academy.lan" />
        </label>
      {:else}
        <label class="grid gap-1">
          <span class="text-xs font-medium">Handle or Email</span>
          <input type="text" class="field-input font-mono text-xs" bind:value={identifier} autocomplete="username" />
        </label>
      {/if}

      <label class="grid gap-1">
        <span class="text-xs font-medium">Password</span>
        <input type="password" class="field-input font-mono text-xs" bind:value={password} autocomplete="current-password" placeholder="••••••••" />
      </label>

      {#if errorMsg}
        <div class="text-xs text-[var(--status-fail)]">{errorMsg}</div>
      {/if}

      <button type="submit" class="btn btn-primary w-full" disabled={busy}>
        {busy ? 'Please wait...' : mode === 'register' ? 'Create Account' : 'Sign In'}
      </button>
    </form>

    {#if store.backendStatus !== 'connected'}
      <div class="divider">
        <span class="font-mono text-[11px] text-[var(--text-muted)]">PROTOTYPE DEMO ACCOUNTS</span>
      </div>

      <div class="grid gap-2 sm:grid-cols-2">
        <button type="button" class="btn" onclick={() => demoSignIn('student')}>
          <span>Student (Maya Lin)</span>
        </button>
        <button type="button" class="btn" onclick={() => demoSignIn('instructor')}>
          <span>Instructor (Prof. Vance)</span>
        </button>
      </div>
    {/if}
  </div>
</div>

<style>
  .login-shell {
    min-block-size: calc(100dvh - 44px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 1rem;
  }

  .login-card {
    inline-size: 100%;
    max-inline-size: 400px;
    padding: 1.25rem;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .divider {
    display: flex;
    align-items: center;
    justify-content: center;
    margin-block: 1rem 0.75rem;
    padding-block-start: 0.75rem;
    border-block-start: 1px solid var(--border);
  }
</style>
