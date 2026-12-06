import { describe, expect, it } from 'vitest';
import { paneMenu } from './pane-menu';

const ids = (menu: ReturnType<typeof paneMenu>) => menu.flatMap((n) => (n.kind === 'item' ? [n.id] : []));

describe('the AI pane menu', () => {
  // With no model set up the pane stays on the agent's view: Chat did nothing.
  it('offers Chat only when a model can answer', () => {
    expect(ids(paneMenu({ mode: 'agent', canChat: false, chat: null }))).toEqual(['settings']);
    expect(ids(paneMenu({ mode: 'agent', canChat: true, chat: null }))).toEqual(['chat', 'settings']);
  });

  it('a chat with messages offers Delete, disabled while it replies', () => {
    const menu = paneMenu({ mode: 'chat', canChat: true, chat: { messages: true, busy: true } });
    expect(ids(menu)).toEqual(['agent', 'settings', 'delete']);
    expect(menu.at(-1)).toMatchObject({ id: 'delete', disabled: true });
    expect(ids(paneMenu({ mode: 'chat', canChat: true, chat: { messages: false, busy: false } }))).toEqual(['agent', 'settings']);
  });
});
