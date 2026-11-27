class MediaWatcher {
  #mq = typeof window !== 'undefined' ? window.matchMedia('(max-width: 860px)') : null;
  matches = $state(this.#mq?.matches ?? false);

  constructor() {
    if (typeof window === 'undefined') return;
    this.#mq?.addEventListener('change', (e) => {
      this.matches = e.matches;
    });
  }
}

export const isMobileLayout = new MediaWatcher();
