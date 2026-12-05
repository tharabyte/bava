import { readFileSync } from 'node:fs';
import { expect, it } from 'vitest';

const read = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8');

it("the window's runtime is pinned exactly, at the version of the Go side's Wails", () => {
  const runtime = (JSON.parse(read('../package.json')) as { dependencies: Record<string, string> }).dependencies['@wailsio/runtime'];
  const module = /^\s*github\.com\/wailsapp\/wails\/v3 v(\S+)$/m.exec(read('../../go.mod'))?.[1];
  expect(runtime).toMatch(/^\d+\.\d+\.\d+(-[\w.]+)?$/);
  expect(module).toBeDefined();
  expect(runtime).toBe(module);
});
