import { describe, expect, it, vi } from 'vitest';
import { createChatPane, wordProblem, type ChatIO } from './chat-pane.svelte';

function io(over: Partial<ChatIO> = {}): ChatIO {
  let n = 0;
  return {
    chats: vi.fn(async () => [{ id: 'old', name: 'Old', page: '', at: '2026-11-29T10:00:00Z' }]),
    open: vi.fn(async () => ({ records: [{ v: 1, kind: 'user', at: 't', text: 'Old', attach: [{ kind: 'folder' as const, name: 'src', path: '/src' }] }], needsPicking: ['/src'] })),
    newId: vi.fn(async () => `new-${++n}`),
    send: vi.fn(async () => ''),
    retry: vi.fn(async () => ''),
    continue: vi.fn(async () => ''),
    stop: vi.fn(async () => {}),
    pick: vi.fn(async (kind: string) => ({ kind: kind as 'folder', name: 'src', path: '/src' })),
    delete: vi.fn(async () => ''),
    ...over,
  };
}

const deps = (open: string | null = 'Notes.md') => ({ space: () => '/S', openPage: () => open });

describe('the chat pane', () => {
  it('sends the words, the open page and the chips, and empties the box', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'How often?';
    pane.composer.attach({ kind: 'file', name: 'a.txt', path: '/a.txt' });
    await pane.send();
    expect(fake.send).toHaveBeenCalledWith('/S', 'new-1', { text: 'How often?', open: 'Notes.md', attach: [{ kind: 'file', name: 'a.txt', path: '/a.txt' }] });
    expect(pane.composer.text).toBe('');
    expect(pane.chat.items[0]).toMatchObject({ kind: 'user', text: 'How often?' });
    expect(pane.chat.answering).toBe(true);
  });

  it('a message Go refused shows why, in words', async () => {
    const pane = createChatPane(io({ send: vi.fn(async () => 'pickAgain:orders-service') }), deps());
    pane.composer.text = 'Hi';
    await pane.send();
    expect(pane.chat.items.at(-1)).toMatchObject({ kind: 'error', retry: false, text: 'Pick orders-service again: bava can read it only after you choose it.' });
    expect(wordProblem('notSetUp')).toBe('No model is set up to answer. Set one up in AI settings, or choose one under the message box.');
    expect(wordProblem('dial tcp: refused')).toBe('dial tcp: refused');
    // A picture that cannot go with the message, by name.
    expect(wordProblem('tooLarge:map.png')).toBe('map.png is over 10 MB, too large to send. Attach a smaller picture.');
    expect(wordProblem('unreadable:map.png')).toBe('map.png cannot be read. It may have moved or been deleted.');
    expect(wordProblem('keysAway')).toBe('This computer’s password safe did not answer, so bava cannot get to the key. Try again in a moment.');
    expect(wordProblem('keysLocked')).toBe('This computer’s password safe is locked, so bava cannot get to the key. Try again, and unlock it when your computer asks.');
    expect(pane.chat.answering).toBe(false);
  });

  it('nothing is sent without words', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    await pane.send();
    expect(fake.send).not.toHaveBeenCalled();
  });

  it('the chat list and an old chat', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    await pane.showList();
    expect(pane.view).toBe('list');
    expect(pane.list.map((c) => c.id)).toEqual(['old']);
    await pane.openChat('old');
    expect(pane.view).toBe('chat');
    expect(pane.chat.id).toBe('old');
    const user = pane.chat.items[0];
    expect(user.kind === 'user' && user.attach[0].needsPick).toBe(true);
  });

  it('picking again makes an old folder readable', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    await pane.openChat('old');
    await pane.pickAgain({ kind: 'folder', name: 'src', path: '/src', needsPick: true });
    expect(fake.pick).toHaveBeenCalledWith('folder');
    const user = pane.chat.items[0];
    expect(user.kind === 'user' && user.attach[0].needsPick).toBe(false);
  });

  it('New chat starts empty', async () => {
    const pane = createChatPane(io(), deps());
    await pane.openChat('old');
    await pane.newChat();
    expect(pane.chat.items).toEqual([]);
    expect(pane.chat.id).toBe('new-1');
  });

  it('attaching from the menu adds a chip; cancelling adds none', async () => {
    const pane = createChatPane(io({ pick: vi.fn(async () => null) }), deps());
    await pane.attach('folder');
    expect(pane.composer.chips).toEqual([]);
    pane.attachPage('Designs/Payments.md');
    expect(pane.composer.chips).toEqual([{ kind: 'page', name: 'Payments', path: 'Designs/Payments.md' }]);
  });

  it('Retry sends the last message again', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Hi';
    await pane.send();
    pane.chat.event({ chat: 'new-1', kind: 'done', done: { sent: 0, received: 0, prompt: 0, stopped: false, stepLimit: false, failed: 'nothing answered' } });
    await pane.retry();
    expect(fake.retry).toHaveBeenCalledWith('/S', 'new-1', { text: '', open: 'Notes.md', attach: [] });
    expect(pane.chat.items.some((i) => i.kind === 'error')).toBe(false);
  });

  it('Continue carries on a paused reply', async () => {
    const fake = io({ continue: vi.fn(async () => '') });
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Tidy';
    await pane.send();
    pane.chat.event({ chat: 'new-1', kind: 'done', done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: true, paused: true } });
    await pane.continue();
    expect(fake.continue).toHaveBeenCalledWith('/S', 'new-1');
    expect(pane.chat.answering).toBe(true);
  });

  async function pausedPane(fake: ChatIO) {
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Tidy';
    await pane.send();
    pane.chat.event({ chat: 'new-1', kind: 'done', done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: true, paused: true } });
    return pane;
  }

  it('leaving a paused reply ends it: another chat, a new chat, another Space', async () => {
    for (const leave of ['openChat', 'newChat', 'spaceChanged'] as const) {
      const fake = io();
      const pane = await pausedPane(fake);
      await (leave === 'openChat' ? pane.openChat('old') : pane[leave]());
      expect(fake.stop).toHaveBeenCalledWith('new-1');
      expect(pane.chat.paused).toBe(false);
    }
  });

  it('a refused Continue keeps the reply paused', async () => {
    const pane = await pausedPane(io({ continue: vi.fn(async () => 'busy') }));
    await pane.continue();
    expect(pane.chat.paused).toBe(true);
    expect(pane.chat.items.slice(-2).map((i) => i.kind)).toEqual(['error', 'continue']);
  });

  it('Stop asks Go to end the reply', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Hi';
    await pane.send();
    await pane.stop();
    expect(fake.stop).toHaveBeenCalledWith('new-1');
  });

  it('another Space starts a new chat', async () => {
    let space = '/S';
    const pane = createChatPane(io(), { space: () => space, openPage: () => null });
    await pane.openChat('old');
    space = '/T';
    await pane.spaceChanged();
    expect(pane.chat.items).toEqual([]);
    expect(pane.view).toBe('chat');
  });
});

