import { t } from '../i18n/t';

/** The idle times AI settings offer, in minutes; 0 is never. */
export const IDLE_CHOICES = [0, 15, 30, 60, 240];

/** The waits AI settings offer, in seconds. */
export const WAIT_CHOICES = [10, 30, 60, 120];

const count = (key: Parameters<typeof t>[0], n: number) => t(key).replace('{count}', String(n));

/** Idle minutes as the row says them: whole hours as hours. */
export function idleLabel(minutes: number): string {
  if (minutes <= 0) return t('settings.limits.never');
  if (minutes % 60 === 0) return minutes === 60 ? t('settings.limits.hour') : count('settings.limits.hours', minutes / 60);
  return minutes === 1 ? t('settings.limits.minute') : count('settings.limits.minutes', minutes);
}

/** A wait in seconds as the row says it: whole minutes as minutes. */
export function waitLabel(seconds: number): string {
  if (seconds % 60 === 0) return seconds === 60 ? t('settings.limits.minute') : count('settings.limits.minutes', seconds / 60);
  return seconds === 1 ? t('settings.limits.second') : count('settings.limits.seconds', seconds);
}

/** The choices with a value set by hand in the file kept among them, in order. */
export function choicesWith(choices: number[], current: number): number[] {
  return choices.includes(current) ? choices : [...choices, current].sort((a, b) => a - b);
}
