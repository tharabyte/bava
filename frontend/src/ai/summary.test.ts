import { describe, expect, it } from 'vitest';
import { createSummary } from './summary.svelte';

describe('the round summary', () => {
  it('gathers a round and shows it when the last claim ends', () => {
    const summary = createSummary();
    summary.claims(['Notes.md']);
    summary.created('Overview');
    summary.record('Notes.md', { applied: ['replaced b2', 'added e3'], refused: ['b9: no such block'] });
    summary.record('Overview.md', { applied: ['inserted a block at the start'], refused: [] });
    summary.record('Notes.md', { applied: ['removed e1'], refused: ['e2: it is locked; ask the user to unlock it'] });
    expect(summary.shown).toBeNull();
    summary.claims(['Notes.md', 'Overview.md']);
    summary.claims([]);
    expect(summary.shown).toEqual({
      created: [{ name: 'Overview', what: 'new page' }],
      changed: [
        { name: 'Notes', what: '3 changes' },
        { name: 'Overview', what: '1 change' },
      ],
      skipped: [
        { name: 'Notes', what: 'b9: no such block' },
        { name: 'Notes', what: 'e2: it is locked; ask the user to unlock it' },
      ],
      renamed: [],
      moved: [],
      trashed: [],
      other: [],
    });
  });

  it('the summary lists renames and moves, old to new', () => {
    const summary = createSummary();
    summary.organised({ op: 'rename', path: 'Notes.md', name: 'Shop notes', folder: '' }, { path: 'Shop notes.md', repaired: 3, skipped: [], missing: [], locked: false });
    summary.organised({ op: 'move', path: 'Shop notes.md', name: '', folder: 'Archive' }, { path: 'Archive/Shop notes.md', repaired: 1, skipped: [], missing: [], locked: false });
    summary.organised({ op: 'move', path: 'Designs', name: '', folder: '' }, { path: 'Designs', repaired: 0, skipped: [], missing: [], locked: false });
    const shown = summary.end();
    expect(shown?.renamed).toEqual([{ name: 'Notes → Shop notes', what: '3 links repaired' }]);
    expect(shown?.moved).toEqual([
      { name: 'Shop notes → Archive', what: '1 link repaired' },
      { name: 'Designs → the top of the Space', what: '' },
    ]);
  });

  it('moved to Trash, skipped and other pages', () => {
    const summary = createSummary();
    summary.organised({ op: 'trash', path: 'Old shop notes.md', name: '', folder: '' }, { path: 'Old shop notes.md', repaired: 0, skipped: [], missing: ['Marketing.md'], locked: false });
    summary.organised({ op: 'rename', path: 'Billing.md', name: 'x', folder: '' }, { path: 'Billing.md', repaired: 0, skipped: [], missing: [], locked: true });
    summary.organised({ op: 'move', path: 'A.md', name: '', folder: 'B' }, { path: 'B/A.md', repaired: 0, skipped: ['Plan.md'], missing: [], locked: false });
    const shown = summary.end();
    expect(shown?.trashed).toEqual([{ name: 'Old shop notes', what: 'restorable from Trash' }]);
    expect(shown?.skipped).toEqual([{ name: 'Billing', what: 'locked' }]);
    expect(shown?.other).toEqual([
      { name: 'Marketing', what: 'link to Old shop notes now missing' },
      { name: 'Plan', what: 'link to A not repaired' },
    ]);
  });

  it('pages another AI edits, or that the user stopped, are skipped', () => {
    const summary = createSummary();
    const none = { path: '', repaired: 0, skipped: [], missing: [], locked: false };
    summary.organised({ op: 'skipped', path: 'Designs/Ingest.md', name: 'held', folder: '' }, none);
    summary.organised({ op: 'skipped', path: 'Plan.md', name: 'stopped', folder: '' }, none);
    expect(summary.end()?.skipped).toEqual([
      { name: 'Ingest', what: 'being edited by another AI' },
      { name: 'Plan', what: 'you stopped the AI on it' },
    ]);
  });

  it('a folder made counts as created', () => {
    const summary = createSummary();
    summary.organised({ op: 'folder', path: '', name: 'Archive', folder: '' }, { path: 'Archive', repaired: 0, skipped: [], missing: [], locked: false });
    expect(summary.end()?.created).toEqual([{ name: 'Archive', what: 'folder' }]);
  });

  it('shows nothing for a round that changed nothing, and starts afresh', () => {
    const summary = createSummary();
    summary.claims(['Notes.md']);
    summary.claims([]);
    expect(summary.shown).toBeNull();
    summary.claims(['A.md']);
    summary.record('A.md', { applied: ['removed e1'], refused: [] });
    summary.claims([]);
    expect(summary.shown?.changed).toEqual([{ name: 'A', what: '1 change' }]);
    summary.claims(['B.md']);
    expect(summary.shown).not.toBeNull();
    summary.clear();
    expect(summary.shown).toBeNull();
  });
});
