import { readFileSync } from 'node:fs';
import { expect, it } from 'vitest';

const read = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8');

it("the browser tests' image is the test browser's own, at the version package.json pins", () => {
  const pinned = (JSON.parse(read('../package.json')) as { devDependencies: Record<string, string> }).devDependencies['@playwright/test'];
  const image = /^FROM mcr\.microsoft\.com\/playwright:v(\S+?)-\w+$/m.exec(read('../../tests/docker/browser.Dockerfile'))?.[1];
  expect(pinned).toMatch(/^\d+\.\d+\.\d+$/);
  expect(image).toBe(pinned);
});
