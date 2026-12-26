import { describe, expect, it, vi } from 'vitest';
import { readLicences } from './licences';

const answers = (texts: Record<string, string>) =>
  vi.fn(async (file: string) => new Response(texts[file] ?? '', { status: file in texts ? 200 : 404 })) as unknown as typeof fetch;

describe("the app's licences", () => {
  it("are the packages' and then the logos'", async () => {
    expect(await readLicences(answers({ '/LICENCES.txt': 'packages\n', '/LOGO-LICENCES.txt': 'logos\n' }))).toBe('packages\n\nlogos');
  });

  // Half a list would read as a whole one.
  it('are refused when one file is missing', async () => {
    await expect(readLicences(answers({ '/LICENCES.txt': 'packages' }))).rejects.toThrow('/LOGO-LICENCES.txt: 404');
  });
});
