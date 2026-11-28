<script lang="ts">
  import Icon from './Icon.svelte';
  import { router, handleNavClick } from '../router.svelte';
  import { store } from '../stores/mockStore.svelte';
  import { theme } from '../utils/theme.svelte';

  const primaryNav = [
    { href: '/', label: 'Home', section: 'dashboard' },
    { href: '/roadmaps', label: 'Roadmaps', section: 'roadmaps' },
    { href: '/courses', label: 'Courses', section: 'courses', altSection: 'practice' },
    { href: '/classrooms', label: 'Classrooms', section: 'classrooms' },
    { href: '/blog', label: 'Blog', section: 'blog' }
  ] as const;

  const moreNav = [
    { href: '/exams', label: 'Exams & PTSA', section: 'exams' },
    { href: '/leaderboard', label: 'Leaderboard', section: 'leaderboard' },
    { href: '/playground', label: 'Playground', section: 'playground' },
    { href: '/settings', label: 'Settings & Profile', section: 'settings' },
    { href: '/admin', label: 'Admin & Forgejo Sync', section: 'admin' },
    { href: '/login', label: 'Sign In / Switch Account', section: 'login' }
  ] as const;

  let moreMenuEl = $state<HTMLElement | null>(null);
  let mobileMenuEl = $state<HTMLElement | null>(null);

  function isActive(section: string, alt?: string): boolean {
    const cur = router.current.section;
    return cur === section || (alt !== undefined && cur === alt);
  }

  function closePopover(el: HTMLElement | null): void {
    const p = el as (HTMLElement & { hidePopover?: () => void }) | null;
    p?.hidePopover?.();
  }
</script>

