/**
 * The chat open in the AI pane, as Go tells it: the lines of an old chat
 * (`ChatService.Open`), then each reply's words, steps, notes and end as
 * `chat:event` arrives. A reply's summary is kept here, from the changes the
 * window applied for it, and shown when the reply ends.
 */
import { t } from '../i18n/t';
import { messages, type MessageKey } from '../i18n/messages';
import { linesOf, type Step, type StepLine } from './agent-status.svelte';
import type { Report } from './page-edits';
import { createSummary, type Summary } from './summary.svelte';

export type Attachment = { kind: 'page' | 'selection' | 'folder' | 'file' | 'picture'; name: string; path?: string; text?: string };

export type Done = {
  sent: number;
  received: number;
  prompt: number;
  stopped: boolean;
  stepLimit: boolean;
  failed?: string;
  released?: string[];
  model?: string;
  code?: string;
};

export type ChatEvent = {
  chat: string;
  kind: 'text' | 'step' | 'note' | 'error' | 'done';
  text?: string;
  step?: Step;
  note?: string;
  args?: string[];
  done?: Done;
};

/** One line of a chat's file, as Go reads it. */
export type ChatRecord = {
  v: number;
  kind: string;
  at: string;
  text?: string;
  page?: string;
  attach?: Attachment[];
  step?: Step;
  note?: string;
  args?: string[];
  done?: Done;
  upto?: number;
};

export type ShownAttachment = Attachment & { needsPick: boolean };

export type ChatItem =
  | { kind: 'user'; text: string; attach: ShownAttachment[] }
  | { kind: 'reply'; text: string; streaming: boolean }
  | { kind: 'steps'; steps: Step[]; lines: StepLine[] }
  | { kind: 'note'; note: string; args: string[] }
  | { kind: 'error'; text: string; retry: boolean }
  | { kind: 'tokens'; sent: number; received: number; model: string }
  | { kind: 'summary'; summary: Summary };

/** A reply that failed, in the user's words: what to do for a known code, and the cause as the service gave it. */
export function failureText(code: string, cause: string): string {
  const key = `ai.error.${code}`;
  if (code && Object.hasOwn(messages, key)) return `${t(key as MessageKey)} (${cause})`;
  return t('chat.error.unreachable').replace('{cause}', cause);
}

const onDisk = (a: Attachment) => a.kind === 'folder' || a.kind === 'file' || a.kind === 'picture';

export function createChat() {
  let id = $state('');
  let items = $state.raw<ChatItem[]>([]);
  let answering = $state(false);
  let needsPicking: string[] = [];
  const summary = createSummary();

  const push = (item: ChatItem) => (items = [...items, item]);
  const last = () => items.at(-1);

  const shown = (attach: Attachment[] = []): ShownAttachment[] =>
    attach.map((a) => ({ ...a, needsPick: onDisk(a) && a.path !== undefined && needsPicking.includes(a.path) }));

  const upsertStep = (step: Step) => {
    const end = last();
    if (end?.kind === 'steps') {
      const at = end.steps.findIndex((s) => s.id === step.id);
      const steps = at < 0 ? [...end.steps, step] : end.steps.map((s, i) => (i === at ? step : s));
      items = [...items.slice(0, -1), { kind: 'steps', steps, lines: linesOf(steps) }];
    } else push({ kind: 'steps', steps: [step], lines: linesOf([step]) });
    if (step.tool === 'create_page' && step.state === 'done') summary.created(step.subject);
  };

  const ended = (done: Done, live: boolean) => {
    items = items.map((i) => (i.kind === 'reply' && i.streaming ? { ...i, streaming: false } : i));
    if (done.failed) {
      push({ kind: 'error', text: failureText(done.code ?? '', done.failed), retry: true });
    } else {
      if (done.stopped) push({ kind: 'note', note: 'stopped', args: [] });
      if (done.stepLimit) push({ kind: 'note', note: 'stepLimit', args: [] });
      if (live) {
        const record = summary.end();
        if (record) push({ kind: 'summary', summary: record });
      }
      if (done.sent > 0 || done.received > 0) push({ kind: 'tokens', sent: done.sent, received: done.received, model: done.model ?? '' });
    }
  };

  return {
    get id() {
      return id;
    },
    get items() {
      return items;
    },
    /** Whether a reply is arriving now. */
    get answering() {
      return answering;
    },
    /** A new, empty chat. */
    start(chat: string) {
      id = chat;
      items = [];
      answering = false;
      needsPicking = [];
      summary.end();
    },
    /** An old chat, from its file; `picking` is what must be picked again. */
    load(chat: string, records: ChatRecord[], picking: string[]) {
      this.start(chat);
      needsPicking = [...picking];
      for (const r of records) {
        switch (r.kind) {
          case 'user':
            push({ kind: 'user', text: r.text ?? '', attach: shown(r.attach) });
            break;
          case 'step':
            if (r.step) upsertStep(r.step);
            break;
          case 'note':
            push({ kind: 'note', note: r.note ?? '', args: r.args ?? [] });
            break;
          case 'reply':
            if (r.text) push({ kind: 'reply', text: r.text, streaming: false });
            if (r.done) ended(r.done, false);
            break;
        }
      }
    },
    /** The user's message, shown at once. */
    sent(message: { text: string; attach: Attachment[] }) {
      push({ kind: 'user', text: message.text, attach: shown(message.attach) });
      answering = true;
    },
    /** Sending again after an error: the error goes, the reply comes. */
    retrying() {
      items = items.filter((i) => i.kind !== 'error');
      answering = true;
    },
    /** A message that could not be sent. */
    refused(problem: string) {
      push({ kind: 'error', text: problem, retry: false });
      answering = false;
    },
    event(e: ChatEvent) {
      if (e.chat !== id) return;
      switch (e.kind) {
        case 'text': {
          const end = last();
          if (end?.kind === 'reply' && end.streaming) items = [...items.slice(0, -1), { ...end, text: end.text + (e.text ?? '') }];
          else push({ kind: 'reply', text: e.text ?? '', streaming: true });
          break;
        }
        case 'step':
          if (e.step) upsertStep(e.step);
          break;
        case 'note':
          push({ kind: 'note', note: e.note ?? '', args: e.args ?? [] });
          break;
        case 'error':
          push({ kind: 'error', text: e.text ?? '', retry: true });
          answering = false;
          break;
        case 'done':
          if (e.done) ended(e.done, true);
          answering = false;
          break;
      }
    },
    /** A change the window applied for this chat's reply. */
    changed(path: string, report: Report) {
      summary.record(path, report);
    },
    /** A folder or file picked again: it can be read now. */
    picked(path: string) {
      needsPicking = needsPicking.filter((p) => p !== path);
      items = items.map((i) => (i.kind === 'user' ? { ...i, attach: i.attach.map((a) => (a.path === path ? { ...a, needsPick: false } : a)) } : i));
    },
  };
}

export type Chat = ReturnType<typeof createChat>;
