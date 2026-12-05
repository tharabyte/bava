/**
 * The open document: its path, whether it has unsaved changes, and the last
 * thing that went wrong.
 *
 * Saving over a file another program has rewritten is the one outcome with no
 * undo, so a save checks the disk first and refuses rather than asking
 * forgiveness. The caller decides what to do about the conflict.
 */
import { FileService } from '../../bindings/github.com/tharabyte/bava/internal/app';
import type { Scene } from '../../bindings/github.com/tharabyte/bava/internal/format/models';
import type { Stamp } from '../../bindings/github.com/tharabyte/bava/internal/store/models';

export type OpenResult = {
  path: string;
  source: string;
  scene: Scene;
  stamp: Stamp;
  error: string;
  /** Why the canvas block could not be read; the prose opened read-only. */
  canvasError?: string;
};

export type SaveResult = { path: string; stamp: Stamp; error: string };

/** The Go calls, injectable so the state can be tested without a backend. */
export type DocumentIO = {
  open(path: string): Promise<OpenResult>;
  save(path: string, source: string, scene: Scene): Promise<SaveResult>;
  changedOnDisk(path: string, stamp: Stamp): Promise<boolean>;
};

const overIPC: DocumentIO = {
  open: (path) => FileService.Open(path) as unknown as Promise<OpenResult>,
  save: (path, source, scene) =>
    FileService.Save(path, source, scene) as unknown as Promise<SaveResult>,
  changedOnDisk: (path, stamp) =>
    FileService.ChangedOnDisk(path, stamp) as unknown as Promise<boolean>,
};

/** Everything in a scene except its elements: `version`, and unknown keys. */
export type SceneExtra = Record<string, unknown>;

/** The scene format generation this frontend writes. */
export const SCENE_VERSION = 1;

/**
 * The scene to save: this document's elements inside everything else the
 * opened scene held. A newer bava's version and top-level keys go back as they
 * came; replacing them with `{version: 1}` would delete what the file format
 * promises to keep.
 */
export function sceneToSave(extra: SceneExtra, elements: unknown[]): Scene {
  return { version: SCENE_VERSION, ...extra, elements } as Scene;
}

function extraOf(scene: Scene | null | undefined): SceneExtra {
  if (!scene || typeof scene !== 'object') return {};
  const extra: SceneExtra = { ...(scene as Record<string, unknown>) };
  delete extra.elements;
  return extra;
}

