<script lang="ts">
  import { store } from '../lib/stores/mockStore.svelte';
  import { router, handleNavClick } from '../lib/router.svelte';
  import { renderLessonMarkdown, safeSetHTML } from '../lib/utils/sanitize';
  import Icon from '../lib/components/Icon.svelte';
  import type { BlogPost } from '../lib/types/domain';

  const slug = $derived(router.current.param);
  const activePost = $derived(
    slug ? store.blogPosts.find((p) => p.slug === slug) ?? null : null
  );

  let kindFilter = $state<'all' | BlogPost['kind']>('all');
  let searchQuery = $state('');
  let articleEl = $state<HTMLDivElement | null>(null);

  const filteredPosts = $derived(
    store.blogPosts.filter((p) => {
      if (kindFilter !== 'all' && p.kind !== kindFilter) return false;
      if (searchQuery.trim()) {
        const q = searchQuery.toLowerCase();
        const hay = `${p.title} ${p.summary} ${p.tags.join(' ')}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    })
  );

  const tocHeadings = $derived.by(() => {
    if (!activePost) return [];
    const lines = activePost.markdown.split('\n');
    const items: Array<{ level: number; text: string }> = [];
    for (const ln of lines) {
      const m = /^(#{2,3})\s+(.+)$/.exec(ln.trim());
      if (m) {
        items.push({ level: m[1].length, text: m[2] });
      }
    }
    return items;
  });

  const isWriteupLocked = $derived.by(() => {
    if (!activePost) return false;
    if (activePost.kind !== 'writeup' || !activePost.linkedUnitSlug) return false;
    if (store.role === 'instructor') return false;
    if (store.solvedUnits[activePost.linkedUnitSlug]) return false;
    return !store.revealedWriteups[activePost.slug];
  });

  $effect(() => {
    const el = articleEl;
    const post = activePost;
    const locked = isWriteupLocked;
    if (!el || !post || locked) return;

    let cancelled = false;
    void (async () => {
      const html = await renderLessonMarkdown(post.markdown);
      if (!cancelled && el) {
        await safeSetHTML(el, html);
      }
    })();

    return () => {
      cancelled = true;
    };
  });
</script>

{#if !activePost}
  <div class="page-shell">
    <div class="page-head">
      <div>
        <h1 class="text-lg font-semibold m-0">Engineering Blog, Guides &amp; CTF Writeups</h1>
        <p class="text-xs text-[var(--text-muted)] m-0 mt-0.5">
          Forgejo-synced best-practices guides, architecture notes, and spoiler-gated lab writeups.
        </p>
      </div>
    </div>

    <div class="filter-bar">
      <div class="flex flex-wrap items-center gap-1.5" role="group" aria-label="Filter post type">
        {#each ['all', 'article', 'guide', 'writeup'] as kind (kind)}
          <button
            type="button"
            class="btn text-xs font-mono"
            class:btn-primary={kindFilter === kind}
            onclick={() => {
              kindFilter = kind as typeof kindFilter;
            }}
          >
            {kind === 'all' ? 'All' : kind}
          </button>
        {/each}
      </div>

      <input
        type="search"
        aria-label="Search blog posts"
        class="field-input text-xs w-full sm:w-auto sm:min-w-[220px]"
        placeholder="Search tags or title..."
        bind:value={searchQuery}
      />
    </div>

    <div class="post-list">
      {#each filteredPosts as post (post.slug)}
        {@const locked =
          post.kind === 'writeup' &&
          post.linkedUnitSlug &&
          !store.solvedUnits[post.linkedUnitSlug] &&
          !store.revealedWriteups[post.slug] &&
          store.role === 'student'}
        <a
          href={`/blog/${post.slug}`}
          onclick={(e) => handleNavClick(e, `/blog/${post.slug}`)}
          class="post-row"
        >
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2 mb-1">
              <span
                class="badge font-mono"
                class:badge-info={post.kind === 'guide'}
                class:badge-warn={post.kind === 'writeup'}
              >
                {post.kind}
              </span>
              {#if locked}
                <span class="badge font-mono">
                  <Icon name="lock" size={11} />
                  <span>Spoiler Gated</span>
                </span>
              {/if}
              <span class="font-mono text-[11px] text-[var(--text-muted)] tabular-nums">
                {post.publishedAt} · {post.readMinutes} min read
              </span>
            </div>
            <h2 class="text-sm font-semibold m-0">{post.title}</h2>
            <p class="text-xs text-[var(--text-muted)] m-0 mt-1">{post.summary}</p>
          </div>

          <div class="flex flex-wrap gap-1 shrink-0">
            {#each post.tags as tag (tag)}
              <span class="badge font-mono">{tag}</span>
            {/each}
          </div>
        </a>
      {/each}
    </div>
  </div>
{:else}
  <div class="reader-shell">
    <div class="reader-bar">
      <a href="/blog" onclick={(e) => handleNavClick(e, '/blog')} class="btn btn-ghost text-xs">
        <span>All Posts</span>
      </a>
      <span class="font-mono text-xs text-[var(--text-muted)] tabular-nums">
        {activePost.author} · {activePost.publishedAt} · {activePost.readMinutes} min
      </span>
    </div>

    <div class="reader-grid">
      {#if tocHeadings.length}
        <details class="mobile-toc">
          <summary class="text-xs font-semibold cursor-pointer">Contents ({tocHeadings.length})</summary>
          <ul class="m-0 mt-2 ps-0 list-none grid gap-1">
            {#each tocHeadings as h (h.text)}
              <li class="text-xs" style={`padding-inline-start: ${(h.level - 2) * 0.75}rem`}>
                {h.text}
              </li>
            {/each}
          </ul>
        </details>
      {/if}

      <article class="reader-article">
        {#if isWriteupLocked}
          <div class="spoiler-gate">
            <Icon name="lock" size={22} class="text-[var(--accent)]" />
            <h1 class="text-base font-semibold m-0">{activePost.title}</h1>
            <p class="text-xs text-[var(--text-muted)] m-0 max-w-md text-center">
              This writeup is linked to an unsolved unit (<code>{activePost.linkedUnitSlug}</code>). Solve the lab first or reveal the walkthrough manually.
            </p>
            <div class="flex items-center gap-2 mt-1">
              <a
                href={`/workspace/${activePost.linkedUnitSlug}`}
                onclick={(e) => handleNavClick(e, `/workspace/${activePost.linkedUnitSlug}`)}
                class="btn btn-primary"
              >
                Launch Unit First
              </a>
              <button
                type="button"
                class="btn"
                onclick={() => store.revealWriteup(activePost.slug)}
              >
                <Icon name="unlock" size={13} />
                <span>Reveal Writeup Anyway</span>
              </button>
            </div>
          </div>
        {:else}
          <div bind:this={articleEl} class="lesson-prose"></div>
        {/if}
      </article>

      <aside class="reader-toc">
        <div class="text-xs font-semibold uppercase tracking-wider text-[var(--text-muted)] mb-2">
          Contents
        </div>
        <ul class="m-0 ps-0 list-none grid gap-1.5">
          {#each tocHeadings as h (h.text)}
            <li class="text-xs" style={`padding-inline-start: ${(h.level - 2) * 0.75}rem`}>
              {h.text}
            </li>
          {/each}
        </ul>
      </aside>
    </div>
  </div>
{/if}

<style>
  .page-shell,
  .reader-shell {
    max-inline-size: 1120px;
    margin-inline: auto;
    padding: 1rem;
    display: grid;
    gap: 0.85rem;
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

  .post-list {
    display: grid;
    gap: 0.6rem;
  }

  .post-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.85rem 1rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
    color: var(--text-primary);
    text-decoration: none;
  }

  .post-row:hover {
    border-color: var(--accent);
  }

  .reader-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-block-end: 0.5rem;
    border-block-end: 1px solid var(--border);
  }

  .reader-grid {
    display: grid;
    gap: 1.25rem;
    grid-template-columns: 1fr;
  }

  @media (min-width: 860px) {
    .reader-grid {
      grid-template-columns: 1fr 230px;
      align-items: start;
    }
  }

  .reader-article {
    padding: 1.15rem 1.25rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .reader-toc {
    display: none;
    position: sticky;
    top: 58px;
    padding: 0.85rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  .mobile-toc {
    padding: 0.65rem 0.85rem;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }

  @media (min-width: 860px) {
    .reader-toc {
      display: block;
    }
    .mobile-toc {
      display: none;
    }
  }

  .spoiler-gate {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.65rem;
    padding: 2.5rem 1rem;
  }
</style>
