// Runs where there is no DOM, as the page worker does.
import { describe, expect, it, vi } from 'vitest';
import { parsePage } from '../docs/markdown';
import type { SceneElement } from '../canvas/scene';
import { pageText } from './page-text';
import { handleWork } from './page-work';

const SOURCE = '# Notes\n\nThe queue drains at night.\n';
const ELEMENTS = [{ id: 'e1', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 1, label: 'Queue' }] as SceneElement[];

describe('the page worker', () => {
  it('reads a closed page as the editor would write it', async () => {
    const reply = await handleWork({ id: 7, kind: 'read', path: 'Notes.md', source: SOURCE, elements: ELEMENTS });
    expect(reply).toEqual({ id: 7, text: pageText({ path: 'Notes.md', doc: parsePage(SOURCE).doc, elements: ELEMENTS }) });
  });

  it('answers a failure with its id, never throwing', async () => {
    const reply = await handleWork({ id: 8, kind: 'read', path: 'Bad.md', source: SOURCE, elements: [null] as unknown as SceneElement[] });
    expect(reply.id).toBe(8);
    expect(reply.error).toBe('Bad.md could not be read.');
  });
});

// One failed font load was kept as the answer for good: every later change
// to a closed page failed with it.
describe('the worker fonts', () => {
  it('a failed load is tried again on the next change', async () => {
    let loads = 0;
    class Face {
      load() {
        loads += 1;
        return loads === 1 ? Promise.reject(new Error('not loaded')) : Promise.resolve(this);
      }
    }
    vi.stubGlobal('FontFace', Face);
    vi.stubGlobal('fonts', { add: () => {} });
    const work = (id: number) =>
      handleWork({ id, kind: 'apply', path: 'Notes.md', file: { source: SOURCE, scene: { elements: [] } }, edit: { version: '' }, theme: {}, fonts: { Geist: '/fonts/Geist.woff2' } });
    try {
      expect((await work(1)).error).toBe('Notes.md could not be changed.');
      expect((await work(2)).error).toBeUndefined();
      expect(loads).toBe(2);
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
