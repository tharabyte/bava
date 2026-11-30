import { describe, expect, it } from 'vitest';
import { createComposer, foldChips, keyAction, selectionChip } from './composer.svelte';

describe('the message box', () => {
  it('the selection becomes a chip', () => {
    expect(selectionChip({ shapes: 3, text: '' })).toEqual({ kind: 'shapes', label: '3 shapes' });
    expect(selectionChip({ shapes: 1, text: '' })).toEqual({ kind: 'shapes', label: '1 shape' });
    expect(selectionChip({ shapes: 0, text: '  Payments are taken weekly  ' })).toEqual({ kind: 'text', label: '“Payments are taken weekly”' });
    expect(selectionChip({ shapes: 0, text: '' })).toBeNull();
  });

  it('✕ sends without it, until the selection changes', () => {
    const c = createComposer();
    c.select({ shapes: 3, text: '' });
    c.text = 'Explain these';
    expect(c.draft().attach.map((a) => a.kind)).toEqual(['selection']);
    c.dropSelection();
    expect(c.draft().attach).toEqual([]);
    c.select({ shapes: 2, text: '' });
    expect(c.draft().attach[0]).toMatchObject({ kind: 'selection', name: '2 shapes' });
  });

  it('attachments go with the message, and the box empties after sending', () => {
    const c = createComposer();
    c.text = 'Look at this';
    c.attach({ kind: 'folder', name: 'orders-service', path: '/src/orders-service' });
    c.attach({ kind: 'folder', name: 'orders-service', path: '/src/orders-service' });
    expect(c.chips).toHaveLength(1);
    const draft = c.draft();
    expect(draft).toEqual({ text: 'Look at this', attach: [{ kind: 'folder', name: 'orders-service', path: '/src/orders-service' }] });
    c.sent();
    expect(c.text).toBe('');
    expect(c.chips).toEqual([]);
  });

  it('a chip comes off with its ✕', () => {
    const c = createComposer();
    c.attach({ kind: 'file', name: 'a.txt', path: '/a.txt' });
    c.attach({ kind: 'file', name: 'b.txt', path: '/b.txt' });
    c.remove(0);
    expect(c.chips.map((a) => a.name)).toEqual(['b.txt']);
  });

  it('empty cannot send, nor while a reply arrives', () => {
    const c = createComposer();
    expect(c.canSend(false)).toBe(false);
    c.text = '   ';
    expect(c.canSend(false)).toBe(false);
    c.text = 'Hi';
    expect(c.canSend(false)).toBe(true);
    expect(c.canSend(true)).toBe(false);
  });

  it('Enter sends and Shift+Enter breaks', () => {
    expect(keyAction({ key: 'Enter', shiftKey: false, isComposing: false })).toBe('send');
    expect(keyAction({ key: 'Enter', shiftKey: true, isComposing: false })).toBe(null);
    expect(keyAction({ key: 'Enter', shiftKey: false, isComposing: true })).toBe(null);
    expect(keyAction({ key: 'a', shiftKey: false, isComposing: false })).toBe(null);
  });

  it('chips past two rows become +N more', () => {
    const chips = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];
    expect(foldChips(chips, 8)).toEqual({ shown: chips, more: 0 });
    // Room for five: four shown, the fifth place reads "+4 more".
    expect(foldChips(chips, 5)).toEqual({ shown: ['a', 'b', 'c', 'd'], more: 4 });
    expect(foldChips(chips, 1)).toEqual({ shown: [], more: 8 });
  });
});
