import { expect, test, type Page } from '@playwright/test';
import { PARENT, SPACE, anotherSpace, emit, menu, menus, onDisk, openApp, openLoosePage, openSpace, personPace, rightClick, sidePane, statusMessage } from '../helpers';

// Import, from each way in: File ▸ Import ▸ Folder and ▸ Files, and a
// folder's right-click. The stand-in's disk holds a "Q4 notes" folder: two
// pages, a picture, and a hidden .git that stays behind.

type Harness = { faults: object; importFiles: string[]; importFolder: string };
const harness = (page: Page, change: Partial<Harness> & { faults?: object }) =>
  page.evaluate((c) => {
    const h = (window as unknown as { __bava: { fakes: { harness: Harness } } }).__bava.fakes.harness;
    if (c.faults) Object.assign(h.faults, c.faults);
    if (c.importFiles) h.importFiles = c.importFiles;
    if (c.importFolder) h.importFolder = c.importFolder;
  }, change);
const textOf = (page: Page, path: string) =>
  page.evaluate(
    async ({ root, path }) =>
      (await (window as unknown as { __bava: { fakes: { SpaceService: { Index(r: string, t: boolean): Promise<{ pages: { path: string; text: string }[] }> } } } }).__bava.fakes.SpaceService.Index(root, true)).pages.find((p) => p.path === path)?.text,
    { root: SPACE, path },
  );
const dialog = (page: Page) => page.getByRole('dialog', { name: 'Import', exact: true });
const question = (page: Page) => page.getByRole('dialog', { name: 'Copy in files from outside the import?' });
const media = (page: Page) =>
  page.evaluate(
    async (root) =>
      (await (window as unknown as { __bava: { fakes: { SpaceService: { Attachments(r: string): Promise<{ attachments: { name: string }[] }> } } } }).__bava.fakes.SpaceService.Attachments(root)).attachments.map((a) => a.name),
    SPACE,
  );

