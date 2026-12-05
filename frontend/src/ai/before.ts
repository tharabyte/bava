/**
 * Pages the AI changed while they were not on screen, as they were before
 * its first change, kept in memory until bava quits. Opening such a page
 * starts its undo history there, so ⌘Z takes the AI's changes back.
 *
 * Kept per Space, by the page's path in it, and only while the page's text still
 * reads as the AI left it: a page changed since, by hand or by another
 * program, opens as it is, so ⌘Z never puts back what was there before over
 * that change.
 */
import type { Scene } from '../../bindings/github.com/tharabyte/bava/internal/format/models';
import { followMove, within } from '../files/space-helpers';

export type PageState = { source: string; scene: Scene | Record<string, unknown> };

type Entry = { before: PageState; after: string };

export function createBefore() {
  // By Space root, then by the page's path in it.
  const spaces = new Map<string, Map<string, Entry>>();

  function pages(root: string): Map<string, Entry> {
    let found = spaces.get(root);
    if (!found) spaces.set(root, (found = new Map()));
    return found;
  }

  return {
    /**
     * The page before the AI's change, and as the change left it. Later
     * changes keep the first state from before, and the latest after.
     */
    remember(root: string, path: string, before: PageState, after: PageState): void {
      const space = pages(root);
      const kept = space.get(path);
      space.set(path, { before: kept?.before ?? structuredClone(before), after: after.source });
    },

    /**
     * The page's state from before, once: opening it starts its history
     * there. Nothing when the page now reads `source`, other than the AI left
     * it; the end of the text is not compared, as Go evens it out on writing.
     */
    take(root: string, path: string, source: string): PageState | null {
      const space = spaces.get(root);
      const entry = space?.get(path);
      if (!entry) return null;
      space!.delete(path);
      return entry.after.trimEnd() === source.trimEnd() ? entry.before : null;
    },

    /** A page, or a folder of pages, renamed or moved keeps its state from before. */
    moved(root: string, from: string, to: string): void {
      const space = spaces.get(root);
      if (!space) return;
      for (const [path, entry] of [...space]) {
        const next = followMove(path, from, to);
        if (next === null) continue;
        space.delete(path);
        space.set(next, entry);
      }
    },

    /** A page, or a folder of pages, sent to the Trash. */
    forgetWithin(root: string, path: string): void {
      const space = spaces.get(root);
      if (!space) return;
      for (const each of [...space.keys()]) if (within(each, path)) space.delete(each);
    },

    /** The Space's own folder was renamed. */
    renameSpace(from: string, to: string): void {
      const space = spaces.get(from);
      if (!space) return;
      spaces.delete(from);
      spaces.set(to, space);
    },
  };
}

export type Before = ReturnType<typeof createBefore>;
