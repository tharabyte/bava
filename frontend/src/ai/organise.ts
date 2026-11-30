/**
 * The AI's organising, done by the window with the Files tree's own code:
 * a folder made, a page or folder renamed, moved or moved to Trash, links
 * repaired as for the user. A locked page, or a folder holding one, is
 * refused; nothing is deleted for good.
 */
import { frontOf, pageLinks } from '../docs/markdown';
import { resolveLink } from '../docs/links';
import { AnswerError } from './answers';

/** `skipped`: a page Bava refused before asking (another AI edits it, or the user stopped it), for the summary; `name` says why. */
export type OrganiseArgs = { op: 'folder' | 'rename' | 'move' | 'trash' | 'skipped'; path: string; name: string; folder: string; holder?: string };

export type OrganiseAnswer = { path: string; repaired: number; skipped: string[]; missing: string[]; locked: boolean };

export type Relocated = { path: string; error: string; repaired: number; unplaced: string[] };

/** The window's own operations, as the Files tree uses them. */
export type OrganiseDeps = {
  index(): Promise<{ path: string; text: string }[] | null>;
  relocate(op: { kind: 'rename' | 'move'; path: string; name?: string; folder?: string }): Promise<Relocated>;
  /** The Space's error, or ''. */
  trash(path: string): Promise<string>;
  createFolder(folder: string, name: string): Promise<{ path: string; error: string }>;
};

const within = (page: string, p: string) => page === p || page.startsWith(`${p}/`);

const isLocked = (text: string) => frontOf(text).front.settings.locked === true;

export async function organise(args: OrganiseArgs, deps: OrganiseDeps): Promise<OrganiseAnswer> {
  const none: OrganiseAnswer = { path: args.path, repaired: 0, skipped: [], missing: [], locked: false };
  if (args.op === 'skipped') return none;
  if (args.op === 'folder') {
    const made = await deps.createFolder(args.folder, args.name);
    if (made.error) throw new AnswerError(made.error);
    return { ...none, path: made.path };
  }
  const pages = await deps.index();
  // Without the Space read, a lock could not be seen: nothing is done.
  if (!pages) throw new AnswerError('Bava could not read the Space to check for locked pages; nothing was changed.');
  if (pages.some((p) => within(p.path, args.path) && isLocked(p.text))) return { ...none, locked: true };

  if (args.op === 'trash') {
    const missing = pages
      .filter((p) => !within(p.path, args.path))
      .filter((p) => pageLinks(p.text).some((l) => {
        const reached = resolveLink(p.path, l.href);
        return reached !== null && within(reached.target, args.path);
      }))
      .map((p) => p.path);
    const error = await deps.trash(args.path);
    if (error) throw new AnswerError(error);
    return { ...none, missing };
  }

  const op = args.op === 'rename' ? { kind: 'rename' as const, path: args.path, name: args.name } : { kind: 'move' as const, path: args.path, folder: args.folder };
  const moved = await deps.relocate(op);
  if (moved.error) throw new AnswerError(moved.error);
  return { ...none, path: moved.path, repaired: moved.repaired, skipped: moved.unplaced };
}