test.describe('import', () => {
  test('File ▸ Import ▸ Folder brings the folder in whole, its picture pointed at the attachments', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'file.importFolder');
    await expect(dialog(page)).toContainText('From Q4 notes');
    await expect(dialog(page)).toContainText('Goals');
    await expect(dialog(page)).toContainText('2 pages · 1 file');
    await expect(dialog(page)).not.toContainText('Renamed to keep both');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(dialog(page)).toHaveCount(0);
    await expect(statusMessage(page)).toContainText('Imported into Acme Product.');
    await expect(sidePane(page).locator('[data-path="Q4 notes"]')).toBeVisible();
    await expect.poll(() => textOf(page, 'Q4 notes/Goals.md')).toContain('![chart](../.bava/attachments/chart.png)');
    // A link between the imported pages still reaches its page, so it stays as written.
    await expect.poll(() => textOf(page, 'Q4 notes/Press/Media kit.md')).toContain('[the goals](../Goals.md)');
  });

  test('importing the same folder again keeps both, numbering the new one', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'file.importFolder');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(dialog(page)).toHaveCount(0);
    await menu(page, 'file.importFolder');
    await expect(dialog(page)).toContainText('Renamed to keep both');
    await expect(dialog(page)).toContainText('Q4 notes 2');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(sidePane(page).locator('[data-path="Q4 notes 2"]')).toBeVisible();
    await expect.poll(() => textOf(page, 'Q4 notes 2/Goals.md')).toContain('# Goals');
  });

  test("a folder's right-click imports into that folder", async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await rightClick(page, sidePane(page).locator('[data-path="Marketing"]'));
    await menus(page).getByRole('menuitem', { name: 'Import', exact: true }).click();
    await menus(page).getByRole('menuitem', { name: 'Folder', exact: true }).click();
    await expect(dialog(page).getByRole('combobox', { name: 'Into' })).toContainText('Marketing');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(dialog(page)).toHaveCount(0);
    await expect(statusMessage(page)).toContainText('Imported into Marketing.');
    await expect.poll(() => textOf(page, 'Marketing/Q4 notes/Goals.md')).toContain('# Goals');
  });

  test('choosing Into shows the import planned there', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'file.importFolder');
    const into = dialog(page).getByRole('combobox', { name: 'Into' });
    // Into waits for the plan, as Import does.
    await expect(into).toBeEnabled();
    // The dialog gives focus to what comes in a moment after it opens: once
    // it has, it cannot take focus from the list opened next.
    await expect(dialog(page).locator('.zip-contents')).toBeFocused();
    // And until the page is inert the dialog does not count as open to Ark: a
    // list opened before then lies under it, and closing the list closes the
    // dialog, losing the pick. Focus and this come in one frame in the app, but
    // the tests' clock (`page.clock`) runs a frame's callbacks one at a time.
    await expect(page.locator('body')).toHaveAttribute('data-inert', '');
    await into.focus();
    await page.keyboard.press('Enter');
    // Chosen by keys, as a list that floats can still be settling under a click.
    const list = page.locator('.bava-select-content').filter({ visible: true });
    await expect(list).toBeFocused();
    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('ArrowDown');
    await expect(list.locator('.bava-select-item[data-highlighted]')).toHaveText('Marketing');
    await page.keyboard.press('Enter');
    await expect(into).toContainText('Marketing');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect.poll(() => textOf(page, 'Marketing/Q4 notes/Goals.md')).toContain('# Goals');
  });

  test('File ▸ Import ▸ Files brings pages straight into the folder, with their pictures once the user agrees', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await harness(page, { importFiles: [`${PARENT}/Q4 notes/Goals.md`] });
    await menu(page, 'file.importFiles');
    await expect(dialog(page)).toContainText('From Goals.md');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    // Only the page was picked, so its picture is outside the import, though it is beside it.
    await expect(question(page).getByRole('listitem')).toHaveText([`${PARENT}/Q4 notes/chart.png`]);
    await question(page).getByRole('button', { name: 'Copy in' }).click();
    await expect(sidePane(page).locator('[data-path="Goals.md"]')).toBeVisible();
    await expect.poll(() => textOf(page, 'Goals.md')).toContain('![chart](.bava/attachments/chart.png)');
  });

  test('Cancel while importing stops it and adds nothing', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await harness(page, { faults: { slowImport: 400 } });
    await menu(page, 'file.importFolder');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(dialog(page)).toContainText('Importing');
    await expect(dialog(page).getByRole('button', { name: 'Import' })).toBeDisabled();
    await dialog(page).getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog(page)).toHaveCount(0);
    await expect(statusMessage(page)).toContainText('Import cancelled. Nothing was added.');
    await expect(sidePane(page).locator('[data-path="Q4 notes"]')).toHaveCount(0);
  });

  test('another import or export waits until this import is done', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await harness(page, { faults: { slowImport: 200 } });
    await menu(page, 'file.importFolder');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(dialog(page)).toContainText('Importing');
    await menu(page, 'file.importFolder');
    await menu(page, 'file.exportSpace');
    await expect(dialog(page)).toContainText('Importing');
    await expect(page.getByRole('dialog')).toHaveCount(1);
    await expect(statusMessage(page)).toContainText('Imported into Acme Product.');
    await expect(page.getByRole('dialog')).toHaveCount(0);
  });

  test('names a Space cannot hold stay behind, listed', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await harness(page, { importFolder: `${PARENT}/Old notes` });
    await menu(page, 'file.importFolder');
    const behind = dialog(page).getByRole('region', { name: 'Left behind' });
    await expect(behind).toContainText('Plan: Q4.md');
    await expect(behind).toContainText('Q3?');
    await expect(dialog(page)).toContainText('1 page');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(statusMessage(page)).toContainText('Imported into Acme Product.');
    await expect.poll(() => textOf(page, 'Old notes/Ideas.md')).toContain('# Ideas');
  });

  test('an empty folder can be imported into', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'file.newFolder');
    await page.getByRole('textbox', { name: 'Name' }).fill('Inbox');
    await page.keyboard.press('Enter');
    await expect(sidePane(page).locator('[data-path="Inbox"]')).toBeVisible();
    await menu(page, 'file.importFolder');
    await expect(dialog(page).locator('.bava-select-trigger')).toBeEnabled();
    await dialog(page).locator('.bava-select-trigger').click();
    await expect(page.locator('.bava-select-item[data-value="Inbox"]')).toBeVisible();
  });

  test('Import is not offered with no Space open', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'file.importFolder');
    await expect(dialog(page)).toHaveCount(0);
  });
});

