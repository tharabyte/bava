/**
 * The AI pane's chat side: the chat shown, the message box, the Space's
 * chats, and what goes to Go and back. Go answers in `chat:event`, which the
 * window hands to `event`, for the chat it names.
 */
import { createChat, type Attachment, type Chat, type ChatEvent, type ChatRecord, type ShownAttachment } from './chat.svelte';
import type { ChatInfo } from './chat-list';
import { createComposer } from './composer.svelte';
import { t } from '../i18n/t';
import { SvelteMap } from 'svelte/reactivity';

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
  // A code naming what it is about: `code:name`.
  const named = { pickAgain: 'chat.problem.pickAgain', tooLarge: 'chat.problem.tooLarge', unreadable: 'chat.problem.unreadable' } as const;
  const colon = problem.indexOf(':');
  const code = problem.slice(0, colon);
  if (colon > 0 && code in named) return t(named[code as keyof typeof named]).replace('{name}', problem.slice(colon + 1));
  const known = {
    notSetUp: 'chat.problem.notSetUp',
    noSpace: 'chat.problem.noSpace',
    noChatsFolder: 'chat.problem.noChatsFolder',
    busy: 'chat.problem.busy',
    notDeleted: 'chat.delete.failed',
    noConsent: 'ai.error.noConsent',
    noKey: 'ai.error.noKey',
    keysLocked: 'ai.error.keysLocked',
    keysAway: 'ai.error.keysAway',
  } as const;
  return problem in known ? t(known[problem as keyof typeof known]) : problem;
}

const pageName = (path: string) => path.replace(/^.*\//, '').replace(/\.md$/i, '');

export function createChatPane(io: ChatIO, deps: { space(): string | null; openPage(): string | null }) {
  // The chat shown. A reply keeps running when another chat is opened: its
  // chat stays in `live`, hearing its events, until the reply ends.
  let chat = $state.raw<Chat>(createChat());
  const live = new SvelteMap<string, Chat>();
  const composer = createComposer();

  /** The chat shown is left for `next`; one still replying is kept live. */
  function show(next: Chat) {
    if (chat !== next && chat.id && (chat.answering || chat.paused)) live.set(chat.id, chat);
    live.delete(next.id);
    chat = next;
  }

  const forChat = (id: string): Chat | undefined => (chat.id === id ? chat : live.get(id));

  /** A chat out of view whose reply Go refused, or which ended, is no longer kept. */
  function settle(c: Chat) {
    if (c !== chat && !c.answering && !c.paused) live.delete(c.id);
  }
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
    get chat() {
      return chat;
    },
    composer,
    /** Go's `chat:event`, for whichever chat it is: the one shown or one replying out of view. */
    event(e: ChatEvent) {
      const to = forChat(e.chat);
      to?.event(e);
      if (to && to !== chat && !to.answering && !to.paused) live.delete(e.chat);
    },
    /** The chat holding `id`'s state, shown or replying out of view. */
    forChat,
    /** Whether `id`'s reply runs, or waits paused, out of view or shown. */
    isReplying(id: string): boolean {
      const found = forChat(id);
      return Boolean(found && (found.answering || found.paused));
    },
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
      return list.map((c) => (this.isReplying(c.id) ? { ...c, busy: true } : c));
    },
    async send() {
      const space = deps.space();
      if (!space || !composer.canSend(chat.answering)) return;
      const id = await ensure();
      // Go answers this chat, whichever is shown by then.
      const c = chat;
      const draft = composer.draft();
      c.sent(draft);
      composer.sent();
      const problem = await io.send(space, id, { text: draft.text, open: deps.openPage() ?? '', attach: draft.attach });
      if (problem) c.refused(wordProblem(problem));
      settle(c);
    },
    async retry() {
      const space = deps.space();
      // A reply running in this chat is not broken: nothing to retry.
      if (!space || !chat.id || chat.answering) return;
      const c = chat;
      c.retrying();
      const problem = await io.retry(space, c.id, { text: '', open: deps.openPage() ?? '', attach: [] });
      if (problem) c.refused(wordProblem(problem));
      settle(c);
    },
    async continue() {
      const space = deps.space();
      if (!space || !chat.id || !chat.paused) return;
      const c = chat;
      c.continuing();
      const problem = await io.continue(space, c.id);
      if (problem) c.continueRefused(wordProblem(problem));
      settle(c);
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
      // The chat already shown, replying or not, stays as it is.
      if (id === chat.id) {
        view = 'chat';
        return;
      }
      await leavePaused();
      const kept = live.get(id);
      if (kept) {
        show(kept);
        view = 'chat';
        return;
      }
      const opened = await io.open(space, id);
      const next = createChat();
      next.load(id, opened.records ?? [], opened.needsPicking ?? []);
      show(next);
      view = 'chat';
    },
    async newChat() {
      await leavePaused();
      const next = createChat();
      next.start(await io.newId());
      show(next);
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
      const next = createChat();
      next.start('');
      show(next);
      view = view === 'agent' ? 'agent' : 'chat';
    },
  };
}

export type ChatPane = ReturnType<typeof createChatPane>;
