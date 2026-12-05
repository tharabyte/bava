// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { render } from '../test/render';
import ChatList from './ChatList.svelte';

const NOW = new Date('2026-12-05T12:00:00');
const CHATS = [
  { id: 'a', name: 'Draw how an order flows', page: 'Architecture.md', at: '2026-12-05T10:02:00', busy: true },
  { id: 'b', name: 'Make the Payments intro shorter', page: 'Payments.md', at: '2026-12-05T09:00:00', busy: false },
];

function setup() {
  const props = { chats: CHATS, now: NOW, onOpen: vi.fn(), onDelete: vi.fn() };
  render(ChatList, props as never);
  return props;
}

const deleteOf = (name: string) => document.querySelector<HTMLButtonElement>(`[data-chat-delete][aria-label="Delete ${name}"]`)!;

describe('the chat list', () => {
  it('a row offers Delete, apart from opening it', () => {
    const props = setup();
    flushSync(() => deleteOf('Make the Payments intro shorter').click());
    expect(props.onDelete).toHaveBeenCalledWith('b');
    expect(props.onOpen).not.toHaveBeenCalled();
  });

  it('a busy chat cannot be deleted, and says why', () => {
    const props = setup();
    const button = deleteOf('Draw how an order flows');
    // Unavailable, yet focusable, so a keyboard reaches the reason.
    expect(button.getAttribute('aria-disabled')).toBe('true');
    expect(button.disabled).toBe(false);
    expect(button.title).toBe('Stop the reply first. Its pages are given back when it stops.');
    expect(document.getElementById(button.getAttribute('aria-describedby')!)?.textContent).toBe('Stop the reply first. Its pages are given back when it stops.');
    flushSync(() => button.click());
    expect(props.onDelete).not.toHaveBeenCalled();
  });
});
