/**
 * The AI pane's menu: the other view, AI settings, and Delete for a chat
 * with messages.
 */
import type { MenuNode } from '../canvas/context-menu';
import { t } from '../i18n/t';

export type PaneMenuState = {
  mode: 'setup' | 'chat' | 'list' | 'agent';
  /** A model is set up to answer: without one, the pane stays on the agent's view. */
  canChat: boolean;
  /** The chat shown: whether it has messages, and whether it is replying or paused. */
  chat: { messages: boolean; busy: boolean } | null;
};

export function paneMenu({ mode, canChat, chat }: PaneMenuState): MenuNode[] {
  const menu: MenuNode[] = [];
  if (mode === 'agent' && canChat) menu.push({ kind: 'item', id: 'chat', label: t('chat.menu.chat'), keys: '' });
  if (mode !== 'agent') menu.push({ kind: 'item', id: 'agent', label: t('chat.menu.agent'), keys: '' });
  if (menu.length > 0) menu.push({ kind: 'separator' });
  menu.push({ kind: 'item', id: 'settings', label: t('chat.menu.settings'), keys: '' });
  // A chat with messages can be deleted, once it is not replying or holding pages.
  if (mode === 'chat' && chat?.messages) {
    menu.push({ kind: 'separator' });
    menu.push({ kind: 'item', id: 'delete', label: t('chat.delete'), keys: '', disabled: chat.busy, ...(chat.busy ? { note: t('chat.delete.busy') } : {}) });
  }
  return menu;
}
