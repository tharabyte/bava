// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { render } from '../test/render';
import ChatError from './ChatError.svelte';

const TEXT = 'The service could not be reached. Check the connection, then retry.';

function setup(extra: Record<string, unknown> = {}) {
  const props = { text: TEXT, retry: true, answeredBy: 'gemini-3.8-flash · Google', onCopy: vi.fn(), ...extra };
  render(ChatError, props as never);
  return props;
}

const card = () => document.querySelector<HTMLElement>('[data-chat-error]')!;
const copy = () => card().querySelector<HTMLButtonElement>('button[aria-label="Copy"]')!;

describe('the chat error', () => {
  it('names the model and the service under the message', () => {
    setup();
    expect(card().querySelector('[data-answered-by]')?.textContent?.trim()).toBe('gemini-3.8-flash · Google');
  });

  it('Copy hands over the message with the model and the service', () => {
    const props = setup();
    flushSync(() => copy().click());
    expect(props.onCopy).toHaveBeenCalledWith(`Can’t reach the model.\n${TEXT}\ngemini-3.8-flash · Google`);
  });

  it('with no model known, Copy hands over the message alone', () => {
    const props = setup({ answeredBy: '', retry: false });
    expect(card().querySelector('[data-answered-by]')).toBeNull();
    flushSync(() => copy().click());
    expect(props.onCopy).toHaveBeenCalledWith(`Not sent.\n${TEXT}`);
  });
});
