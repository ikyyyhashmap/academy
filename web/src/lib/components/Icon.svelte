<script lang="ts">
  export type IconName =
    | 'map'
    | 'book'
    | 'code'
    | 'terminal'
    | 'network'
    | 'shield'
    | 'flag'
    | 'clock'
    | 'users'
    | 'play'
    | 'square'
    | 'rotate'
    | 'check'
    | 'x'
    | 'alert'
    | 'download'
    | 'capture'
    | 'lock'
    | 'chevron-right'
    | 'chevron-down'
    | 'arrow-up'
    | 'sun'
    | 'moon'
    | 'plus'
    | 'copy'
    | 'router'
    | 'switch'
    | 'server'
    | 'pc'
    | 'search'
    | 'sliders'
    | 'external'
    | 'home'
    | 'file-text'
    | 'trophy'
    | 'settings'
    | 'eye'
    | 'unlock'
    | 'more';

  interface Props {
    name: IconName;
    size?: number;
    class?: string;
  }

  let { name, size = 16, class: className = '' }: Props = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 16 16"
  fill="none"
  stroke="currentColor"
  stroke-width="1.5"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
  class={className}
>
  {#if name === 'map'}
    <polygon points="1.5,3.5 5.5,2 10.5,4 14.5,2.5 14.5,12.5 10.5,14 5.5,12 1.5,13.5" />
    <line x1="5.5" y1="2" x2="5.5" y2="12" />
    <line x1="10.5" y1="4" x2="10.5" y2="14" />
  {:else if name === 'book'}
    <path d="M2.5 3h4a2 2 0 0 1 1.5 1v9.5a1.5 1.5 0 0 0-1.5-1h-4z" />
    <path d="M13.5 3h-4A2 2 0 0 0 8 4v9.5a1.5 1.5 0 0 1 1.5-1h4z" />
  {:else if name === 'code'}
    <polyline points="5.5,4.5 2,8 5.5,11.5" />
    <polyline points="10.5,4.5 14,8 10.5,11.5" />
    <line x1="9" y1="3" x2="7" y2="13" />
  {:else if name === 'terminal'}
    <rect x="1.5" y="2.5" width="13" height="11" rx="1.5" />
    <polyline points="4.5,6 6.8,8 4.5,10" />
    <line x1="8" y1="10" x2="11.5" y2="10" />
  {:else if name === 'network'}
    <rect x="6" y="1.5" width="4" height="3" rx="0.5" />
    <rect x="1.5" y="11.5" width="4" height="3" rx="0.5" />
    <rect x="10.5" y="11.5" width="4" height="3" rx="0.5" />
    <path d="M8 4.5V8M3.5 11.5V8h9v3.5" />
  {:else if name === 'shield'}
    <path d="M8 1.5L13.5 3.5v4.2c0 3.3-2.3 5.7-5.5 6.8-3.2-1.1-5.5-3.5-5.5-6.8V3.5z" />
  {:else if name === 'flag'}
    <line x1="3" y1="2" x2="3" y2="14.5" />
    <path d="M3 2.5h9l-1.5 3L12 8.5H3" />
  {:else if name === 'clock'}
    <circle cx="8" cy="8" r="6" />
    <polyline points="8,4.5 8,8 10.5,9.5" />
  {:else if name === 'users'}
    <circle cx="6" cy="5.5" r="2.2" />
    <path d="M2 13.5c0-2.2 1.8-3.5 4-3.5s4 1.3 4 3.5" />
    <circle cx="11.5" cy="6" r="1.7" />
    <path d="M11.5 10c1.6 0 2.8 1 2.8 3" />
  {:else if name === 'play'}
    <polygon points="4.5,2.8 13,8 4.5,13.2" />
  {:else if name === 'square'}
    <rect x="3.5" y="3.5" width="9" height="9" rx="1" />
  {:else if name === 'rotate'}
    <path d="M2.5 8a5.5 5.5 0 1 1 1.6 3.9" />
    <polyline points="2.5,4.5 2.5,8 6,8" />
  {:else if name === 'check'}
    <polyline points="3,8.5 6.3,11.8 13.2,4.5" />
  {:else if name === 'x'}
    <line x1="3.5" y1="3.5" x2="12.5" y2="12.5" />
    <line x1="12.5" y1="3.5" x2="3.5" y2="12.5" />
  {:else if name === 'alert'}
    <path d="M8 2L14.2 13H1.8z" />
    <line x1="8" y1="6" x2="8" y2="9.5" />
    <circle cx="8" cy="11.4" r="0.5" fill="currentColor" />
  {:else if name === 'download'}
    <path d="M8 2.2v8.2M4.8 7.5L8 10.7l3.2-3.2M2.5 13.5h11" />
  {:else if name === 'capture'}
    <circle cx="8" cy="8" r="5.8" />
    <circle cx="8" cy="8" r="2.2" fill="currentColor" />
  {:else if name === 'lock'}
    <rect x="3" y="7" width="10" height="6.8" rx="1" />
    <path d="M5.2 7V5a2.8 2.8 0 0 1 5.6 0v2" />
  {:else if name === 'chevron-right'}
    <polyline points="6,3.5 10.5,8 6,12.5" />
  {:else if name === 'chevron-down'}
    <polyline points="3.5,6 8,10.5 12.5,6" />
  {:else if name === 'arrow-up'}
    <line x1="8" y1="13" x2="8" y2="3" />
    <polyline points="4.5,6.5 8,3 11.5,6.5" />
  {:else if name === 'sun'}
    <circle cx="8" cy="8" r="3" />
    <path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1.1 1.1M11.5 11.5l1.1 1.1M12.6 3.4l-1.1 1.1M4.5 11.5l-1.1 1.1" />
  {:else if name === 'moon'}
    <path d="M13.2 10.1A5.6 5.6 0 0 1 5.9 2.8a5.8 5.8 0 1 0 7.3 7.3z" />
  {:else if name === 'plus'}
    <line x1="8" y1="2.5" x2="8" y2="13.5" />
    <line x1="2.5" y1="8" x2="13.5" y2="8" />
  {:else if name === 'copy'}
    <rect x="5.5" y="5.5" width="8" height="8" rx="1" />
    <path d="M3 10.5H2.5a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1h7a1 1 0 0 1 1 1V3" />
  {:else if name === 'router'}
    <circle cx="8" cy="8" r="6" />
    <path d="M5 8h6M8 5v6M4.5 5.5L6 7M11.5 10.5L10 9" />
  {:else if name === 'switch'}
    <rect x="1.5" y="4.5" width="13" height="7" rx="1" />
    <path d="M4 7h4M8 9h4M10.5 7L12 7M4 9l1.5 0" />
  {:else if name === 'server'}
    <rect x="2.5" y="2" width="11" height="5" rx="1" />
    <rect x="2.5" y="9" width="11" height="5" rx="1" />
    <line x1="5" y1="4.5" x2="5.1" y2="4.5" />
    <line x1="5" y1="11.5" x2="5.1" y2="11.5" />
  {:else if name === 'pc'}
    <rect x="2" y="2.5" width="12" height="8.5" rx="1" />
    <line x1="5" y1="13.5" x2="11" y2="13.5" />
    <line x1="8" y1="11" x2="8" y2="13.5" />
  {:else if name === 'search'}
    <circle cx="7" cy="7" r="4.8" />
    <line x1="10.5" y1="10.5" x2="14" y2="14" />
  {:else if name === 'sliders'}
    <line x1="2" y1="4.5" x2="14" y2="4.5" />
    <circle cx="5.5" cy="4.5" r="1.5" fill="var(--bg-surface)" />
    <line x1="2" y1="11.5" x2="14" y2="11.5" />
    <circle cx="10.5" cy="11.5" r="1.5" fill="var(--bg-surface)" />
  {:else if name === 'external'}
    <path d="M9.5 2.5h4v4M13.5 2.5L7.5 8.5M12 9v4.5H2.5V4H7" />
  {:else if name === 'home'}
    <path d="M2 7.5L8 2l6 5.5V14H10V9.5H6V14H2z" />
  {:else if name === 'file-text'}
    <path d="M4 2h6l3 3v9H4z" />
    <polyline points="10,2 10,5 13,5" />
    <line x1="6" y1="8" x2="11" y2="8" />
    <line x1="6" y1="11" x2="11" y2="11" />
  {:else if name === 'trophy'}
    <path d="M4.5 2.5h7v4a3.5 3.5 0 0 1-7 0z" />
    <path d="M4.5 3.5H2.5v1.5a2 2 0 0 0 2 2M11.5 3.5h2v1.5a2 2 0 0 1-2 2M8 10v3.5M5.5 13.5h5" />
  {:else if name === 'settings'}
    <circle cx="8" cy="8" r="2.2" />
    <path d="M8 1.8v1.4M8 12.8v1.4M1.8 8h1.4M12.8 8h1.4M3.6 3.6l1 1M11.4 11.4l1 1M12.4 3.6l-1 1M4.6 11.4l-1 1" />
  {:else if name === 'eye'}
    <path d="M1.5 8s2.5-4.5 6.5-4.5S14.5 8 14.5 8s-2.5 4.5-6.5 4.5S1.5 8 1.5 8z" />
    <circle cx="8" cy="8" r="1.8" />
  {:else if name === 'unlock'}
    <rect x="3" y="7" width="10" height="6.8" rx="1" />
    <path d="M5.2 7V5a2.8 2.8 0 0 1 5.4-1" />
  {:else if name === 'more'}
    <circle cx="3.5" cy="8" r="1" fill="currentColor" />
    <circle cx="8" cy="8" r="1" fill="currentColor" />
    <circle cx="12.5" cy="8" r="1" fill="currentColor" />
  {/if}
</svg>
