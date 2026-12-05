/**
 * Opening and saving, with the prompts that stop work being lost.
 *
 * The policy lives here rather than in markup because it is exactly the logic
 * that was broken: saving an untitled drawing never reached disk, opening
 * another file discarded unsaved changes without a word, and a save conflict
 * did nothing visible. Each of those is a test now.
 */
import type { Scene } from '../../bindings/github.com/tharabyte/bava/internal/format/models';

export type PromptKind = 'unsaved' | 'conflict';

/** `unsaved` answers with save/discard/cancel; `conflict` with reload/overwrite/cancel. */
export type Choice = 'save' | 'discard' | 'reload' | 'overwrite' | 'cancel';

type SaveOutcome = { conflict: boolean; saved: boolean; stale?: boolean };

export type FileActionDocument = {
  readonly path: string | null;
  readonly dirty: boolean;
  /** `stale` when a newer open overtook it: nothing was opened. */
  open(path: string): Promise<{ error: string; stale?: boolean }>;
  save(scene: Scene, options?: { overwrite?: boolean }): Promise<SaveOutcome>;
  saveAs(path: string, scene: Scene): Promise<SaveOutcome>;
  reload(): Promise<unknown>;
  /** Become a new untitled document. */
  reset(): void;
  /** No page open. */
  close(): void;
};

export type FileActionOptions = {
  document: FileActionDocument;
  /** Shows a prompt and resolves with the user's choice. */
  ask(kind: PromptKind): Promise<Choice>;
  currentScene(): Scene;
  /** The native save dialog. Resolves null when cancelled. */
  chooseSavePath(): Promise<string | null>;
  /**
   * Keeps autosave from writing while the open page is being settled and
   * replaced; resolves a release. Without it, a save timer firing while the
   * prompt waits writes the page the user is about to discard.
   */
  hold?(): Promise<() => void>;
};

export function createFileActions(options: FileActionOptions) {
  const { document: doc, ask, currentScene, chooseSavePath } = options;

  /** Runs `settle` with autosave held, released once it is done. */
  async function held<T>(settle: () => Promise<T>): Promise<T> {
    const release = options.hold ? await options.hold() : () => {};
    try {
      return await settle();
    } finally {
      release();
    }
  }

  async function save(): Promise<boolean> {
    if (!doc.path) {
      const path = await chooseSavePath();
      // Cancelling the dialog is a decision, not a failure.
      if (!path) return false;
      return (await doc.saveAs(path, currentScene())).saved;
    }

    const outcome = await doc.save(currentScene());
    if (!outcome.conflict) return outcome.saved;

    // Another program wrote the file. Overwriting it is the one outcome with
    // no undo, so the user decides.
    switch (await ask('conflict')) {
      case 'overwrite':
        return (await doc.save(currentScene(), { overwrite: true })).saved;
      case 'reload':
        await doc.reload();
        return false;
      default:
        return false;
    }
  }

  async function saveAs(): Promise<boolean> {
    const path = await chooseSavePath();
    if (!path) return false;
    return (await doc.saveAs(path, currentScene())).saved;
  }

  /** Resolves true when it is safe to replace the open document. */
  async function settleUnsaved(): Promise<boolean> {
    if (!doc.dirty) return true;
    switch (await ask('unsaved')) {
      case 'save':
        // If the save did not happen, going on would still lose the work.
        return save();
      case 'discard':
        return true;
      default:
        return false;
    }
  }

  /** Resolves true when the file is now open. */
  function open(path: string): Promise<boolean> {
    return held(async () => {
      if (!(await settleUnsaved())) return false;
      const result = await doc.open(path);
      return !result.error && !result.stale;
    });
  }

  /** Resolves true when a new untitled document replaced the open one. */
  function create(): Promise<boolean> {
    return held(async () => {
      if (!(await settleUnsaved())) return false;
      doc.reset();
      return true;
    });
  }

  /** Resolves true when no page is open any more (opening a Space, trashing the page). */
  function close(): Promise<boolean> {
    return held(async () => {
      if (!(await settleUnsaved())) return false;
      doc.close();
      return true;
    });
  }

  /**
   * Resolves true when bava may quit. With autosave on, a page with a file is
   * saved without asking, as autosave would have; otherwise, or when that
   * save did not happen, the user is asked.
   */
  function quit(settings: { autosave: boolean }): Promise<boolean> {
    return held(async () => {
      if (!doc.dirty) return true;
      if (settings.autosave && doc.path && (await save())) return true;
      // Asked, so a save that keeps failing can still be discarded.
      return settleUnsaved();
    });
  }

  return { open, create, save, saveAs, close, quit };
}
