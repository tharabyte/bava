import { describe, expect, it, vi } from 'vitest';
import { createFileActions, type Choice, type PromptKind } from './actions.svelte';

const scene = { version: 1, elements: [] };

function doc(over: Record<string, unknown> = {}) {
  return {
    path: '/w/notes.md' as string | null,
    dirty: false,
    open: vi.fn().mockResolvedValue({ error: '' }),
    save: vi.fn().mockResolvedValue({ conflict: false, saved: true }),
    saveAs: vi.fn().mockResolvedValue({ conflict: false, saved: true }),
    reload: vi.fn().mockResolvedValue({ error: '' }),
    reset: vi.fn(),
    close: vi.fn(),
    ...over,
  };
}

/** Answers every prompt with a fixed choice, and records what was asked. */
function answering(choice: Choice) {
  const asked: PromptKind[] = [];
  return {
    asked,
    ask: vi.fn(async (kind: PromptKind) => {
      asked.push(kind);
      return choice;
    }),
  };
}

function actionsFor(d: ReturnType<typeof doc>, prompt: ReturnType<typeof answering>, chosenPath: string | null = '/w/new.md') {
  return createFileActions({
    document: d,
    ask: prompt.ask,
    currentScene: () => scene,
    chooseSavePath: vi.fn().mockResolvedValue(chosenPath),
  });
}

describe('opening a file', () => {
  it('counts an open a newer one overtook as nothing opened', async () => {
    const d = doc({ open: vi.fn().mockResolvedValue({ error: '', stale: true }) });
    expect(await actionsFor(d, answering('cancel')).open('/w/other.md')).toBe(false);
  });

  it('opens straight away when there is nothing unsaved', async () => {
    const d = doc();
    const prompt = answering('cancel');
    await actionsFor(d, prompt).open('/w/other.md');
    expect(prompt.asked).toEqual([]);
    expect(d.open).toHaveBeenCalledWith('/w/other.md');
  });

  // Opening another file used to discard unsaved work without a word.
  it('asks before discarding unsaved changes', async () => {
    const d = doc({ dirty: true });
    const prompt = answering('cancel');
    await actionsFor(d, prompt).open('/w/other.md');
    expect(prompt.asked).toEqual(['unsaved']);
  });

  it('does nothing when cancelled', async () => {
    const d = doc({ dirty: true });
    await actionsFor(d, answering('cancel')).open('/w/other.md');
    expect(d.open).not.toHaveBeenCalled();
    expect(d.save).not.toHaveBeenCalled();
  });

  it('opens without saving when discarded', async () => {
    const d = doc({ dirty: true });
    await actionsFor(d, answering('discard')).open('/w/other.md');
    expect(d.save).not.toHaveBeenCalled();
    expect(d.open).toHaveBeenCalledWith('/w/other.md');
  });

  it('saves first when asked to', async () => {
    const d = doc({ dirty: true });
    const order: string[] = [];
    d.save.mockImplementation(async () => {
      order.push('save');
      return { conflict: false, saved: true };
    });
    d.open.mockImplementation(async () => {
      order.push('open');
      return { error: '' };
    });

    await actionsFor(d, answering('save')).open('/w/other.md');

    expect(order).toEqual(['save', 'open']);
  });

  // If the save did not happen, opening would still lose the work.
  it('does not open when the save it was told to do fails', async () => {
    const d = doc({ dirty: true, save: vi.fn().mockResolvedValue({ conflict: false, saved: false }) });
    await actionsFor(d, answering('save')).open('/w/other.md');
    expect(d.open).not.toHaveBeenCalled();
  });
});

describe('saving', () => {
  it('asks for a path when the document is untitled', async () => {
    const d = doc({ path: null });
    await actionsFor(d, answering('cancel')).save();
    expect(d.saveAs).toHaveBeenCalledWith('/w/new.md', scene);
    expect(d.save).not.toHaveBeenCalled();
  });

  it('does nothing when the save dialog is cancelled', async () => {
    const d = doc({ path: null });
    await actionsFor(d, answering('cancel'), null).save();
    expect(d.saveAs).not.toHaveBeenCalled();
  });

  it('saves a titled document in place', async () => {
    const d = doc();
    await actionsFor(d, answering('cancel')).save();
    expect(d.save).toHaveBeenCalledWith(scene);
  });

  // A conflict used to do nothing visible: the user clicked Save and nothing
  // was saved, with no word as to why.
  it('asks when the file changed on disk', async () => {
    const d = doc({ save: vi.fn().mockResolvedValue({ conflict: true, saved: false }) });
    const prompt = answering('cancel');
    await actionsFor(d, prompt).save();
    expect(prompt.asked).toEqual(['conflict']);
  });

  it('overwrites when told to keep the local version', async () => {
    const d = doc({ save: vi.fn().mockResolvedValueOnce({ conflict: true, saved: false }) });
    d.save.mockResolvedValueOnce({ conflict: false, saved: true });

    await actionsFor(d, answering('overwrite')).save();

    expect(d.save).toHaveBeenLastCalledWith(scene, { overwrite: true });
  });

  it('reloads from disk when told to take the disk version', async () => {
    const d = doc({ save: vi.fn().mockResolvedValue({ conflict: true, saved: false }) });
    await actionsFor(d, answering('reload')).save();
    expect(d.reload).toHaveBeenCalled();
  });
});

describe('a new file', () => {
  it('starts untitled straight away when there is nothing unsaved', async () => {
    const d = doc();
    const prompt = answering('cancel');
    await actionsFor(d, prompt).create();
    expect(prompt.asked).toEqual([]);
    expect(d.reset).toHaveBeenCalled();
  });

  it('keeps the current document when cancelled', async () => {
    const d = doc({ dirty: true });
    await actionsFor(d, answering('cancel')).create();
    expect(d.reset).not.toHaveBeenCalled();
  });

  it('saves first when asked to', async () => {
    const d = doc({ dirty: true });
    await actionsFor(d, answering('save')).create();
    expect(d.save).toHaveBeenCalled();
    expect(d.reset).toHaveBeenCalled();
  });
});

