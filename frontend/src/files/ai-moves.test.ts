import { describe, expect, it, vi } from 'vitest';
import { createAiMoves } from './ai-moves.svelte';

const ok = (path: string) => ({ path, error: '', repaired: 1, unplaced: [] });

describe('the AI’s renames and moves, for ⌘Z in Files', () => {
  it('⌘Z in Files takes back the last AI move', async () => {
    const moves = createAiMoves();
    moves.push({ kind: 'move', from: 'Notes.md', to: 'Archive/Notes.md' });
    const relocate = vi.fn(async () => ok('Notes.md'));
    expect(await moves.undo(relocate)).toBe('');
    expect(relocate).toHaveBeenCalledWith({ kind: 'move', path: 'Archive/Notes.md', folder: '' });
    expect(moves.size).toBe(0);
  });

  it('again for the one before, a rename by its old name', async () => {
    const moves = createAiMoves();
    moves.push({ kind: 'rename', from: 'Designs/Ingest.md', to: 'Designs/Intake.md' });
    moves.push({ kind: 'move', from: 'Designs/Intake.md', to: 'Intake.md' });
    const relocate = vi.fn(async (op: { path: string }) => ok(op.path));
    await moves.undo(relocate);
    await moves.undo(relocate);
    expect(relocate).toHaveBeenNthCalledWith(1, { kind: 'move', path: 'Intake.md', folder: 'Designs' });
    expect(relocate).toHaveBeenNthCalledWith(2, { kind: 'rename', path: 'Designs/Intake.md', name: 'Ingest' });
  });

  it('a folder keeps its name as it was', async () => {
    const moves = createAiMoves();
    moves.push({ kind: 'rename', from: 'Old stuff', to: 'Archive' });
    const relocate = vi.fn(async () => ok('Old stuff'));
    await moves.undo(relocate);
    expect(relocate).toHaveBeenCalledWith({ kind: 'rename', path: 'Archive', name: 'Old stuff' });
  });

  it('nothing to take back does nothing', async () => {
    const relocate = vi.fn();
    expect(await createAiMoves().undo(relocate)).toBeNull();
    expect(relocate).not.toHaveBeenCalled();
  });

  it('a failed take-back leaves the list, with why, so older ones stay reachable', async () => {
    const moves = createAiMoves();
    moves.push({ kind: 'move', from: 'C.md', to: 'D/C.md' });
    moves.push({ kind: 'move', from: 'A.md', to: 'B/A.md' });
    expect(await moves.undo(vi.fn(async () => ({ path: '', error: 'taken', repaired: 0, unplaced: [] })))).toBe('taken');
    expect(moves.size).toBe(1);
  });

  it('the user’s own moves are not on it: one that touches an AI move drops it', () => {
    const moves = createAiMoves();
    moves.push({ kind: 'move', from: 'Plan.md', to: 'Archive/Plan.md' });
    moves.push({ kind: 'rename', from: 'Old', to: 'Notes' });
    moves.push({ kind: 'rename', from: 'X.md', to: 'Y.md' });
    moves.userTouched('Archive');
    moves.userTouched('Notes/Page.md');
    expect(moves.size).toBe(1);
  });

  it('another Space starts an empty list', () => {
    const moves = createAiMoves();
    moves.push({ kind: 'move', from: 'A.md', to: 'B/A.md' });
    moves.clear();
    expect(moves.size).toBe(0);
  });

  it('a move pushed while one is taken back stays', async () => {
    const moves = createAiMoves();
    moves.push({ kind: 'move', from: 'A.md', to: 'B/A.md' });
    let finish: (v: { path: string; error: string; repaired: number; unplaced: string[] }) => void = () => {};
    const undone = moves.undo(() => new Promise((resolve) => (finish = resolve)));
    moves.push({ kind: 'move', from: 'C.md', to: 'D/C.md' });
    finish(ok('A.md'));
    await undone;
    expect(moves.size).toBe(1);
    const relocate = vi.fn(async () => ok('C.md'));
    await moves.undo(relocate);
    expect(relocate).toHaveBeenCalledWith({ kind: 'move', path: 'D/C.md', folder: '' });
  });
});
