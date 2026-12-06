// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { composing } from './keys';

describe('composing', () => {
  it('is true while an input method composes, by either sign', () => {
    expect(composing(new KeyboardEvent('keydown', { key: 'Enter', isComposing: true }))).toBe(true);
    expect(composing({ isComposing: false, keyCode: 229 })).toBe(true);
    expect(composing(new KeyboardEvent('keydown', { key: 'Enter' }))).toBe(false);
  });
});
