import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { goPackages, LICENCES_FILE, licences, npmPackages } from './licences';

const manifest = JSON.parse(readFileSync(new URL('../package.json', import.meta.url), 'utf8')) as { dependencies: Record<string, string> };

// It asks Go for each system's packages, which can fetch some first.
describe('the list of licences the app carries', { timeout: 120_000 }, () => {
  // A package added, updated or removed fails here until the list is written again: `npm run licences`.
  it('ships as written, the same as the packages say', () => {
    expect(readFileSync(new URL(`../public/${LICENCES_FILE}`, import.meta.url), 'utf8') === licences(), 'out of date: run `npm run licences` in frontend/').toBe(true);
  });

  it('has the full text for every package, on every system', () => {
    const packages = [...goPackages(), ...npmPackages()];
    for (const { name, texts } of packages) {
      expect(texts.length, name).toBeGreaterThan(0);
      for (const text of texts) expect(text.length, name).toBeGreaterThan(100);
    }
    const names = packages.map((p) => p.name);
    // One that only each system links, Go itself, and what the window is built on.
    for (const name of ['github.com/keybase/go-keychain', 'github.com/godbus/dbus/v5', 'github.com/danieljoos/wincred', 'github.com/d2lang/d2', 'Go', 'svelte', ...Object.keys(manifest.dependencies)]) {
      expect(names).toContain(name);
    }
  });

  it('starts with what NOTICE says, and has the fonts\' licence', () => {
    const text = licences();
    expect(text.startsWith(readFileSync(new URL('../../NOTICE', import.meta.url), 'utf8').trim())).toBe(true);
    expect(text).toContain('SIL OPEN FONT LICENSE');
  });
});
