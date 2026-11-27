# DESIGN.md — Tactical Lab Workbench (Anti-Slop UI Specification)

## 1. Aesthetic Direction
This platform is an **engineering workbench** for code, terminals, packet captures, and network topologies—not a consumer SaaS marketing site. Every pixel must prioritize legibility, dense technical clarity, keyboard ergonomics, and fast rendering.

### Explicitly Banned AI-Slop Patterns
- **No decorative gradients or glows:** No purple/indigo radial mesh backgrounds, no neon card shadows, no ambient blobs.
- **No glassmorphism:** No `backdrop-filter: blur()` panels over busy backgrounds. Use crisp opaque surfaces separated by `1px` structural hairlines.
- **No emoji icons:** Never use raw emojis (`🚀`, `🔥`, `🎯`, `⚡`, `🎉`) in UI chrome, buttons, badges, or nav items. Use crisp monochrome `16px` stroke SVGs (`aria-hidden="true"`).
- **No marketing fluff:** No hero banners, no fake uptime/solve vanity counters, no uppercase micro-eyebrow labels above every heading, no repetitive 3-column feature-card grids.
- **No bubbly radii:** Keep border radius tight (`3px` for badges/buttons, `6px` for cards/dialogs, `0` for split-pane edges).

---

## 2. Color System & Dual Theme Architecture
Follow `modern-web-guidance` (`dark-mode` + `dark-mode-toggle`):
- Declare `<meta name="color-scheme" content="light dark">` in `<head>` with an immediate inline FOUC-prevention script reading `localStorage.getItem('color-scheme')`.
- Set `color-scheme: light dark` on `:root`, mapped to `<meta>` overrides via `:has(> head > meta[name="color-scheme"][content="dark"])` / `[content="light"]`.
- Define raw `--*-light` and `--*-dark` tokens, expose `@media (prefers-color-scheme: dark)` fallbacks, and use `light-dark(...)` inside `@supports (color: light-dark(white, black))`.

### Core Palette (Warm Graphite Dark / Architectural Paper Light)
| Token | Dark (`#111214` base) | Light (`#f6f6f3` base) | Usage |
| :--- | :--- | :--- | :--- |
| `--bg-canvas` | `#111214` | `#f6f6f3` | App shell canvas (warm graphite, not blue-slate) |
| `--bg-surface` | `#17191c` | `#ffffff` | Primary panes, cards, table surfaces |
| `--bg-elevated` | `#1f2228` | `#eeede8` | Headers, toolbars, hover rows, input wells |
| `--border` | `#2a2e35` | `#d8d8d0` | `1px` structural hairlines |
| `--border-strong` | `#3a404a` | `#b8b8ae` | Focused inputs, active dividers, pane resizers |
| `--text-primary` | `#eceef2` | `#16181c` | Primary copy & headings (high contrast) |
| `--text-muted` | `#929aa6` | `#5a606c` | Metadata, timestamps, axis labels |
| `--accent` | `#e09f3e` | `#b4690e` | Precision Signal Amber (primary actions, active tab underline, focus ring) |
| `--accent-fg` | `#111214` | `#ffffff` | Text on solid accent fill |
| `--status-pass` | `#3fb950` | `#1a7f37` | `AC`, link UP, objective pass, node Done |
| `--status-fail` | `#f85149` | `#cf222e` | `WA`/`RE`/`TLE`, link DOWN, objective fail |
| `--status-warn` | `#d29922` | `#9a6700` | `In Progress`, running timers, medium difficulty |
| `--status-info` | `#58a6ff` | `#0969da` | Network links, packet capture active, info badges |

---

## 3. Typography & Layout Rules
- **UI Font:** `'IBM Plex Sans', 'Inter', system-ui, -apple-system, sans-serif`
- **Technical Monospace:** `'JetBrains Mono', 'IBM Plex Mono', ui-monospace, SFMono-Regular, monospace`
  - Mandatory for: code editors, terminal consoles, IP/CIDR addresses, interface names (`eth0`, `Gi0/1`), flags (`FLAG{...}`), commit SHAs, timers, and numeric table metrics.