describe('deleting a chat', () => {
  it('deletes a chat from the list', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    await pane.showList();
    expect(await pane.deleteChat('old')).toBe('');
    expect(fake.delete).toHaveBeenCalledWith('/S', 'old');
    expect(pane.list).toEqual([]);
  });

  it('deleting the open chat starts a new one', async () => {
    const pane = createChatPane(io(), deps());
    await pane.openChat('old');
    await pane.deleteChat('old');
    expect(pane.chat.id).toBe('new-1');
    expect(pane.chat.items).toEqual([]);
    expect(pane.view).toBe('chat');
  });

  it('a busy chat is kept, and says why', async () => {
    const pane = createChatPane(io({ delete: vi.fn(async () => 'busy') }), deps());
    await pane.showList();
    expect(await pane.deleteChat('old')).toBe('Stop the reply first. Its pages are given back when it stops.');
    expect(pane.list.map((c) => c.id)).toEqual(['old']);
  });

  // The list and the menu agree: the open chat cannot be deleted while it answers or waits paused.
  it('the open chat is busy in the list while it answers', async () => {
    const pane = createChatPane(io(), deps());
    await pane.showList();
    await pane.openChat('old');
    expect(pane.listed.find((c) => c.id === 'old')?.busy).toBeFalsy();
    pane.composer.text = 'Again';
    await pane.send();
    expect(pane.listed.find((c) => c.id === 'old')?.busy).toBe(true);
  });

  it('a chat that could not be deleted says so in words', async () => {
    const pane = createChatPane(io({ delete: vi.fn(async () => 'notDeleted') }), deps());
    expect(await pane.deleteChat('old')).toBe('The chat could not be deleted. Help ▸ Copy Diagnostics has the details.');
  });
});


