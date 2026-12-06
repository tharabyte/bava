/**
 * The part of the browser's own storage the per-viewer conveniences use (the
 * theme, the view, pane sizes, recents, a Space's folds), never a document.
 * Callers guard every access: a private window or blocked site data makes it
 * throw.
 */
export type BrowserStorage = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
};

/** The browser's storage, reached on each call so a test can replace it. */
export function browserStorage(): BrowserStorage {
  return {
    getItem: (key) => globalThis.localStorage.getItem(key),
    setItem: (key, value) => globalThis.localStorage.setItem(key, value),
  };
}
