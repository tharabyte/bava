import { describe, expect, it, vi } from 'vitest';
import { addressImport, importedText, type ImportBrought, type OutsideFile } from './import-links';

/** An import of one folder, `Notes`, picked from `/d/home/docs`. */
function folderImport(pages: ImportBrought['pages'], attached: Record<string, string> = {}): ImportBrought {
  return { origins: [{ path: '/d/home/docs/Notes', root: '/d/home/docs' }], pages, attached };
}

const none = vi.fn(async () => null);

describe('an imported page’s addresses', () => {
  it('point a picture beside the page at its attachment', async () => {
    const brought = folderImport([{ path: 'Marketing/Notes/Page.md', origin: 0, from: 'Notes/Page.md' }], { '0:Notes/chart.png': 'chart.png' });
    const text = '# Page\n\n![chart](chart.png)\n';
    expect(await importedText(brought.pages[0], text, brought, none)).toBe('# Page\n\n![chart](../../.bava/attachments/chart.png)\n');
  });

  it('point a picture in a subfolder at the name it landed with', async () => {
    const brought = folderImport([{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }], { '0:Notes/img/a.png': 'a 2.png' });
    expect(await importedText(brought.pages[0], '![](img/a.png)\n', brought, none)).toBe('![](../.bava/attachments/a%202.png)\n');
  });

  it('copy in a picture from outside the import', async () => {
    const brought = folderImport([{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }]);
    const attach = vi.fn(async () => 'x.png');
    expect(await importedText(brought.pages[0], '![](../../pics/x.png)\n', brought, attach)).toBe('![](../.bava/attachments/x.png)\n');
    expect(attach).toHaveBeenCalledWith('/d/home/pics/x.png');
  });

  it('copy in only a picture or a video, never a file named as one', async () => {
    const brought = folderImport([{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }]);
    const attach = vi.fn(async () => 'x');
    const text = '![](../../../.ssh/id_rsa)\n\n![](../../notes.txt)\n\n![](../../.hidden/x.png)\n';
    expect(await importedText(brought.pages[0], text, brought, attach)).toBeNull();
    expect(attach).not.toHaveBeenCalled();
  });

  it('never copy in through a backslash, which some systems read as a folder', async () => {
    const brought = folderImport([{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }]);
    const attach = vi.fn(async () => 'a.png');
    expect(await importedText(brought.pages[0], '![](x%5C.hidden%5Ca.png)\n\n![](<x\\.hidden\\b.png>)\n', brought, attach)).toBeNull();
    expect(attach).not.toHaveBeenCalled();
  });

  it('never read an address that climbs out of a zip as a file on disk', async () => {
    const brought: ImportBrought = { origins: [{ path: '/d/Export.zip', root: '' }], pages: [{ path: 'Page.md', origin: 0, from: 'Page.md' }], attached: {} };
    const attach = vi.fn(async () => 'x.png');
    expect(await importedText(brought.pages[0], '![](../etc/x.png)\n\n![](a/../../../x.png)\n', brought, attach)).toBeNull();
    expect(attach).not.toHaveBeenCalled();
  });

  it('never climb above the drive a page came from', async () => {
    const brought: ImportBrought = { origins: [{ path: 'C:\\docs\\Notes', root: 'C:\\docs' }], pages: [{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }], attached: {} };
    const attach = vi.fn(async () => 'x.png');
    expect(await importedText(brought.pages[0], '![](../../../x.png)\n', brought, attach)).toBeNull();
    expect(attach).not.toHaveBeenCalled();
    await importedText(brought.pages[0], '![](../pics/x.png)\n', brought, attach);
    expect(attach).toHaveBeenCalledWith('C:/docs/pics/x.png');
  });

  it('keep a picture bava cannot reach as written', async () => {
    const brought = folderImport([{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }]);
    expect(await importedText(brought.pages[0], '![](../../pics/x.png)\n', brought, none)).toBeNull();
  });

  it("follow a zip's renamed attachments in a video's poster and its address", async () => {
    const brought: ImportBrought = {
      origins: [{ path: '/d/Export.zip', root: '' }],
      pages: [{ path: 'Old/Page.md', origin: 0, from: 'Page.md' }],
      attached: { '0:.bava/attachments/demo poster.png': 'demo poster 2.png', '0:.bava/attachments/demo.mp4': 'demo.mp4' },
    };
    const text = '<!-- bava: poster="demo poster.png" -->\n![Demo](.bava/attachments/demo.mp4)\n';
    expect(await importedText(brought.pages[0], text, brought, none)).toBe(
      '<!-- bava: poster="demo poster 2.png" -->\n![Demo](../.bava/attachments/demo.mp4)\n',
    );
  });

  it('follow a page of the same import that was numbered', async () => {
    const brought: ImportBrought = {
      origins: [
        { path: '/d/Launch plan.md', root: '/d' },
        { path: '/d/Notes.md', root: '/d' },
      ],
      pages: [
        { path: 'Marketing/Launch plan 2.md', origin: 0, from: 'Launch plan.md' },
        { path: 'Marketing/Notes.md', origin: 1, from: 'Notes.md' },
      ],
      attached: {},
    };
    expect(await importedText(brought.pages[1], 'See [the plan](Launch%20plan.md#dates).\n', brought, none)).toBe(
      'See [the plan](Launch%20plan%202.md#dates).\n',
    );
  });

  it('leave a link to a page outside the import alone', async () => {
    const brought = folderImport([{ path: 'Marketing/Notes/Page.md', origin: 0, from: 'Notes/Page.md' }]);
    expect(await importedText(brought.pages[0], '[road](../Roadmap.md) and [web](https://example.com)\n', brought, none)).toBeNull();
  });

  it('leave a page with nothing to rewrite byte for byte', async () => {
    const brought = folderImport([{ path: 'Notes/Page.md', origin: 0, from: 'Notes/Page.md' }]);
    expect(await importedText(brought.pages[0], '# Page\r\n\r\n*one*  \n', brought, none)).toBeNull();
  });
});

