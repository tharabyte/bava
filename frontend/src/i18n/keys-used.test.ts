import { describe, expect, it } from 'vitest';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { messages } from './messages';

// A message no code shows is a string translators word for nothing, and a
// sign the code that showed it went away. A key counts as used when the
// source names it, or when it is built from a value (`swatch.${name}`,
// 'ai.error.' + code) that something can give: a quoted string in the
// page's code or Go's, or an emoji group's name.

const src = fileURLToPath(new URL('..', import.meta.url));
const internal = fileURLToPath(new URL('../../../internal', import.meta.url));
const emojiGroups = fileURLToPath(new URL('../../node_modules/unicode-emoji-json/data-by-group.json', import.meta.url));

function goSources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return name === 'testdata' ? [] : goSources(path);
    return name.endsWith('.go') && !name.endsWith('_test.go') ? [path] : [];
  });
}

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return name === '__fixtures__' || name === 'e2e' || name === 'test' ? [] : sources(path);
    if (/\.test\.ts$/.test(name) || path === join(src, 'i18n', 'messages.ts')) return [];
    return /\.(ts|svelte)$/.test(name) ? [path] : [];
  });
}

describe('messages', () => {
  it('every message key is referenced', () => {
    const text = sources(src)
      .map((path) => readFileSync(path, 'utf8'))
      .join('\n');
    const prefixes = new Set<string>();
    // `prefix.${…}` in a template, and 'prefix.' + … by concatenation.
    for (const m of text.matchAll(/`([a-z][\w.-]*\.)\$\{/gi)) prefixes.add(m[1]);
    for (const m of text.matchAll(/['"]([a-z][\w.-]*\.)['"]\s*\+/gi)) prefixes.add(m[1]);
    // The values a built key can end in.
    const go = goSources(internal)
      .map((path) => readFileSync(path, 'utf8'))
      .join('\n');
    const values = new Set([...`${text}\n${go}`.matchAll(/['"`]([\w.-]+)['"`]/g)].map((m) => m[1]));
    for (const group of JSON.parse(readFileSync(emojiGroups, 'utf8')) as { slug: string }[]) values.add(group.slug);
    const named = (key: string) => text.includes(`'${key}'`) || text.includes(`"${key}"`) || text.includes(`\`${key}\``);
    const built = (key: string) => [...prefixes].some((prefix) => key.startsWith(prefix) && key.slice(prefix.length).split('.').every((part) => values.has(part)));
    const unused = Object.keys(messages).filter((key) => !named(key) && !built(key));
    expect(unused).toEqual([]);
  });
});
