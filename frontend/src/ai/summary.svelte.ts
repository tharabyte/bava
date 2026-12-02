/**
 * The record of a round of the AI's changes, shown in the AI pane when it
 * ends: pages and folders created, pages changed, renamed, moved and moved
 * to Trash, what was skipped and why, and other pages a move left with a
 * link it could not repair. Everything in it is already done; taking
 * something back is ⌘Z on the page, ⌘Z in the Files tree for a rename or
 * move, or the Trash. Why a change was refused is shown as bava told the
 * AI, in English, as the step lines are.
 */
import { t } from '../i18n/t';
import type { OrganiseAnswer, OrganiseArgs } from './organise';
import type { Report } from './page-edits';

export type SummaryRow = { name: string; what: string };
export type Summary = {
  created: SummaryRow[];
  changed: SummaryRow[];
  skipped: SummaryRow[];
  renamed: SummaryRow[];
  moved: SummaryRow[];
  trashed: SummaryRow[];
  other: SummaryRow[];
};

const nameOf = (path: string) => path.replace(/^.*\//, '').replace(/\.md$/i, '');

const repairedText = (n: number) => (n === 0 ? '' : n === 1 ? t('agent.summary.oneLink') : t('agent.summary.links').replace('{count}', String(n)));

const fromTo = (from: string, to: string) => t('agent.summary.fromTo').replace('{from}', from).replace('{to}', to);

export function createSummary() {
  let shown = $state.raw<Summary | null>(null);
  let held = false;
  let created: SummaryRow[] = [];
  let changes: Record<string, number> = {};
  let skipped: SummaryRow[] = [];
  let renamed: SummaryRow[] = [];
  let moved: SummaryRow[] = [];
  let trashed: SummaryRow[] = [];
  let other: SummaryRow[] = [];

  const reset = () => {
    created = [];
    changes = {};
    skipped = [];
    renamed = [];
    moved = [];
    trashed = [];
    other = [];
  };

  /** The round's record, or null when it did nothing; the round starts afresh. */
  const close = (): Summary | null => {
    const record: Summary = {
      created,
      changed: Object.entries(changes).map(([path, n]) => ({
        name: nameOf(path),
        what: n === 1 ? t('agent.summary.oneChange') : t('agent.summary.changes').replace('{count}', String(n)),
      })),
      skipped,
      renamed,
      moved,
      trashed,
      other,
    };
    reset();
    return Object.values(record).some((rows) => rows.length > 0) ? record : null;
  };

  return {
    /** The last round's record, until the next one ends or it is cleared. */
    get shown(): Summary | null {
      return shown;
    },
    /** The pages held now: the round ends when the last claim does. */
    claims(pages: string[]): void {
      if (pages.length > 0) {
        held = true;
        return;
      }
      if (!held) return;
      held = false;
      const record = close();
      if (record) shown = record;
    },
    created(name: string): void {
      created.push({ name, what: t('agent.summary.newPage') });
    },
    record(path: string, report: Report): void {
      if (report.applied.length > 0) changes[path] = (changes[path] ?? 0) + report.applied.length;
      for (const why of report.refused) skipped.push({ name: nameOf(path), what: why });
    },
    /** A folder made, or a page or folder renamed, moved or moved to Trash. */
    organised(args: OrganiseArgs, answer: OrganiseAnswer): void {
      if (answer.locked) {
        skipped.push({ name: nameOf(args.path), what: t('agent.summary.locked') });
        return;
      }
      const name = nameOf(args.path);
      switch (args.op) {
        case 'skipped':
          skipped.push({ name, what: args.name === 'stopped' ? t('agent.summary.stopped') : t('agent.summary.held') });
          return;
        case 'folder':
          created.push({ name: nameOf(answer.path), what: t('agent.summary.folder') });
          return;
        case 'rename':
          renamed.push({ name: fromTo(name, nameOf(answer.path)), what: repairedText(answer.repaired) });
          break;
        case 'move':
          moved.push({ name: fromTo(name, args.folder ? nameOf(args.folder) : t('agent.summary.top')), what: repairedText(answer.repaired) });
          break;
        case 'trash':
          trashed.push({ name, what: t('agent.summary.restorable') });
          break;
      }
      for (const page of answer.missing) other.push({ name: nameOf(page), what: t('agent.summary.missing').replace('{name}', name) });
      for (const page of answer.skipped) other.push({ name: nameOf(page), what: t('agent.summary.notRepaired').replace('{name}', name) });
    },
    clear(): void {
      shown = null;
    },
    /** Ends the round now, as a reply's end does: its record, or null when it changed nothing. */
    end(): Summary | null {
      held = false;
      const record = close();
      if (record) shown = record;
      return record;
    },
  };
}

export type RoundSummary = ReturnType<typeof createSummary>;
