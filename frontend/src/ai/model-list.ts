/**
 * The models that can answer, as the message box lists them from the
 * model's name: the one on this computer, then the online ones by the name
 * the user gave them, a tick on the one answering, and AI settings.
 */
import type { MenuNode } from '../canvas/context-menu';
import { t } from '../i18n/t';
import type { OnlineModel } from '../settings/online-models.svelte';

export type Models = { local: string; localApp: string; online: OnlineModel[]; active: string };

export const LOCAL = 'local';

export function modelMenu(m: Models): MenuNode[] {
  const menu: MenuNode[] = [];
  if (m.local) {
    menu.push({ kind: 'heading', id: 'h-local', label: t('chat.models.local') });
    menu.push({ kind: 'item', id: `model:${LOCAL}`, label: m.local, keys: '', hint: m.localApp, checked: m.active === LOCAL });
  }
  if (m.online.length > 0) {
    menu.push({ kind: 'heading', id: 'h-online', label: t('chat.models.online') });
    for (const o of m.online) menu.push({ kind: 'item', id: `model:${o.id}`, label: o.name, keys: '', hint: o.model, checked: m.active === o.id });
  }
  menu.push({ kind: 'separator' });
  menu.push({ kind: 'item', id: 'settings', label: t('chat.models.settings'), keys: '' });
  return menu;
}

/**
 * The answering model's name, as the message box shows it; a request to
 * choose when the one chosen is not set up but another is, so the list
 * stays reachable; nothing when no model is set up.
 */
export function modelLabel(m: Models): string {
  const online = m.online.find((o) => o.id === m.active);
  if (online) return t('chat.composer.online').replace('{model}', online.model).replace('{name}', online.name);
  if (m.local) return t('chat.composer.model').replace('{model}', m.local);
  return m.online.length > 0 ? t('chat.composer.choose') : '';
}
