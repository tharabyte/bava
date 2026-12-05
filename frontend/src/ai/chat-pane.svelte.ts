/**
 * The AI pane's chat side: the chat shown, the message box, the Space's
 * chats, and what goes to Go and back. Go answers in `chat:event`, which the
 * window hands to `chat.event`.
 */
import { createChat, type Attachment, type ChatRecord, type ShownAttachment } from './chat.svelte';
import type { ChatInfo } from './chat-list';
import { createComposer } from './composer.svelte';
import { t } from '../i18n/t';

export type ChatDraft = { text: string; open: string; attach: Attachment[] };

/** Go's ChatService, as the pane needs it. */
export type ChatIO = {
  chats(space: string): Promise<ChatInfo[]>;
  open(space: string, id: string): Promise<{ records: ChatRecord[]; needsPicking: string[] }>;
  newId(): Promise<string>;
  /** Why it could not start, or ''. */
  send(space: string, id: string, draft: ChatDraft): Promise<string>;
  retry(space: string, id: string, draft: ChatDraft): Promise<string>;
  /** Carries on a reply paused at its step limit. */
  continue(space: string, id: string): Promise<string>;
  stop(id: string): Promise<void>;
  /** The system picker; null when cancelled. */
  pick(kind: string): Promise<Attachment | null>;
  /** Deletes a chat for good; why not, or ''. */
  delete(space: string, id: string): Promise<string>;
};

export type PaneView = 'chat' | 'list' | 'agent';

/** Go's reason a message could not start, in the user's words; anything else as Go said it. */
export function wordProblem(problem: string): string {
  if (problem.startsWith('pickAgain:')) return t('chat.problem.pickAgain').replace('{name}', problem.slice('pickAgain:'.length));
  const known = {
    notSetUp: 'chat.problem.notSetUp',
    noSpace: 'chat.problem.noSpace',
    noChatsFolder: 'chat.problem.noChatsFolder',
    busy: 'chat.problem.busy',
    notDeleted: 'chat.delete.failed',
    noConsent: 'ai.error.noConsent',
    noKey: 'ai.error.noKey',
  } as const;
  return problem in known ? t(known[problem as keyof typeof known]) : problem;
}

const pageName = (path: string) => path.replace(/^.*\//, '').replace(/\.md$/i, '');

export function createChatPane(io: ChatIO, deps: { space(): string | null; openPage(): string | null }) {
  const chat = createChat();
  const composer = createComposer();
  let view = $state<PaneView>('chat');
  let list = $state.raw<ChatInfo[]>([]);

  /** A reply waiting at its step limit ends when the user leaves it, giving its pages back. */
  async function leavePaused() {
    if (!chat.paused) return;
    const id = chat.id;
    chat.leftPaused();
    await io.stop(id);
  }

  async function ensure(): Promise<string> {
    if (!chat.id) chat.start(await io.newId());
    return chat.id;
  }

  return {
    chat,
    composer,
    get view() {
      return view;
    },
    set view(next: PaneView) {
      view = next;
    },
    get list() {
      return list;
    },
    /** The list as shown: the open chat busy while it answers or waits paused, as its menu says. */
    get listed(): ChatInfo[] {
      const open = chat.answering || chat.paused;
      return open ? list.map((c) => (c.id === chat.id ? { ...c, busy: true } : c)) : list;
    },
    async send() {
      const space = deps.space();
      if (!space || !composer.canSend(chat.answering)) return;
      const id = await ensure();
      const draft = composer.draft();
      chat.sent(draft);
      composer.sent();
      const problem = await io.send(space, id, { text: draft.text, open: deps.openPage() ?? '', attach: draft.attach });
      if (problem) chat.refused(wordProblem(problem));
    },
    async retry() {
      const space = deps.space();
      if (!space || !chat.id) return;
      chat.retrying();
      const problem = await io.retry(space, chat.id, { text: '', open: deps.openPage() ?? '', attach: [] });
      if (problem) chat.refused(wordProblem(problem));
    },
    async continue() {
      const space = deps.space();
      if (!space || !chat.id || !chat.paused) return;
      chat.continuing();
      const problem = await io.continue(space, chat.id);
      if (problem) chat.continueRefused(wordProblem(problem));
    },
    async stop() {
      if (chat.id) await io.stop(chat.id);
    },
    async showList() {
      const space = deps.space();
      list = space ? ((await io.chats(space)) ?? []) : [];
      view = 'list';
    },
    async openChat(id: string) {
      const space = deps.space();
      if (!space) return;
      await leavePaused();
      const opened = await io.open(space, id);
      chat.load(id, opened.records ?? [], opened.needsPicking ?? []);
      view = 'chat';
    },
    async newChat() {
      await leavePaused();
      chat.start(await io.newId());
      view = 'chat';
    },
    async attach(kind: 'folder' | 'file' | 'picture') {
      const picked = await io.pick(kind);
      if (picked) composer.attach(picked);
    },
    attachPage(path: string) {
      composer.attach({ kind: 'page', name: pageName(path), path });
    },
    /** A folder or file from an earlier run, picked again so it can be read. */
    async pickAgain(attachment: ShownAttachment) {
      const picked = await io.pick(attachment.kind);
      if (!picked?.path) return;
      if (picked.path === attachment.path) chat.picked(picked.path);
      else composer.attach(picked);
    },
    /**
     * Deletes a chat for good, once the window has asked. Answers why not, in
     * words, or ''. Deleting the open chat starts a new one.
     */
    async deleteChat(id: string): Promise<string> {
      const space = deps.space();
      if (!space) return '';
      const problem = await io.delete(space, id);
      if (problem) return problem === 'busy' ? t('chat.delete.busy') : wordProblem(problem);
      list = list.filter((c) => c.id !== id);
      if (chat.id === id) {
        chat.start(await io.newId());
        view = 'chat';
      }
      return '';
    },
    /** Another Space opened: its chats, starting with a new one, named when first sent. */
    async spaceChanged() {
      await leavePaused();
      list = [];
      chat.start('');
      view = view === 'agent' ? 'agent' : 'chat';
    },
  };
}

export type ChatPane = ReturnType<typeof createChatPane>;
