// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { pressAway } from './press-away';

const press = (el: Element) => el.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, cancelable: true }));

function make(...ids: string[]): HTMLElement[] {
  return ids.map((id) => {
    const el = document.createElement('div');
    el.id = id;
    el.append(document.createElement('span'));
    document.body.append(el);
    return el;
  });
}

afterEach(() => {
  document.body.replaceChildren();
});

describe('closing when the pointer goes down elsewhere', () => {
  it('closes on a press outside, and not on one inside or on what it holds', () => {
    const [menu, outside] = make('menu', 'outside');
    const away = vi.fn();
    const stop = pressAway(() => menu, away);
    press(menu);
    press(menu.firstElementChild!);
    expect(away).not.toHaveBeenCalled();
    press(outside);
    expect(away).toHaveBeenCalledTimes(1);
    stop();
  });

  it('counts every element it is given as inside', () => {
    const [field, list, outside] = make('field', 'list', 'outside');
    const away = vi.fn();
    const stop = pressAway(() => [field, list, null], away);
    press(field);
    press(list.firstElementChild!);
    expect(away).not.toHaveBeenCalled();
    press(outside);
    expect(away).toHaveBeenCalledTimes(1);
    stop();
  });

  it('hears the press before anything under the pointer can stop it', () => {
    const [menu, outside] = make('menu', 'outside');
    outside.addEventListener('pointerdown', (event) => event.stopPropagation());
    const away = vi.fn();
    const stop = pressAway(() => menu, away);
    press(outside);
    expect(away).toHaveBeenCalledTimes(1);
    stop();
  });

  it('does nothing while there is nothing to close', () => {
    const [outside] = make('outside');
    const away = vi.fn();
    const stop = pressAway(() => null, away);
    press(outside);
    expect(away).not.toHaveBeenCalled();
    stop();
  });

  it('stops listening once told to', () => {
    const [menu, outside] = make('menu', 'outside');
    const away = vi.fn();
    pressAway(() => menu, away)();
    press(outside);
    expect(away).not.toHaveBeenCalled();
  });
});
