import { describe, expect, it } from 'vitest';
import { groupChats } from './chat-list';

const now = new Date(2026, 10, 30, 15, 0);

describe('the chat list', () => {
  it('groups chats by when, newest first as Go lists them', () => {
    const groups = groupChats(
      [
        { id: 'a', name: 'Draw the order flow', page: 'Designs/Architecture.md', at: new Date(2026, 10, 30, 10, 2).toISOString() },
        { id: 'b', name: 'Fix the roadmap', page: '', at: new Date(2026, 10, 27, 9, 0).toISOString() },
        { id: 'c', name: 'Old question', page: 'Notes.md', at: new Date(2026, 9, 1).toISOString() },
      ],
      '',
      now,
    );
    expect(groups.map((g) => g.key)).toEqual(['chat.list.today', 'chat.list.week', 'chat.list.older']);
    expect(groups[0].chats[0].meta).toBe('Architecture · 10:02');
  });

  it('finds chats by the words of their name', () => {
    const groups = groupChats(
      [
        { id: 'a', name: 'Draw the order flow', page: '', at: now.toISOString() },
        { id: 'b', name: 'Fix the roadmap', page: '', at: now.toISOString() },
      ],
      'ORDER draw',
      now,
    );
    expect(groups.flatMap((g) => g.chats.map((c) => c.id))).toEqual(['a']);
  });
});