// Opening another chat while a reply ran dropped the reply's state: it ran
// on with no Stop, a paid model still costing.
describe('switching chats while a reply runs', () => {
  const text = (chat: string, words: string) => ({ chat, kind: 'text' as const, text: words });
  const done = (chat: string) => ({ chat, kind: 'done' as const, done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: false } });

  it('keeps it running, live, to come back to', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Write it';
    await pane.send();
    const replying = pane.chat.id;
    pane.event(text(replying, 'First '));
    await pane.openChat('old');
    // Its words keep arriving while another chat is shown.
    pane.event(text(replying, 'second.'));
    expect(pane.chat.id).toBe('old');
    expect(pane.isReplying(replying)).toBe(true);
    fake.chats = vi.fn(async () => [{ id: replying, name: 'Write it', page: '', at: 't' }]);
    await pane.showList();
    expect(pane.listed[0].busy).toBe(true);
    await pane.openChat(replying);
    expect(fake.open).toHaveBeenCalledTimes(1);
    expect(pane.chat.answering).toBe(true);
    expect(pane.chat.items.find((i) => i.kind === 'reply')).toMatchObject({ text: 'First second.' });
    await pane.stop();
    expect(fake.stop).toHaveBeenCalledWith(replying);
  });

  it('forgets it once it ends, so reopening reads its file', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Write it';
    await pane.send();
    const replying = pane.chat.id;
    await pane.openChat('old');
    pane.event(done(replying));
    expect(pane.isReplying(replying)).toBe(false);
    await pane.openChat(replying);
    expect(fake.open).toHaveBeenCalledTimes(2);
  });

  // Another chat opened while Go was still answering the send: the refusal
  // landed on the chat shown, and the one sent from stayed replying for good.
  it('a refusal arriving after another chat opened lands on its own chat', async () => {
    let refuse: (problem: string) => void = () => {};
    const fake = io({ send: vi.fn(() => new Promise<string>((done) => (refuse = done))) });
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Write it';
    const sending = pane.send();
    await vi.waitFor(() => expect(fake.send).toHaveBeenCalled());
    const sentFrom = pane.chat.id;
    await pane.openChat('old');
    refuse('notSetUp');
    await sending;
    expect(pane.chat.items.some((i) => i.kind === 'error')).toBe(false);
    expect(pane.isReplying(sentFrom)).toBe(false);
  });

  // Its own row clicked in the list while it replies: it stays live, with Stop.
  it('opening the chat already shown keeps its reply', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Write it';
    await pane.send();
    const replying = pane.chat.id;
    await pane.showList();
    await pane.openChat(replying);
    expect(fake.open).not.toHaveBeenCalled();
    expect(pane.chat.answering).toBe(true);
    expect(pane.isReplying(replying)).toBe(true);
  });

  it('Retry on an old error card does nothing while that chat replies', async () => {
    const fake = io();
    const pane = createChatPane(fake, deps());
    pane.composer.text = 'Write it';
    await pane.send();
    await pane.retry();
    expect(fake.retry).not.toHaveBeenCalled();
  });
});