// A page can show a picture from anywhere on the disk. It comes in only once
// the user agrees, in one question for them all.
test.describe('pictures from outside an import', () => {
  const BRIEF = `${PARENT}/From Sam/Brief.md`;
  const OUTSIDE = '/Users/you/Pictures/beach.png';
  const files = {
    [BRIEF]: '# Brief\n\n![own](own.png)\n\n![beach](../../Pictures/beach.png)\n\n![gone](../../Pictures/gone.png)\n',
    [`${PARENT}/From Sam/Again.md`]: '# Again\n\n![beach](../../Pictures/beach.png)\n',
    [`${PARENT}/From Sam/own.png`]: 'own',
    [OUTSIDE]: 'beach',
  };

  /** Imports the folder those pages are in, up to the question. */
  async function importFolder(page: Page, more: Record<string, string> = {}, links: Record<string, string> = {}, storage: Record<string, string> = {}) {
    await openApp(page, 'light', storage);
    await openSpace(page);
    await onDisk(page, { ...files, ...more }, { folder: `${PARENT}/From Sam` }, links);
    await menu(page, 'file.importFolder');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(question(page)).toBeVisible();
  }

  test('are named by where they are, each once, and copied in when the user agrees', async ({ page }) => {
    await importFolder(page);
    await expect(question(page).getByRole('listitem')).toHaveText([OUTSIDE]);
    expect(await media(page)).not.toContain('beach.png');
    await question(page).getByRole('button', { name: 'Copy in' }).click();
    await expect(statusMessage(page)).toContainText('Imported into Acme Product.');
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect.poll(() => textOf(page, 'From Sam/Brief.md')).toBe(
      '# Brief\n\n![own](../.bava/attachments/own.png)\n\n![beach](../.bava/attachments/beach.png)\n\n![gone](../../Pictures/gone.png)\n',
    );
    await expect.poll(() => textOf(page, 'From Sam/Again.md')).toContain('![beach](../.bava/attachments/beach.png)');
    expect(await media(page)).toContain('beach.png');
  });

  for (const [way, answer] of [
    ['Leave out', (page: Page) => question(page).getByRole('button', { name: 'Leave out' }).click()],
    [
      'Escape',
      async (page: Page) => {
        await personPace(page);
        await page.keyboard.press('Escape');
      },
    ],
  ] as const) {
    test(`stay out on ${way}, and the import is still finished`, async ({ page }) => {
      await importFolder(page);
      await answer(page);
      await expect(statusMessage(page)).toContainText('Imported into Acme Product.');
      await expect(page.getByRole('dialog')).toHaveCount(0);
      // What came with the folder works; the address leading out stays as written.
      await expect.poll(() => textOf(page, 'From Sam/Brief.md')).toBe(
        '# Brief\n\n![own](../.bava/attachments/own.png)\n\n![beach](../../Pictures/beach.png)\n\n![gone](../../Pictures/gone.png)\n',
      );
      expect(await media(page)).not.toContain('beach.png');
    });
  }

  // bava may be quit before the answer: only the pictures asked about wait for it.
  test('are the only ones that wait for the answer', async ({ page }) => {
    await importFolder(page);
    expect(await textOf(page, 'From Sam/Brief.md')).toBe(
      '# Brief\n\n![own](../.bava/attachments/own.png)\n\n![beach](../../Pictures/beach.png)\n\n![gone](../../Pictures/gone.png)\n',
    );
  });

  // The menu still works while an import copies and while its question is open.
  const recents = { 'bava.recents': JSON.stringify([{ path: `${PARENT}/Thesis`, kind: 'space', openedAt: Date.UTC(2026, 8, 20) }]) };
  async function openThesis(page: Page) {
    await emit(page, 'menu:command', { id: 'file.openRecent', arg: `${PARENT}/Thesis` });
    await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
  }
  /** Agrees, with something else open by now: all of it still goes to the Space imported into, and the message names that one. */
  async function goesToTheFirst(page: Page) {
    await question(page).getByRole('button', { name: 'Copy in' }).click();
    await expect(statusMessage(page)).toHaveText('Imported into Acme Product.');
    const brief = await textOf(page, 'From Sam/Brief.md');
    expect(brief).toContain('![own](../.bava/attachments/own.png)');
    expect(brief).toContain('![beach](../.bava/attachments/beach.png)');
    expect(await media(page)).toContain('beach.png');
  }

  for (const [what, leave] of [
    ['another Space', openThesis],
    ['a page in no Space', openLoosePage],
  ] as const) {
    test(`go to the Space imported into, with ${what} opened before the answer`, async ({ page }) => {
      await importFolder(page, {}, {}, recents);
      await anotherSpace(page, 'Thesis');
      await leave(page);
      await goesToTheFirst(page);
    });
  }

  test('go to the Space imported into, with another Space opened while it copies', async ({ page }) => {
    await openApp(page, 'light', recents);
    await openSpace(page);
    await anotherSpace(page, 'Thesis');
    await onDisk(page, files, { folder: `${PARENT}/From Sam` });
    await harness(page, { faults: { slowImport: 400 } });
    await menu(page, 'file.importFolder');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(dialog(page)).toContainText('Importing');
    await openThesis(page);
    await expect(question(page)).toHaveCount(0);
    await goesToTheFirst(page);
  });

  test('through a link in the picked folder are named by where it leads', async ({ page }) => {
    const scan = '/Users/you/Private/scan.png';
    await importFolder(page, { [scan]: 'scan', [`${PARENT}/From Sam/Scan.md`]: '# Scan\n\n![scan](link.png)\n' }, { [`${PARENT}/From Sam/link.png`]: scan });
    await expect(question(page).getByRole('listitem')).toHaveText([OUTSIDE, scan]);
    await question(page).getByRole('button', { name: 'Copy in' }).click();
    await expect.poll(() => textOf(page, 'From Sam/Scan.md')).toContain('![scan](../.bava/attachments/scan.png)');
  });

  test('in a long list are scrolled by the keys, the answers always in reach', async ({ page }) => {
    const many = Array.from({ length: 80 }, (_, i) => `/Users/you/Pictures/${i + 1}.png`);
    await importFolder(page, { ...Object.fromEntries(many.map((path) => [path, 'x'])), [`${PARENT}/From Sam/Many.md`]: many.map((path) => `![](${path.replace('/Users/you', '../..')})`).join('\n\n') });
    await expect(question(page).getByRole('listitem')).toHaveCount(81);
    await expect(question(page).getByRole('button', { name: 'Copy in' })).toBeInViewport({ ratio: 1 });
    await expect(question(page).getByRole('group', { name: 'Files outside the import' })).toBeFocused();
    await expect(question(page).getByText('/80.png')).not.toBeInViewport();
    await page.keyboard.press('End');
    await expect(question(page).getByText('/80.png')).toBeInViewport();
  });

  test('that are not there are not asked about', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await onDisk(page, { [`${PARENT}/Lone.md`]: '# Lone\n\n![gone](gone.png)\n' }, { files: [`${PARENT}/Lone.md`] });
    await menu(page, 'file.importFiles');
    await dialog(page).getByRole('button', { name: 'Import' }).click();
    await expect(statusMessage(page)).toContainText('Imported into Acme Product.');
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(await textOf(page, 'Lone.md')).toContain('![gone](gone.png)');
  });
});
