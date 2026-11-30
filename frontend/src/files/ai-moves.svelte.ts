/**
 * The AI's renames and moves in the open Space, newest last, for ⌘Z in the
 * Files tree: each is taken back through the tree's own rename or move,
 * links repaired back. Kept in memory until Bava quits or another Space
 * opens. The user's own renames and moves are not on it, and one that
 * touches what the AI moved takes that off it: ⌘Z never moves the user's
 * work.
 */
import type { Relocated } from '../ai/organise';

export type AiMove = { kind: 'rename' | 'move'; from: string; to: string };

type Relocate = (op: { kind: 'rename' | 'move'; path: string; name?: string; folder?: string }) => Promise<Relocated>;

const base = (p: string) => p.replace(/^.*\//, '');
const parent = (p: string) => (p.includes('/') ? p.replace(/\/[^/]*$/, '') : '');
const within = (p: string, root: string) => p === root || p.startsWith(`${root}/`);

export function createAiMoves() {
  let moves = $state.raw<AiMove[]>([]);
  return {
    get size() {
      return moves.length;
    },
    push(move: AiMove) {
      moves = [...moves, move];
    },
    /** The user renamed, moved or trashed `path`: AI moves it touches leave the list. */
    userTouched(path: string) {
      moves = moves.filter((m) => !within(m.to, path) && !within(path, m.to));
    },
    /** Another Space: nothing from the last one can be taken back here. */
    clear() {
      moves = [];
    },
    /**
     * Takes back the newest: '' when done, the Space's words when it could
     * not be (it leaves the list, so older ones stay reachable), null when
     * there was nothing to take back.
     */
    async undo(relocate: Relocate): Promise<string | null> {
      const last = moves.at(-1);
      if (!last) return null;
      // Off the list first: a move pushed meanwhile stays on it.
      moves = moves.filter((m) => m !== last);
      const back =
        last.kind === 'rename'
          ? { kind: 'rename' as const, path: last.to, name: base(last.from).replace(/\.md$/i, '') }
          : { kind: 'move' as const, path: last.to, folder: parent(last.from) };
      const done = await relocate(back);
      return done.error;
    },
  };
}

export type AiMoves = ReturnType<typeof createAiMoves>;