describe('save as', () => {
  it('always asks for a path, even for a titled document', async () => {
    const d = doc();
    expect(await actionsFor(d, answering('cancel'), '/w/copy.md').saveAs()).toBe(true);
    expect(d.saveAs).toHaveBeenCalledWith('/w/copy.md', scene);
    expect(d.save).not.toHaveBeenCalled();
  });

  it('does nothing when the dialog is cancelled', async () => {
    const d = doc();
    expect(await actionsFor(d, answering('cancel'), null).saveAs()).toBe(false);
    expect(d.saveAs).not.toHaveBeenCalled();
  });
});

describe('reporting the outcome', () => {
  it('open resolves true only when the file was opened', async () => {
    expect(await actionsFor(doc(), answering('cancel')).open('/w/a.md')).toBe(true);
    expect(await actionsFor(doc({ dirty: true }), answering('cancel')).open('/w/a.md')).toBe(false);
    const failing = doc({ open: vi.fn().mockResolvedValue({ error: 'no such file' }) });
    expect(await actionsFor(failing, answering('cancel')).open('/w/a.md')).toBe(false);
  });

  it('create resolves true only when a new document was started', async () => {
    expect(await actionsFor(doc(), answering('cancel')).create()).toBe(true);
    expect(await actionsFor(doc({ dirty: true }), answering('cancel')).create()).toBe(false);
  });
});

// Opening a Space, or trashing the open page, closes the page
// first; unsaved work is settled the same way as for any other replacement.
describe('closing the page', () => {
  it('closes straight away when nothing is unsaved', async () => {
    const d = doc();
    expect(await actionsFor(d, answering('cancel')).close()).toBe(true);
    expect(d.close).toHaveBeenCalled();
  });

  it('keeps the page when cancelled', async () => {
    const d = doc({ dirty: true });
    expect(await actionsFor(d, answering('cancel')).close()).toBe(false);
    expect(d.close).not.toHaveBeenCalled();
  });

  it('discards when told to', async () => {
    const d = doc({ dirty: true });
    expect(await actionsFor(d, answering('discard')).close()).toBe(true);
    expect(d.save).not.toHaveBeenCalled();
    expect(d.close).toHaveBeenCalled();
  });
});

describe('autosave while asking', () => {
  // A save timer firing while the prompt waited wrote the page, so Don't
  // Save discarded nothing.
  it('holds autosave from before the question until the next page is open', async () => {
    const events: string[] = [];
    const d = doc({
      dirty: true,
      open: vi.fn(async () => {
        events.push('open');
        return { error: '' };
      }),
    });
    const actions = createFileActions({
      document: d,
      ask: vi.fn(async () => {
        events.push('ask');
        return 'discard' as Choice;
      }),
      currentScene: () => scene,
      chooseSavePath: vi.fn().mockResolvedValue(null),
      hold: async () => {
        events.push('hold');
        return () => events.push('release');
      },
    });
    await actions.open('/w/other.md');
    expect(events).toEqual(['hold', 'ask', 'open', 'release']);
  });

  it('releases the hold when the question is cancelled', async () => {
    const events: string[] = [];
    const actions = createFileActions({
      document: doc({ dirty: true }),
      ask: vi.fn(async () => 'cancel' as Choice),
      currentScene: () => scene,
      chooseSavePath: vi.fn().mockResolvedValue(null),
      hold: async () => {
        events.push('hold');
        return () => events.push('release');
      },
    });
    expect(await actions.close()).toBe(false);
    expect(events).toEqual(['hold', 'release']);
  });
});

describe('quitting', () => {
  it('quits straight away when nothing is unsaved', async () => {
    const d = doc();
    const prompt = answering('cancel');
    expect(await actionsFor(d, prompt).quit({ autosave: false })).toBe(true);
    expect(prompt.asked).toEqual([]);
  });

  it('asks about unsaved work when autosave is off', async () => {
    const d = doc({ dirty: true });
    const prompt = answering('cancel');
    expect(await actionsFor(d, prompt).quit({ autosave: false })).toBe(false);
    expect(prompt.asked).toEqual(['unsaved']);
  });

  it('quits without saving when told to', async () => {
    const d = doc({ dirty: true });
    expect(await actionsFor(d, answering('discard')).quit({ autosave: false })).toBe(true);
    expect(d.save).not.toHaveBeenCalled();
  });

  it('saves without asking when autosave is on and the page has a file', async () => {
    const d = doc({ dirty: true });
    const prompt = answering('cancel');
    expect(await actionsFor(d, prompt).quit({ autosave: true })).toBe(true);
    expect(prompt.asked).toEqual([]);
    expect(d.save).toHaveBeenCalledWith(scene);
  });

  it('asks about an untitled page even with autosave on', async () => {
    const d = doc({ dirty: true, path: null });
    const prompt = answering('cancel');
    expect(await actionsFor(d, prompt).quit({ autosave: true })).toBe(false);
    expect(prompt.asked).toEqual(['unsaved']);
  });

  // A save that keeps failing (a full disk, a share gone) would otherwise
  // refuse every quit: the question offers Discard.
  it('asks when the silent save fails', async () => {
    const d = doc({ dirty: true, save: vi.fn().mockResolvedValue({ conflict: false, saved: false }) });
    const prompt = answering('discard');
    expect(await actionsFor(d, prompt).quit({ autosave: true })).toBe(true);
    expect(prompt.asked).toEqual(['unsaved']);
  });
});
