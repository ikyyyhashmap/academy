const STORAGE_KEY = 'color-scheme';

type Scheme = 'light' | 'dark';

function readStored(): Scheme | null {
  try {
    const v = localStorage.getItem(STORAGE_KEY);
    return v === 'light' || v === 'dark' ? v : null;
  } catch {
    return null;
  }
}

function writeMeta(value: 'light dark' | Scheme): void {
  if (typeof document === 'undefined') return;
  const meta = document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]');
  if (meta) {
    meta.content = value;
  }
}

class ThemeController {
  #mediaQuery =
    typeof window !== 'undefined' ? window.matchMedia('(prefers-color-scheme: dark)') : null;

  systemDark = $state(this.#mediaQuery?.matches ?? true);
  storedOverride = $state<Scheme | null>(typeof window !== 'undefined' ? readStored() : null);

  effectiveTheme = $derived<Scheme>(this.storedOverride ?? (this.systemDark ? 'dark' : 'light'));
  isOverridden = $derived(this.storedOverride !== null);

  constructor() {
    if (typeof window === 'undefined') return;

    writeMeta(this.storedOverride ?? 'light dark');

    this.#mediaQuery?.addEventListener('change', (e) => {
      // Never delete an explicit user override when OS preference changes.
      this.systemDark = e.matches;
    });

    window.addEventListener('storage', (e) => {
      if (e.key === STORAGE_KEY) {
        this.storedOverride = e.newValue === 'light' || e.newValue === 'dark' ? e.newValue : null;
        writeMeta(this.storedOverride ?? 'light dark');
      }
    });
  }

  toggle(): void {
    const current = this.effectiveTheme;
    const target: Scheme = current === 'dark' ? 'light' : 'dark';
    const system: Scheme = this.systemDark ? 'dark' : 'light';

    if (target === system) {
      this.setPreference('system');
    } else {
      this.setPreference(target);
    }
  }

  setPreference(pref: 'system' | Scheme): void {
    if (pref === 'system') {
      this.storedOverride = null;
      try {
        localStorage.removeItem(STORAGE_KEY);
      } catch {
        // Ignore storage errors
      }
      writeMeta('light dark');
    } else {
      this.storedOverride = pref;
      try {
        localStorage.setItem(STORAGE_KEY, pref);
      } catch {
        // Ignore storage errors
      }
      writeMeta(pref);
    }
  }
}

export const theme = new ThemeController();
