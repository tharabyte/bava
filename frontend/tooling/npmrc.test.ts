import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const npmrc = readFileSync(new URL('../.npmrc', import.meta.url), 'utf8');

/** The settings the file gives, comments left out. */
const settings = new Map(
  npmrc
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '' && !line.startsWith('#') && !line.startsWith(';'))
    .map((line) => {
      const at = line.indexOf('=');
      return [line.slice(0, at).trim(), line.slice(at + 1).trim()] as const;
    }),
);

describe('.npmrc', () => {
  it("holds back releases younger than a week, in npm's own key", () => {
    expect(Number(settings.get('min-release-age'))).toBeGreaterThanOrEqual(7);
  });

  it('gives no key npm does not know, which it ignores with a warning', () => {
    expect(settings.has('minimum-release-age')).toBe(false);
  });
});