export function createDocument(io: DocumentIO = overIPC) {
  // bava launches with nothing open: New or a successful open opens one.
  let isOpen = $state.raw(false);
  let path = $state.raw<string | null>(null);
  let source = $state.raw('');
  // Counts each page that arrives (open, reload, reset, close), so the editor
  // is handed a page when one arrives and never while it is being typed in.
  let generation = $state.raw(0);
  // Numbers each open, and moves on when a page is closed or started: an
  // open answering after a newer one began is dropped, never applied.
  let opening = 0;
  // Counts the pages that replaced the document (an open that succeeded, a
  // close, a new page). A save that sees it move wrote for a page no longer
  // open; an open that failed replaced nothing, so the save is still its own.
  let replaced = 0;
  // Where the page's text lives while an editor has it (bindSource).
  let readSource: (() => string) | null = null;
  let stamp = $state.raw<Stamp | null>(null);
  let dirty = $state.raw(false);
  // Counts edits. A save records the count it started from and marks the
  // document clean only if nothing changed while it was writing: an autosave
  // runs while the user keeps working.
  let revision = 0;
  let error = $state.raw<string | null>(null);
  // Why the open page's canvas block could not be read. Saving would replace
  // that block with an empty canvas, so the page stays read-only and unsaved.
  let canvasError = $state.raw('');
  let sceneExtra: SceneExtra = {};

  return {
    /** Whether any document, untitled or not, is open. */
    get generation() {
      return generation;
    },
    get isOpen() {
      return isOpen;
    },
    get path() {
      return path;
    },
    get source() {
      return source;
    },
    get dirty() {
      return dirty;
    },
    get error() {
      return error;
    },
    /** Why the open page's canvas could not be read; '' when it could. The page is read-only. */
    get canvasError() {
      return canvasError;
    },
    /** The opened scene's version and unknown top-level keys, for saving. */
    get sceneExtra(): SceneExtra {
      return sceneExtra;
    },

    /**
     * The Document editor holds the page's text while it is open; a save
     * reads it from there rather than being told on every keystroke. Returns
     * a function that lets it go.
     */
    bindSource(read: () => string): () => void {
      readSource = read;
      return () => {
        if (readSource === read) readSource = null;
      };
    },

    /** Mark the document changed. Called by the canvas and the editor. */
    touch() {
      revision += 1;
      dirty = true;
    },

    /** Opens a file; `stale` when a newer open, a close or a new page overtook it, and nothing changed. */
    async open(next: string): Promise<OpenResult & { stale?: boolean }> {
      const asked = (opening += 1);
      const result = await io.open(next);
      if (asked !== opening) return { ...result, stale: true };
      if (result.error) {
        // The previous document stays open: replacing it with an empty window
        // because a different file failed to load loses the user's place.
        error = result.error;
        return result;
      }
      replaced += 1;
      isOpen = true;
      path = result.path;
      source = result.source;
      canvasError = result.canvasError ?? '';
      sceneExtra = extraOf(result.scene);
      stamp = result.stamp;
      dirty = false;
      error = null;
      generation += 1;
      return result;
    },

    /**
     * Write to a new path: an untitled document, or Save As.
     *
     * Deliberately does not open the path first. The file usually does not
     * exist yet, and opening it fails and leaves no path to save to: exactly
     * how saving a new drawing was broken before this existed. There is no
     * conflict check either, because there is no earlier read to conflict with.
     */
    async saveAs(next: string, scene: Scene) {
      // Onto its own file, it would replace the canvas block with an empty one.
      if (canvasError) return { conflict: false, saved: false };
      const asked = replaced;
      const started = revision;
      if (readSource) source = readSource();
      const result = await io.save(next, source, scene);
      // Another page opened while it wrote: the file is written, but the
      // document is that page now, and keeps its own path and state.
      if (asked !== replaced) return { conflict: false, saved: false, stale: true };
      if (result.error) {
        error = result.error;
        return { conflict: false, saved: false };
      }

      path = next;
      stamp = result.stamp;
      dirty = revision !== started;
      error = null;
      return { conflict: false, saved: true };
    },

    /**
     * The file was renamed or moved (the Files tree): follow it. The
     * contents, unsaved changes and stamp stay; a rename keeps a file's
     * modification time, so the next save's conflict check still holds.
     */
    moved(next: string) {
      path = next;
    },

    /** No page open: a Space shows its tree and nothing else. The caller settles unsaved work first. */
    close() {
      opening += 1;
      replaced += 1;
      generation += 1;
      isOpen = false;
      path = null;
      source = '';
      sceneExtra = {};
      stamp = null;
      dirty = false;
      error = null;
      canvasError = '';
    },

    /** Become a new, clean, untitled document. The caller settles unsaved work first. */
    reset() {
      opening += 1;
      replaced += 1;
      generation += 1;
      isOpen = true;
      path = null;
      source = '';
      sceneExtra = {};
      stamp = null;
      dirty = false;
      error = null;
      canvasError = '';
    },

    /** Take the disk's version, discarding local changes. */
    async reload() {
      if (path) return this.open(path);
      return null;
    },

    /**
     * Write the document. Returns `{conflict: true}` without writing if the
     * file changed on disk, unless the caller has already decided to overwrite.
     *
     * `stale` when another page opened while it waited: the scene the caller
     * gave belongs to the page that was open, so nothing is written into the
     * new one, and the new one's state is left alone.
     */
    async save(scene: Scene, options: { overwrite?: boolean } = {}) {
      if (!path || canvasError) return { conflict: false, saved: false };
      const asked = replaced;
      const started = revision;

      if (!options.overwrite && stamp) {
        const changed = await io.changedOnDisk(path, stamp);
        if (asked !== replaced) return { conflict: false, saved: false, stale: true };
        if (changed) return { conflict: true, saved: false };
      }

      if (readSource) source = readSource();
      const result = await io.save(path, source, scene);
      if (asked !== replaced) return { conflict: false, saved: false, stale: true };
      if (result.error) {
        error = result.error;
        return { conflict: false, saved: false };
      }

      stamp = result.stamp;
      dirty = revision !== started;
      error = null;
      return { conflict: false, saved: true };
    },
  };
}
