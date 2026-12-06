/**
 * The AI pane's message box: what is typed, what goes with it, and the
 * selection on the page or canvas as a chip, which ✕ leaves out until the
 * selection changes.
 */
import { t } from '../i18n/t';
import type { Attachment } from './chat.svelte';
import { composing } from '../shell/keys';

export type Selection = { shapes: number; text: string };

export type SelectionChip = { kind: 'shapes' | 'text'; label: string };

/** How much of selected text names its chip, before an ellipsis. */
const SELECTION_WORDS = 40;

export function selectionChip(selection: Selection): SelectionChip | null {
  if (selection.shapes > 0) {
    return { kind: 'shapes', label: selection.shapes === 1 ? t('chat.chip.shape') : t('chat.chip.shapes').replace('{count}', String(selection.shapes)) };
  }
  const text = selection.text.trim().replace(/\s+/g, ' ');
  if (!text) return null;
  const cut = text.length > SELECTION_WORDS ? `${text.slice(0, SELECTION_WORDS).trimEnd()}…` : text;
  return { kind: 'text', label: `“${cut}”` };
}

/** Enter sends; Shift+Enter, or Enter while composing a character, does not. */
export function keyAction(event: { key: string; shiftKey: boolean; isComposing: boolean; keyCode?: number }): 'send' | null {
  return event.key === 'Enter' && !event.shiftKey && !composing(event) ? 'send' : null;
}

/** Chips that fit `room` places: past it, the last place reads "+N more". */
export function foldChips<T>(chips: T[], room: number): { shown: T[]; more: number } {
  if (chips.length <= room) return { shown: chips, more: 0 };
  const shown = chips.slice(0, Math.max(0, room - 1));
  return { shown, more: chips.length - shown.length };
}

const same = (a: Attachment, b: Attachment) => a.kind === b.kind && (a.path ?? a.name) === (b.path ?? b.name);

export function createComposer() {
  let text = $state('');
  let chips = $state.raw<Attachment[]>([]);
  let selection = $state.raw<SelectionChip | null>(null);
  let dropped = $state(false);

  return {
    get text() {
      return text;
    },
    set text(next: string) {
      text = next;
    },
    get chips() {
      return chips;
    },
    /** The selection's chip, unless ✕ left it out. */
    get selection(): SelectionChip | null {
      return dropped ? null : selection;
    },
    /** The page or canvas selection now; a new one is attached again. */
    select(next: Selection) {
      const chip = selectionChip(next);
      if (chip?.label !== selection?.label) dropped = false;
      selection = chip;
    },
    dropSelection() {
      dropped = true;
    },
    attach(a: Attachment) {
      if (!chips.some((c) => same(c, a))) chips = [...chips, a];
    },
    remove(index: number) {
      chips = chips.filter((_, i) => i !== index);
    },
    canSend(answering: boolean): boolean {
      return !answering && text.trim() !== '';
    },
    /** The message as it goes: words, chips, and the selection. */
    draft(): { text: string; attach: Attachment[] } {
      const attach = [...chips];
      const chip = dropped ? null : selection;
      if (chip) attach.push({ kind: 'selection', name: chip.label });
      return { text: text.trim(), attach };
    },
    /** Sent: the box is one line again. */
    sent() {
      text = '';
      chips = [];
    },
  };
}

export type Composer = ReturnType<typeof createComposer>;
