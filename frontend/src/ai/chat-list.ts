/**
 * The chat list's groups: today, this week, older; each chat named from its
 * first message, with the page it began on and when, and found by the words
 * of its name.
 */
import type { MessageKey } from '../i18n/messages';

/** `busy`: replying or holding pages, so it cannot be deleted yet. */
export type ChatInfo = { id: string; name: string; page: string; at: string; busy?: boolean };

export type ListedChat = ChatInfo & { meta: string };

export type ChatGroup = { key: MessageKey; chats: ListedChat[] };

const DAY = 24 * 60 * 60 * 1000;

const pageName = (path: string) => path.replace(/^.*\//, '').replace(/\.md$/i, '');

function when(at: Date, now: Date, today: boolean): string {
  if (today) return `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`;
  return at.toLocaleDateString(undefined, { day: 'numeric', month: 'short' });
}

export function groupChats(chats: ChatInfo[], query: string, now: Date): ChatGroup[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  const start = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  const groups: Record<'today' | 'week' | 'older', ListedChat[]> = { today: [], week: [], older: [] };
  for (const chat of chats) {
    const name = chat.name.toLowerCase();
    if (!words.every((w) => name.includes(w))) continue;
    const at = new Date(chat.at);
    const group = at.getTime() >= start ? 'today' : at.getTime() >= start - 6 * DAY ? 'week' : 'older';
    const page = chat.page ? `${pageName(chat.page)} · ` : '';
    groups[group].push({ ...chat, meta: page + when(at, now, group === 'today') });
  }
  const keys = { today: 'chat.list.today', week: 'chat.list.week', older: 'chat.list.older' } as const;
  return (['today', 'week', 'older'] as const).filter((g) => groups[g].length > 0).map((g) => ({ key: keys[g], chats: groups[g] }));
}
