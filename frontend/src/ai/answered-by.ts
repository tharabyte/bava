/**
 * What a chat error's card says answered: "model · service" for an online
 * model, "model · this computer" for the one on this computer, the model
 * alone when it is no longer set up (edited or removed since), never a
 * guessed service.
 */
import { t } from '../i18n/t';
import type { OnlineModel, Service } from '../settings/online-models.svelte';

export type Answering = {
  /** The model Go named for the failed reply, if it did. */
  model?: string;
  online: OnlineModel[];
  services: Service[];
  /** The model answering now: `local` or an online model's id. */
  active: string;
  /** The model on this computer, '' when none is set up. */
  local: string;
};

export function answeredBy(a: Answering): string {
  const named = (o: OnlineModel) => `${o.model} · ${a.services.find((s) => s.id === o.service)?.name ?? o.service}`;
  const active = a.online.find((o) => o.id === a.active);
  if (!a.model) {
    if (active) return named(active);
    return a.local ? t('chat.composer.model').replace('{model}', a.local) : '';
  }
  if (active?.model === a.model) return named(active);
  if (a.active === 'local' && a.local === a.model) return t('chat.composer.model').replace('{model}', a.local);
  const online = a.online.find((o) => o.model === a.model);
  if (online) return named(online);
  if (a.local === a.model) return t('chat.composer.model').replace('{model}', a.local);
  return a.model;
}