/** The Space an import went into, Go and the user, as an import meets them: its pages, the files there, and the answer to the one question. */
function around(pages: Record<string, string>, there: OutsideFile[], answer = true) {
  return {
    pages,
    read: vi.fn(async () => new Map(Object.entries(pages))),
    write: vi.fn(async (edits: { path: string; before: string; after: string }[]) => {
      for (const edit of edits) if (pages[edit.path] === edit.before) pages[edit.path] = edit.after;
    }),
    find: vi.fn(async (paths: string[]) => there.filter((file) => paths.includes(file.path))),
    ask: vi.fn(async (_files: string[]) => answer),
    agree: vi.fn(async (_files: string[]) => {}),
    attach: vi.fn(async (file: string): Promise<string | null> => file.slice(file.lastIndexOf('/') + 1)),
  };
}

describe('pictures from outside an import', () => {
  const brought = folderImport([
    { path: 'Notes/A.md', origin: 0, from: 'Notes/A.md' },
    { path: 'Notes/B.md', origin: 0, from: 'Notes/B.md' },
  ]);
  const texts = () => ({
    'Notes/A.md': '![](../../pics/x.png)\n\n![](../../pics/gone.png)\n',
    'Notes/B.md': '![](../../pics/x.png)\n\n![](../../pics/y.mp4)\n\n[A](A.md)\n',
  });
  const x = { path: '/d/home/pics/x.png', file: '/d/home/pics/x.png', picked: false };
  const y = { path: '/d/home/pics/y.mp4', file: '/d/home/pics/y.mp4', picked: false };

  it('are asked about once, by where they are, and come in when the user agrees', async () => {
    const io = around(texts(), [x, y]);
    await addressImport(brought, io);
    expect(io.ask.mock.calls).toEqual([[[x.file, y.file]]]);
    expect(io.agree.mock.calls).toEqual([[[x.file, y.file]]]);
    expect(io.agree.mock.invocationCallOrder[0]).toBeLessThan(io.attach.mock.invocationCallOrder[0]);
    expect(io.pages).toEqual({
      'Notes/A.md': '![](../.bava/attachments/x.png)\n\n![](../../pics/gone.png)\n',
      'Notes/B.md': '![](../.bava/attachments/x.png)\n\n![](../.bava/attachments/y.mp4)\n\n[A](A.md)\n',
    });
  });

  it('stay out when the user does not agree', async () => {
    const io = around(texts(), [x, y], false);
    await addressImport(brought, io);
    expect(io.agree).not.toHaveBeenCalled();
    expect(io.attach).not.toHaveBeenCalled();
    expect(io.pages).toEqual(texts());
  });

  it('are asked about once what the import brought already works, as bava may be quit before the answer', async () => {
    const own = { ...brought, attached: { '0:Notes/own.png': 'own 2.png' } };
    const io = around({ 'Notes/A.md': '![](own.png)\n\n![](../../pics/x.png)\n' }, [x]);
    let asked = '';
    io.ask.mockImplementation(async () => {
      asked = io.pages['Notes/A.md'];
      return true;
    });
    await addressImport(own, io);
    expect(asked).toBe('![](../.bava/attachments/own%202.png)\n\n![](../../pics/x.png)\n');
    expect(io.pages['Notes/A.md']).toBe('![](../.bava/attachments/own%202.png)\n\n![](../.bava/attachments/x.png)\n');
  });

  it('are pointed at in the page as it reads by the time of the answer', async () => {
    const io = around(texts(), [x]);
    io.ask.mockImplementation(async () => {
      io.pages['Notes/A.md'] = `# Added meanwhile\n\n${io.pages['Notes/A.md']}`;
      delete io.pages['Notes/B.md'];
      return true;
    });
    await addressImport(brought, io);
    expect(io.pages).toEqual({ 'Notes/A.md': '# Added meanwhile\n\n![](../.bava/attachments/x.png)\n\n![](../../pics/gone.png)\n' });
  });

  // Both pages were numbered, one to the name the other had: a link already
  // rewritten reads as the address of the other page before the import.
  it('leave the addresses written before the question as they are', async () => {
    const numbered = folderImport([
      { path: 'Goals 2.md', origin: 0, from: 'Goals.md' },
      { path: 'Goals 2 2.md', origin: 0, from: 'Goals 2.md' },
      { path: 'Page.md', origin: 0, from: 'Page.md' },
    ]);
    const io = around({ 'Page.md': '[goals](Goals.md)\n\n![](../pics/x.png)\n' }, [x]);
    await addressImport(numbered, io);
    expect(io.pages['Page.md']).toBe('[goals](Goals%202.md)\n\n![](.bava/attachments/x.png)\n');
  });

  it('ask nothing when none is there, or no page shows any', async () => {
    const io = around(texts(), []);
    await addressImport(brought, io);
    expect(io.ask).not.toHaveBeenCalled();
    expect(io.write).not.toHaveBeenCalled();
    const quiet = around({ 'Notes/A.md': '# A\n' }, [x]);
    await addressImport(brought, quiet);
    expect(quiet.find).not.toHaveBeenCalled();
    expect(quiet.write).not.toHaveBeenCalled();
  });

  it('need no answer when they are in the pick after all, and come in before one is asked for', async () => {
    const inPick = { path: '/d/home/docs/Notes/ a.png', file: '/d/home/docs/Notes/ a.png', picked: true };
    const alone = around({ 'Notes/A.md': '![](%20a.png)\n' }, [inPick]);
    await addressImport(brought, alone);
    expect(alone.ask).not.toHaveBeenCalled();
    expect(alone.attach.mock.calls).toEqual([[inPick.file]]);
    expect(alone.pages['Notes/A.md']).toBe('![](../.bava/attachments/%20a.png)\n');
    const both = around({ 'Notes/A.md': '![](%20a.png)\n\n![](../../pics/x.png)\n' }, [inPick, x], false);
    await addressImport(brought, both);
    expect(both.ask.mock.calls).toEqual([[[x.file]]]);
    expect(both.attach.mock.calls).toEqual([[inPick.file]]);
    expect(both.attach.mock.invocationCallOrder[0]).toBeLessThan(both.ask.mock.invocationCallOrder[0]);
  });

  it('are named and copied by where a link leads, each once', async () => {
    const link = { path: '/d/home/docs/Notes/link.png', file: x.file, picked: false };
    const io = around({ 'Notes/A.md': '![](link.png)\n\n![](../../pics/x.png)\n' }, [link, x]);
    await addressImport(brought, io);
    expect(io.ask.mock.calls).toEqual([[[x.file]]]);
    expect(io.attach.mock.calls.every(([file]) => file === x.file)).toBe(true);
    expect(io.pages['Notes/A.md']).toBe('![](../.bava/attachments/x.png)\n\n![](../.bava/attachments/x.png)\n');
  });

  it('that cannot be copied keep their addresses as written', async () => {
    const io = around(texts(), [x]);
    io.attach.mockResolvedValue(null);
    await addressImport(brought, io);
    expect(io.pages).toEqual(texts());
  });
});
