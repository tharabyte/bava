// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { render } from '../test/render';
import Combobox from './Combobox.svelte';

const MODELS = ['gemini-3.8-flash', 'gemini-3.6-flash', 'gemini-pro', 'gemini-3.5-flash-lite', 'embedding-2'].map((m) => ({ value: m, label: m }));

function setup(extra: Record<string, unknown> = {}) {
  const props = { label: 'Model', value: 'gemini-pro', options: MODELS, onValueChange: vi.fn(), ...extra };
  render(Combobox, props as never);
  return props;
}

const input = () => document.querySelector<HTMLInputElement>('.bava-combobox-input')!;
const shown = () => [...document.querySelectorAll<HTMLElement>('.bava-combobox-content .bava-select-item')].map((item) => item.textContent?.trim());
const note = () => document.querySelector('.bava-combobox-note')?.textContent?.trim();

function type(text: string) {
  flushSync(() => {
    input().focus();
    input().value = text;
    input().dispatchEvent(new Event('input', { bubbles: true }));
  });
}

function key(name: string) {
  flushSync(() => input().dispatchEvent(new KeyboardEvent('keydown', { key: name, bubbles: true, cancelable: true })));
}

async function listShown() {
  await vi.waitFor(() => {
    if (!document.querySelector('.bava-combobox-content[data-state="open"]')) throw new Error('closed');
  });
}

describe('Combobox', () => {
  it('shows the chosen option', () => {
    setup();
    expect(input().value).toBe('gemini-pro');
  });

  it('is named by its label', () => {
    setup();
    const label = document.getElementById(input().getAttribute('aria-labelledby') ?? '') ?? document.querySelector(`label[for="${input().id}"]`);
    expect(label?.textContent?.trim()).toBe('Model');
  });

  it('filters as typed, in any case', async () => {
    setup();
    type('FLASH');
    await listShown();
    expect(shown()).toEqual(['gemini-3.8-flash', 'gemini-3.6-flash', 'gemini-3.5-flash-lite']);
  });

  it('counts what matches', async () => {
    setup();
    type('flash');
    await listShown();
    expect(note()).toBe('3 of 5');
  });

  it('says when nothing matches', async () => {
    setup();
    type('zzz');
    await listShown();
    expect(shown()).toEqual([]);
    expect(note()).toBe('No match');
  });

  it('Enter picks the highlighted option', async () => {
    const props = setup();
    type('3.6');
    await listShown();
    key('ArrowDown');
    key('Enter');
    expect(props.onValueChange).toHaveBeenCalledWith('gemini-3.6-flash');
  });

  it('a click picks an option', async () => {
    const props = setup();
    type('lite');
    await listShown();
    const item = await vi.waitFor(() => {
      const found = document.querySelector<HTMLElement>('.bava-combobox-content .bava-select-item[data-highlighted]');
      if (!found) throw new Error('no option yet');
      return found;
    });
    flushSync(() => item.click());
    await vi.waitFor(() => expect(props.onValueChange).toHaveBeenCalledWith('gemini-3.5-flash-lite'));
  });

  it('Escape keeps the chosen value', async () => {
    const props = setup();
    type('flash');
    await listShown();
    key('Escape');
    expect(props.onValueChange).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(input().value).toBe('gemini-pro'));
  });

  // The caret can land at the end of the chosen option's words: what is typed after them is the search.
  it('typing after the chosen option searches for what was typed', async () => {
    setup();
    // The caret at the end of "gemini-pro": "l" lands after it.
    type('gemini-prol');
    await vi.waitFor(() => expect(input().value).toBe('l'));
    // The next letters follow on from what the field now holds.
    type('li');
    type('lite');
    await listShown();
    expect(shown()).toEqual(['gemini-3.5-flash-lite']);
  });
});

