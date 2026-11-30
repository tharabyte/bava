import { describe, expect, it, vi } from 'vitest';
import { organise, type OrganiseDeps } from './organise';

const PAGES = [
  { path: 'Notes.md', text: '# Notes\n\nSee [Ingest](Designs/Ingest.md).\n' },
  { path: 'Designs/Ingest.md', text: '# Ingest\n' },
  { path: 'Locked.md', text: '---\nbava:\n  locked: true\n---\n# Locked\n' },
  { path: 'Vault/Secret.md', text: '---\nbava:\n  locked: true\n---\n# Secret\n' },
];

function deps(over: Partial<OrganiseDeps> = {}): OrganiseDeps {
  return {
    index: vi.fn(async () => PAGES),
    relocate: vi.fn(async (op) => ({ path: op.kind === 'rename' ? 'Designs/Intake.md' : `${op.folder}/Ingest.md`, error: '', repaired: 1, unplaced: [] })),
    trash: vi.fn(async () => ''),
    createFolder: vi.fn(async (folder, name) => ({ path: folder ? `${folder}/${name}` : name, error: '' })),
    ...over,
  };
}

describe('organising for the AI', () => {
  it('a rename answers its new path and the links repaired', async () => {
    const d = deps();
    const answer = await organise({ op: 'rename', path: 'Designs/Ingest.md', name: 'Intake', folder: '' }, d);
    expect(answer).toMatchObject({ path: 'Designs/Intake.md', repaired: 1, locked: false });
    expect(d.relocate).toHaveBeenCalledWith({ kind: 'rename', path: 'Designs/Ingest.md', name: 'Intake' });
  });

  it('a locked page is refused', async () => {
    const d = deps();
    expect(await organise({ op: 'rename', path: 'Locked.md', name: 'x', folder: '' }, d)).toMatchObject({ locked: true });
    expect(d.relocate).not.toHaveBeenCalled();
  });

  it('a folder holding a locked page is refused', async () => {
    const d = deps();
    expect(await organise({ op: 'trash', path: 'Vault', name: '', folder: '' }, d)).toMatchObject({ locked: true });
    expect(d.trash).not.toHaveBeenCalled();
  });

  it('move to Trash names the links now missing', async () => {
    const d = deps();
    const answer = await organise({ op: 'trash', path: 'Designs/Ingest.md', name: '', folder: '' }, d);
    expect(d.trash).toHaveBeenCalledWith('Designs/Ingest.md');
    expect(answer).toMatchObject({ path: 'Designs/Ingest.md', missing: ['Notes.md'] });
  });

  it('a failure the Space reports is thrown, with its words', async () => {
    await expect(organise({ op: 'move', path: 'Notes.md', name: '', folder: 'Designs' }, deps({ relocate: vi.fn(async () => ({ path: '', error: 'a page is already there', repaired: 0, unplaced: [] })) }))).rejects.toThrow('a page is already there');
  });

  it('a Space that cannot be read is refused, not taken as unlocked', async () => {
    const d = deps({ index: vi.fn(async () => null) });
    await expect(organise({ op: 'move', path: 'Locked.md', name: '', folder: 'Designs' }, d)).rejects.toThrow();
    expect(d.relocate).not.toHaveBeenCalled();
  });

  it('a page Bava refused is only noted: nothing is read or done', async () => {
    const d = deps();
    expect(await organise({ op: 'skipped', path: 'Notes.md', name: 'held', folder: '' }, d)).toMatchObject({ path: 'Notes.md', locked: false });
    expect(d.index).not.toHaveBeenCalled();
    expect(d.relocate).not.toHaveBeenCalled();
    expect(d.trash).not.toHaveBeenCalled();
  });

  it('a folder is made where asked', async () => {
    const answer = await organise({ op: 'folder', path: '', name: 'Archive', folder: 'Designs' }, deps());
    expect(answer.path).toBe('Designs/Archive');
  });
});
