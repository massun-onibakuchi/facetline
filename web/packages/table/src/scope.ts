/** Everything a table acquires, so that `dispose` can give all of it back. */
export class Scope {
  private undo: (() => void)[] = [];
  private done = false;

  add<T extends { dispose(): void }>(o: T): T {
    this.defer(() => o.dispose());
    return o;
  }

  on<E extends Event>(target: EventTarget, type: string, fn: (e: E) => void, options?: AddEventListenerOptions): void {
    target.addEventListener(type, fn as EventListener, options);
    this.defer(() => target.removeEventListener(type, fn as EventListener, options));
  }

  /** Runs `fn` on dispose, or at once if the scope is already disposed. */
  defer(fn: () => void): void {
    if (this.done) fn(); else this.undo.push(fn);
  }

  dispose(): void {
    if (this.done) return;
    this.done = true;
    for (const fn of this.undo.reverse()) fn();
    this.undo = [];
  }
}