- **Tabular Numerals:** Apply `font-variant-numeric: tabular-nums` to all clocks, countdowns, runtimes (`ms`), memory (`MB`), scores, and percentages so numbers never jitter as they update.
- **Header Discipline (`content-first-noise-reduction`):**
  - Single-row compact sticky header (`44px` height, well under 12% viewport height). Never stack multiple sticky nav bars.
  - Primary navigation uses `<a href>` with `aria-current="page"`—never ARIA `role="tablist"`.
- **Interactive States Mandate:** Every clickable element must define visible `:hover`, `:focus-visible` (`outline: 2px solid var(--accent); outline-offset: 2px`), `:active`, and `:disabled` states. Async actions (`Run`, `Submit`, `Start Lab`, `Check Results`) must show explicit loading/pending state without shifting layout.

---

## 4. Modern Web Standards Checkpoints (`web/src/`)
1. **Native Overlays (`dialog`):**
   - Blocking confirmations/forms (Submit Exam, Join/Create Classroom, Assign Unit): `<dialog>` opened via `showModal()` with `<h1>`, `autofocus` on the safe action for destructive/irreversible flows, `overscroll-behavior: contain` on both `dialog:modal` and `dialog::backdrop` (`overflow: hidden` on backdrop), and `dialog.returnValue = ''` reset in `close` listener. Never add `role="dialog"` or `aria-modal`.
   - Non-modal drawers (Roadmap Node Drawer, NetAcad Check Results Drawer, Gradebook Submission Inspector): `<dialog popover="auto">` with a visible close control.
   - Never set `display` unconditionally on `dialog`—scope strictly to `dialog[open]` or `[popover]:is(:popover-open, .\:popover-open)`.
2. **Tabs (`tabs`):**
   - `role="tablist"` + `<button type="button" role="tab" aria-selected>` + `role="tabpanel"`.
   - Selected state indicated via pseudo-element `border-block-end: 2px solid var(--accent)` (never color alone, never `box-shadow`/background so Forced Colors Mode keeps the indicator).
   - Single non-wrapping horizontal row (`overflow-x: auto`); tabpanel padding/border lives on an inner wrapper, never directly on `[role="tabpanel"]`.
3. **Tables (`responsive-table` + `sortable-table`):**
   - Scrollable wrapper with `tabindex="0"`, `role="region"`, `aria-labelledby`, and `container-type: inline-size`.
   - Semantic `<table>` with `<caption>`, `<thead>`, `<tbody>`, `<th scope="col"><button type="button">` for sortable columns, and `aria-sort="ascending" | "descending"` ONLY on the active `<th>`.
   - Collator sorting (`Intl.Collator(undefined, { numeric: true, sensitivity: 'base' })`), numeric raw value sorting, single `role="status"` live region hidden via `clip-path: inset(50%)`, and `@container (width < 640px)` stacked mobile cards.
4. **Sanitization (`sanitize-untrusted-html`):**
   - Render Markdown via `marked` + `katex` (`output: 'mathml'`) + lazy `shiki`, and inject exclusively via `safeSetHTML()` using native `Element.prototype.setHTML` when present and code-split `dompurify` (`ALLOW_ARIA_ATTR: false`, `ALLOW_DATA_ATTR: false`, `KEEP_CONTENT: false`) as fallback. Zero raw `{@html ...}` on Markdown content.
5. **Scrollbars (`customize-scrollbar-color-and-thickness`):**
   - Use `scrollbar-color` and `scrollbar-width: thin` with ≥ 3:1 thumb/track contrast; never animate `scrollbar-color`; keep `::-webkit-scrollbar` fallback inside `@supports not (scrollbar-color: auto)` with `scrollbar-width: auto`.
