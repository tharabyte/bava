import { describe, expect, it } from 'vitest';
import { createChat, failureText, type ChatEvent, type ChatRecord } from './chat.svelte';

const ev = (e: Partial<ChatEvent> & { kind: ChatEvent['kind'] }): ChatEvent => ({ chat: 'c1', ...e });

describe('a chat in the pane', () => {
  it('pieces append to the reply', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'How often?', attach: [] });
    chat.event(ev({ kind: 'text', text: 'Payments ' }));
    chat.event(ev({ kind: 'text', text: 'are weekly.' }));
    const reply = chat.items.at(-1);
    expect(reply).toMatchObject({ kind: 'reply', text: 'Payments are weekly.', streaming: true });
    expect(chat.answering).toBe(true);
    chat.event(ev({ kind: 'done', done: { sent: 120, received: 9, prompt: 120, stopped: false, stepLimit: false } }));
    expect(chat.items.find((i) => i.kind === 'reply')).toMatchObject({ streaming: false });
    expect(chat.items.at(-1)).toMatchObject({ kind: 'tokens', sent: 120, received: 9 });
    expect(chat.answering).toBe(false);
  });

  it('ignores another chat’s events', () => {
    const chat = createChat();
    chat.start('c1');
    chat.event({ chat: 'c2', kind: 'text', text: 'not mine' });
    expect(chat.items).toEqual([]);
  });

  it('steps fold into one line', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Read them', attach: [] });
    for (const id of ['a', 'b', 'c']) {
      chat.event(ev({ kind: 'step', step: { id, tool: 'read_page', state: 'running', subject: id } }));
      chat.event(ev({ kind: 'step', step: { id, tool: 'read_page', state: 'done', subject: id } }));
    }
    const steps = chat.items.filter((i) => i.kind === 'steps');
    expect(steps).toHaveLength(1);
    const lines = steps[0].kind === 'steps' ? steps[0].lines : [];
    expect(lines).toHaveLength(1);
    expect(lines[0].kind).toBe('run');
  });

  it('text after steps starts a new piece of the reply', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Go', attach: [] });
    chat.event(ev({ kind: 'text', text: 'Reading.' }));
    chat.event(ev({ kind: 'step', step: { id: 'a', tool: 'read_page', state: 'done', subject: 'A' } }));
    chat.event(ev({ kind: 'text', text: 'Done.' }));
    expect(chat.items.map((i) => i.kind)).toEqual(['user', 'reply', 'steps', 'reply']);
  });

  it('stopped and step-limit notes', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Go', attach: [] });
    chat.event(ev({ kind: 'done', done: { sent: 1, received: 1, prompt: 1, stopped: true, stepLimit: false } }));
    expect(chat.items.some((i) => i.kind === 'note' && i.note === 'stopped')).toBe(true);
    chat.sent({ text: 'Again', attach: [] });
    chat.event(ev({ kind: 'done', done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: true } }));
    expect(chat.items.some((i) => i.kind === 'note' && i.note === 'stepLimit')).toBe(true);
    chat.event(ev({ kind: 'note', note: 'pictureLeftOut', args: ['whiteboard.png', 'qwen3:8b'] }));
    expect(chat.items.at(-1)).toMatchObject({ kind: 'note', note: 'pictureLeftOut', args: ['whiteboard.png', 'qwen3:8b'] });
  });

  it('the step limit offers Continue; the summary waits for the reply\u2019s end', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Tidy', attach: [] });
    chat.changed('Notes.md', { applied: ['b1'], refused: [] });
    chat.event(ev({ kind: 'done', done: { sent: 5, received: 1, prompt: 5, stopped: false, stepLimit: true, paused: true } }));
    expect(chat.paused).toBe(true);
    expect(chat.items.at(-1)).toMatchObject({ kind: 'continue' });
    expect(chat.items.some((i) => i.kind === 'summary' || i.kind === 'tokens')).toBe(false);
    chat.continuing();
    expect(chat.paused).toBe(false);
    expect(chat.answering).toBe(true);
    expect(chat.items.some((i) => i.kind === 'continue')).toBe(false);
    chat.event(ev({ kind: 'done', done: { sent: 3, received: 2, prompt: 3, stopped: false, stepLimit: false, released: ['Notes.md'] } }));
    expect(chat.items.some((i) => i.kind === 'summary')).toBe(true);
    expect(chat.items.at(-1)).toMatchObject({ kind: 'tokens', sent: 8, received: 3 });
  });

  it('Stop on a paused reply ends it, with its summary', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Tidy', attach: [] });
    chat.changed('Notes.md', { applied: ['b1'], refused: [] });
    chat.event(ev({ kind: 'done', done: { sent: 5, received: 1, prompt: 5, stopped: false, stepLimit: true, paused: true } }));
    chat.event(ev({ kind: 'done', done: { sent: 0, received: 0, prompt: 0, stopped: true, stepLimit: false, released: ['Notes.md'] } }));
    expect(chat.paused).toBe(false);
    expect(chat.items.some((i) => i.kind === 'continue')).toBe(false);
    expect(chat.items.some((i) => i.kind === 'summary')).toBe(true);
  });

  it('an end nothing was waiting for is not shown', () => {
    const chat = createChat();
    chat.start('c1');
    chat.event(ev({ kind: 'done', done: { sent: 0, received: 0, prompt: 0, stopped: true, stepLimit: false } }));
    expect(chat.items).toEqual([]);
  });

  it('a new message ends a paused reply first', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Tidy', attach: [] });
    chat.changed('Notes.md', { applied: ['b1'], refused: [] });
    chat.event(ev({ kind: 'done', done: { sent: 5, received: 1, prompt: 5, stopped: false, stepLimit: true, paused: true } }));
    chat.sent({ text: 'Never mind', attach: [] });
    expect(chat.items.map((i) => i.kind).slice(-3)).toEqual(['summary', 'tokens', 'user']);
  });

  it('an error offers Retry', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Hi', attach: [] });
    chat.event(ev({ kind: 'done', done: { sent: 0, received: 0, prompt: 0, stopped: false, stepLimit: false, failed: 'Nothing answered at localhost:11434' } }));
    expect(chat.items.at(-1)).toMatchObject({ kind: 'error', text: 'The model app did not answer: Nothing answered at localhost:11434', retry: true });
    expect(chat.items.some((i) => i.kind === 'reply')).toBe(false);
  });

  it('the summary closes the reply that changed pages', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Fix it', attach: [] });
    chat.changed('Notes.md', { applied: ['replaced b2'], refused: [] });
    chat.event(ev({ kind: 'step', step: { id: 'n', tool: 'create_page', state: 'done', subject: 'Overview' } }));
    chat.event(ev({ kind: 'done', done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: false } }));
    const summary = chat.items.find((i) => i.kind === 'summary');
    expect(summary).toBeDefined();
    if (summary?.kind === 'summary') {
      expect(summary.summary.created.map((r) => r.name)).toEqual(['Overview']);
      expect(summary.summary.changed.map((r) => r.name)).toEqual(['Notes']);
    }
  });

  // Reopened, an old chat's past pages went into the next reply's summary.
  it('reopened, its past replies add nothing to the next summary', () => {
    const chat = createChat();
    const at = '2026-11-29T10:00:00Z';
    chat.load('c1', [
      { v: 1, kind: 'user', at, text: 'Make two' },
      { v: 1, kind: 'step', at, step: { id: 'a', tool: 'create_page', state: 'done', subject: 'Old one' } },
      { v: 1, kind: 'step', at, step: { id: 'b', tool: 'create_page', state: 'done', subject: 'Old two' } },
      { v: 1, kind: 'reply', at, text: 'Made.', done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: false } },
    ] as ChatRecord[], []);
    chat.sent({ text: 'One more', attach: [] });
    chat.event(ev({ kind: 'step', step: { id: 'n', tool: 'create_page', state: 'done', subject: 'New' } }));
    chat.event(ev({ kind: 'done', done: { sent: 1, received: 1, prompt: 1, stopped: false, stepLimit: false } }));
    const summaries = chat.items.filter((i) => i.kind === 'summary');
    expect(summaries).toHaveLength(1);
    if (summaries[0]?.kind === 'summary') expect(summaries[0].summary.created.map((r) => r.name)).toEqual(['New']);
  });

  it('an old chat’s folder needs picking', () => {
    const records: ChatRecord[] = [
      { v: 1, kind: 'user', at: '2026-11-29T10:00:00Z', text: 'What does it do?', attach: [{ kind: 'folder', name: 'orders-service', path: '/src/orders-service' }] },
      { v: 1, kind: 'step', at: '2026-11-29T10:00:01Z', step: { id: 's', tool: 'read_page', state: 'done', subject: 'A' } },
      { v: 1, kind: 'reply', at: '2026-11-29T10:00:02Z', text: 'It refunds.', done: { sent: 5, received: 2, prompt: 5, stopped: false, stepLimit: false } },
    ];
    const chat = createChat();
    chat.load('c1', records, ['/src/orders-service']);
    expect(chat.items.map((i) => i.kind)).toEqual(['user', 'steps', 'reply', 'tokens']);
    const user = chat.items[0];
    expect(user.kind === 'user' && user.attach[0].needsPick).toBe(true);
    chat.picked('/src/orders-service');
    const after = chat.items[0];
    expect(after.kind === 'user' && after.attach[0].needsPick).toBe(false);
  });

  it('a summarised chat shows its line and keeps every message', () => {
    const records: ChatRecord[] = [
      { v: 1, kind: 'user', at: 't', text: 'old' },
      { v: 1, kind: 'reply', at: 't', text: 'old answer' },
      { v: 1, kind: 'compact', at: 't', text: 'summary', upto: 2 },
      { v: 1, kind: 'note', at: 't', note: 'summarised' },
      { v: 1, kind: 'user', at: 't', text: 'new' },
    ];
    const chat = createChat();
    chat.load('c1', records, []);
    expect(chat.items.map((i) => i.kind)).toEqual(['user', 'reply', 'note', 'user']);
  });

  it('the tokens line names the model', () => {
    const chat = createChat();
    chat.start('c1');
    chat.sent({ text: 'Hi', attach: [] });
    chat.event(ev({ kind: 'done', done: { sent: 10, received: 2, prompt: 10, stopped: false, stepLimit: false, model: 'claude-x' } }));
    expect(chat.items.at(-1)).toMatchObject({ kind: 'tokens', model: 'claude-x' });
  });

  it('each error code has words', () => {
    for (const code of ['badKey', 'quota', 'rateLimit', 'unreachable', 'modelGone', 'refusedPicture']) {
      const text = failureText(code, 'the service answered 401');
      // Each code has words of its own, not the general fallback.
      expect(text).not.toMatch(/^The model app did not answer/);
      expect(text).toContain('the service answered 401');
    }
    expect(failureText('', 'dial tcp: refused')).toBe('The model app did not answer: dial tcp: refused');
  });
});