<header class="top-bar">
  <div class="top-bar-inner">
    <div class="flex items-center gap-3 min-w-0">
      <a href="/" onclick={(e) => handleNavClick(e, '/')} class="brand-link">
        <Icon name="shield" size={16} />
        <span class="font-mono text-xs font-bold tracking-wider">ACADEMY</span>
        {#if store.backendStatus !== 'connected'}
          <span class="proto-tag font-mono">v1</span>
        {/if}
      </a>

      {#if store.backendStatus !== 'connected' || store.authenticatedUser}
      <nav aria-label="Primary" class="desktop-nav">
        {#each primaryNav as item (item.href)}
          <a
            href={item.href}
            onclick={(e) => handleNavClick(e, item.href)}
            aria-current={isActive(item.section, 'altSection' in item ? item.altSection : undefined)
              ? 'page'
              : undefined}
            class="nav-link"
          >
            {item.label}
          </a>
        {/each}

        <button
          type="button"
          class="nav-link more-btn"
          popovertarget="more-nav-menu"
          aria-label="More navigation pages"
        >
          <span>More</span>
          <Icon name="chevron-down" size={12} />
        </button>

        <nav bind:this={moreMenuEl} id="more-nav-menu" popover aria-label="More pages" class="more-popover">
          {#each moreNav.filter((i) => i.section !== 'admin' || store.role === 'instructor') as item (item.href)}
            <a
              href={item.href}
              onclick={(e) => {
                closePopover(moreMenuEl);
                handleNavClick(e, item.href);
              }}
              aria-current={isActive(item.section) ? 'page' : undefined}
              class="more-link"
            >
              {item.label}
            </a>
          {/each}
        </nav>
      </nav>
      {/if}
    </div>

    <div class="flex items-center gap-2 shrink-0">
      {#if store.backendStatus === 'connected'}
        <span class="badge badge-pass font-mono text-[10px]" title="Connected to Go Control Plane">API</span>
      {/if}

      {#if store.authenticatedUser}
        <span class="desktop-role badge font-mono text-[11px]">@{store.authenticatedUser.handle}</span>
        <button
          type="button"
          class="desktop-role btn btn-ghost text-xs"
          onclick={async () => {
            await store.logout();
            router.navigate('/login');
          }}
        >
          Sign Out
        </button>
      {:else if store.backendStatus === 'connected'}
        <a href="/login" onclick={(e) => handleNavClick(e, '/login')} class="desktop-role btn btn-primary text-xs">
          Sign In
        </a>
      {:else}
        <div class="desktop-role role-switch" role="group" aria-label="Prototype View Mode">
        <button
          type="button"
          class="role-btn"
          aria-pressed={store.role === 'student'}
          onclick={() => {
            store.role = 'student';
          }}
        >
          Student
        </button>
        <button
          type="button"
          class="role-btn"
          aria-pressed={store.role === 'instructor'}
          onclick={() => {
            store.role = 'instructor';
          }}
        >
          Teacher
        </button>
      </div>
      {/if}

      <button
        type="button"
        class="btn btn-ghost theme-btn"
        onclick={() => theme.toggle()}
        aria-label={theme.effectiveTheme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
        title={theme.effectiveTheme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
      >
        {#if theme.effectiveTheme === 'dark'}
          <Icon name="sun" size={15} />
        {:else}
          <Icon name="moon" size={15} />
        {/if}
      </button>

      <button
        type="button"
        class="btn mobile-menu-btn"
        popovertarget="mobile-nav-menu"
        popovertargetaction="toggle"
        aria-controls="mobile-nav-menu"
      >
        <Icon name="sliders" size={14} />
        <span>Menu</span>
      </button>
    </div>
  </div>

  <nav bind:this={mobileMenuEl} id="mobile-nav-menu" popover="auto" aria-label="Mobile Navigation" class="mobile-popover scroller">
    {#if store.backendStatus !== 'connected'}
    <div class="mobile-role-row">
      <span class="text-xs font-semibold text-[var(--text-muted)]">View Mode</span>
      <div class="flex items-center gap-1.5">
        <div class="role-switch" role="group" aria-label="Prototype View Mode">
          <button
            type="button"
            class="role-btn"
            aria-pressed={store.role === 'student'}
            onclick={() => {
              store.role = 'student';
            }}
          >
            Student
          </button>
          <button
            type="button"
            class="role-btn"
            aria-pressed={store.role === 'instructor'}
            onclick={() => {
              store.role = 'instructor';
            }}
          >
            Teacher
          </button>
        </div>
        <button
          type="button"
          class="btn btn-ghost p-1"
          aria-label="Close navigation menu"
          onclick={() => closePopover(mobileMenuEl)}
        >
          <Icon name="x" size={14} />
        </button>
      </div>
    </div>
    {/if}

    <div class="mobile-links-grid">
      {#each [...primaryNav, ...moreNav] as item (item.href)}
        <a
          href={item.href}
          onclick={(e) => {
            closePopover(mobileMenuEl);
            handleNavClick(e, item.href);
          }}
          aria-current={isActive(item.section, 'altSection' in item ? item.altSection : undefined)
            ? 'page'
            : undefined}
          class="more-link"
        >
          {item.label}
        </a>
      {/each}
    </div>
  </nav>
</header>

<style>
  .top-bar {
    position: sticky;
    top: 0;
    z-index: 20;
    min-block-size: 44px;
    padding-block-start: env(safe-area-inset-top, 0px);
    border-block-end: 1px solid var(--border);
    background: var(--bg-surface);
  }

  .top-bar-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    min-block-size: 44px;
    padding-inline: max(0.75rem, env(safe-area-inset-left, 0px));
  }

  .brand-link {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    color: var(--text-primary);
    text-decoration: none;
    white-space: nowrap;
  }

  .proto-tag {
    padding: 0.05rem 0.3rem;
    border-radius: 3px;
    border: 1px solid var(--border-strong);
    background: var(--bg-elevated);
    font-size: 10px;
    color: var(--accent);
  }

  .desktop-nav {
    display: none;
    align-items: center;
    gap: 0.15rem;
  }

  .desktop-role {
    display: none;
  }

  .mobile-menu-btn {
    padding: 0.3rem 0.6rem;
    font-size: 12px;
  }

  @media (min-width: 900px) {
    .desktop-nav {
      display: flex;
    }
    .desktop-role {
      display: inline-flex;
    }
    .mobile-menu-btn {
      display: none;
    }
  }

  .nav-link {
    padding: 0.3rem 0.55rem;
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 13px;
    font-weight: 500;
    text-decoration: none;
    white-space: nowrap;
  }

  .nav-link:hover {
    color: var(--text-primary);
    background: var(--bg-elevated);
  }

  .nav-link[aria-current='page'] {
    color: var(--text-primary);
    background: var(--bg-elevated);
    box-shadow: inset 0 -2px 0 var(--accent);
  }

  .more-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    border: none;
    background: transparent;
    cursor: pointer;
  }

  .more-popover {
    min-inline-size: 215px;
    padding: 0.35rem;
    border-radius: 6px;
  }

  @supports (position-area: block-end) {
    .more-popover {
      inset: auto;
      margin: 0;
      margin-block-start: 4px;
      position-area: block-end span-inline-end;
      position-try-fallbacks: flip-block, flip-inline, flip-block flip-inline;
    }
  }

  @supports not (position-area: block-end) {
    .more-popover {
      position: fixed;
      inset: 48px auto auto 50%;
      transform: translateX(-50%);
      margin: 0;
    }
  }

  .mobile-popover {
    position: fixed;
    inset-block-start: calc(48px + env(safe-area-inset-top, 0px));
    inset-inline-end: 0.75rem;
    inset-inline-start: auto;
    inline-size: min(86dvw, 20rem);
    max-block-size: calc(100dvh - 4.5rem);
    overflow: auto;
    padding: 0.65rem;
    border-radius: 6px;
    margin: 0;
  }

  .mobile-role-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding-block-end: 0.6rem;
    margin-block-end: 0.5rem;
    border-block-end: 1px solid var(--border);
  }

  .mobile-links-grid {
    display: grid;
    gap: 0.2rem;
  }

  .more-link {
    display: flex;
    align-items: center;
    min-block-size: var(--target-size);
    padding: 0.45rem 0.65rem;
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 13px;
    text-decoration: none;
  }

  .more-link:hover,
  .more-link[aria-current='page'] {
    background: var(--bg-elevated);
    color: var(--accent);
  }

  .role-switch {
    display: inline-flex;
    padding: 2px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background: var(--bg-canvas);
  }

  .role-btn {
    padding: 0.2rem 0.5rem;
    border: none;
    border-radius: 3px;
    background: transparent;
    color: var(--text-muted);
    font-size: 11.5px;
    font-weight: 500;
    cursor: pointer;
  }

  .role-btn[aria-pressed='true'] {
    background: var(--accent);
    color: var(--accent-fg);
    font-weight: 600;
  }

  .theme-btn {
    padding: 0.35rem;
  }
</style>
