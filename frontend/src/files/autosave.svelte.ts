/**
 * Autosave: writing an open document without being asked.
 *
 * Three modes: off, after a quiet period, when focus leaves. It is off by
 * default, and it never writes an untitled document: that would mean a save dialog nobody asked
 * for, or a path made up for them.
 *
 * A conflict (another program wrote the file) pauses autosave rather than
 * prompting. A dialog appearing mid-sentence because a background save found
 * a conflict is worse than no autosave. The status bar says so, and the next
 * save the user makes by hand decides the conflict and resumes it. A save
 * that fails, or that Go refuses, pauses it the same way.
 */
export type AutosaveMode = "off" | "afterDelay" | "onFocusChange";

export type AutosaveOptions = {
  settings(): { mode: AutosaveMode; delayMs: number };
  document: { readonly path: string | null; readonly dirty: boolean };
  /** Saves in place without prompting. A conflict is reported, not resolved. */
  /** `stale`: another page opened while it saved, so it wrote nothing on purpose. */
  save(): Promise<{ conflict: boolean; saved: boolean; stale?: boolean }>;
};

export function createAutosave(options: AutosaveOptions) {
  const { settings, document: doc, save } = options;

  let timer: ReturnType<typeof setTimeout> | undefined;
  let pauseReason = $state.raw<"conflict" | "error" | null>(null);
  let saving: Promise<void> | null = null;
  // A save was asked for while one was already writing.
  let again = false;
  // A file is moving: nothing is written until it is released.
  let held = 0;
  // Torn down: nothing is ever written again.
  let destroyed = false;

  function cancel() {
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
  }

  function eligible(): boolean {
    return (
      !destroyed &&
      held === 0 &&
      pauseReason === null &&
      doc.path !== null &&
      doc.dirty
    );
  }

  async function run(): Promise<void> {
    if (saving) {
      again = true;
      return saving;
    }
    if (!eligible()) return;
    saving = (async () => {
      try {
        const outcome = await save();
        // Stale: another page opened while it saved, and it wrote nothing on
        // purpose. That is not a failure, so nothing pauses.
        if (!outcome.stale) {
          if (outcome.conflict) pauseReason = "conflict";
          // Refused (Go answered and wrote nothing): the next try fails the
          // same way, so it pauses as a failed save does.
          else if (!outcome.saved) pauseReason = "error";
        }
      } catch {
        // Nothing awaits a timer. Pause and say so, rather than retrying into
        // the same failure on every keystroke.
        pauseReason = "error";
      } finally {
        saving = null;
      }
      if (again) {
        again = false;
        await run();
      }
    })();
    return saving;
  }

  return {
    get paused(): boolean {
      return pauseReason !== null;
    },

    /** Why autosave stopped: another program wrote the file, or a save failed or was refused. */
    get pauseReason(): "conflict" | "error" | null {
      return pauseReason;
    },

    /** Call after every edit to the document. */
    changed(): void {
      if (settings().mode !== "afterDelay" || !eligible()) return;
      cancel();
      timer = setTimeout(() => {
        timer = undefined;
        void run();
      }, settings().delayMs);
    },

    /** Call when the window loses focus. */
    focusLost(): Promise<void> {
      if (settings().mode !== "onFocusChange") return Promise.resolve();
      return run();
    },

    /**
     * Before a file moves: cancel a waiting save, wait for one already
     * writing, and write nothing more until the returned release is called,
     * once the document knows its new path. An edit made meanwhile is saved
     * after release.
     */
    async hold(): Promise<() => void> {
      held += 1;
      cancel();
      if (saving) await saving;
      let released = false;
      return () => {
        if (released) return;
        released = true;
        held -= 1;
        if (held === 0) this.changed();
      };
    },

    /** After the user settles a conflict, or opens another document. */
    resume(): void {
      pauseReason = null;
    },

    destroy(): void {
      destroyed = true;
      cancel();
    },
  };
}

export type Autosave = ReturnType<typeof createAutosave>;
