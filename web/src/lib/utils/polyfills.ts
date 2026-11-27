export function initWebPolyfills(): void {
  if (typeof window === 'undefined') return;

  if (!Object.hasOwn(HTMLElement.prototype, 'popover')) {
    void import('@oddbird/popover-polyfill');
  }

  if (!('commandForElement' in HTMLButtonElement.prototype)) {
    void import('invokers-polyfill');
  }
}

/**
 * Fallback for light-dismiss (`closedby="any"`) when HTMLDialogElement.prototype.closedBy is missing.
 */
export function attachClosedByFallback(dialog: HTMLDialogElement): () => void {
  if ('closedBy' in HTMLDialogElement.prototype) {
    return () => {};
  }

  const outside = (e: PointerEvent) => {
    const r = dialog.getBoundingClientRect();
    return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
  };

  let pressedOutside = false;

  const onDown = (e: PointerEvent) => {
    pressedOutside = dialog.open && outside(e);
  };
  const onUp = (e: PointerEvent) => {
    if (pressedOutside && dialog.open && outside(e)) {
      dialog.close();
    }
    pressedOutside = false;
  };

  dialog.addEventListener('pointerdown', onDown);
  dialog.addEventListener('pointerup', onUp);

  return () => {
    dialog.removeEventListener('pointerdown', onDown);
    dialog.removeEventListener('pointerup', onUp);
  };
}
