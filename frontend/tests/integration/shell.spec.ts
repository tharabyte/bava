import { expect, test, type Page } from '@playwright/test';
import { SPACE, caretOnWord, emit, fault, imagesLoaded, menu, openApp, openDialog, openDocument, openPage, openSpace, restPointer, sidePane, statusBar, statusMessage } from '../helpers';

/** Autosave a moment after typing stops, as a person may have set it. */
const AUTOSAVE = { settings: { autosave: 'afterDelay', autosaveDelayMs: 200 } };

// The window's behaviour: the split between Files and Media dragged, and the
// status bar's notice for each thing that can go wrong.

test.describe('the window', () => {
  test('the split between Files and Media, dragged and let go', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await imagesLoaded(sidePane(page));
    const handle = sidePane(page).locator('.bava-splitter-handle');
    const media = sidePane(page).locator('.bava-splitter-panel').last();
    const before = (await media.boundingBox())!.height;
    const box = (await handle.boundingBox())!;
    // The line is one pixel high, and the pointer finds it a few pixels
    // either side: the press is two pixels below it. The drag moves by the
    // same 120 pixels, so it ends where a press on the line would.
    const press = box.y + 2;
    await page.mouse.move(box.x + box.width / 2, press);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width / 2, press - 120, { steps: 6 });
    await expect(handle).toHaveAttribute('data-dragging', '');
    await expect.poll(async () => (await media.boundingBox())!.height).toBeGreaterThan(before + 100);
    await page.mouse.up();
    await expect(handle).not.toHaveAttribute('data-dragging', '');
    await restPointer(page);
    await imagesLoaded(sidePane(page));
  });

  // The one thing sent anywhere is the address, to the user's own browser.
  test('Report Issue opens a new issue in the browser, naming the version and the system', async ({ page }) => {
    await openApp(page, 'light');
    // How the runtime asks the system to open an address: its Browser object, by number.
    const asked = page.waitForRequest((request) => (request.postDataJSON() as { object?: number } | null)?.object === 9);
    await menu(page, 'help.reportIssue');
    const { url } = ((await asked).postDataJSON() as { args: { url: string } }).args;
    expect(url).toContain('https://github.com/tharabyte/bava/issues/new?body=');
    const body = new URL(url).searchParams.get('body');
    expect(body).toContain('Version: 1.0.0');
    expect(body).toContain('darwin 26.1 (arm64)');
  });

  test('About opens the licences, which the keys scroll to their end', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'help.about');
    // Enter closes it, as it does any other notice.
    await expect(openDialog(page).getByRole('button', { name: 'Close' })).toBeFocused();
    await openDialog(page).getByRole('button', { name: 'Licences' }).click();
    const list = page.locator('[data-licences]');
    // NOTICE first, a package of the Go side, one of the window's, then the logos.
    for (const words of ['Copyright 2026 tharabyte', 'github.com/d2lang/d2 ', 'prosemirror-model ', 'Logos with licences of their own']) await expect(list).toContainText(words);
    await list.focus();
    await page.keyboard.press('End');
    await expect.poll(() => list.evaluate((el) => el.scrollHeight - el.clientHeight - el.scrollTop)).toBeLessThan(2);
    await page.keyboard.press('Escape');
    await expect(list).toHaveCount(0);
  });

  test("the Space's page order could not be read: started afresh, the old file named", async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    // Another Space's file says nothing here.
    await emit(page, 'space:fileSetAside', { root: '/elsewhere', name: 'space.json.unreadable-2026-12-06-101500' });
    await emit(page, 'space:fileSetAside', { root: SPACE, name: 'space.json.unreadable-2026-12-06-101500' });
    await expect(statusMessage(page)).toHaveText(
      "This Space's page order could not be read, so it starts afresh. The old file is kept as space.json.unreadable-2026-12-06-101500 in .bava.",
    );
  });

  test('autosave paused: the file changed on disk', async ({ page }) => {
    await openApp(page, 'light', {}, AUTOSAVE);
    await openPage(page, 'Marketing/Launch plan.md');
    await fault(page, 'changedOnDisk', true);
    await caretOnWord(page, 'thousand');
    await page.keyboard.type('s');
    await expect(statusMessage(page)).toHaveText('Autosave paused: file changed on disk. Save to decide.');
    await expect(page.locator('header .state')).toHaveText('unsaved');
  });

  test('Reload in the conflict prompt takes the disk version and autosave goes on', async ({ page }) => {
    await openApp(page, 'light', {}, AUTOSAVE);
    await openPage(page, 'Marketing/Launch plan.md');
    await fault(page, 'changedOnDisk', true);
    await caretOnWord(page, 'thousand');
    await page.keyboard.type('s');
    await expect(statusMessage(page)).toHaveText('Autosave paused: file changed on disk. Save to decide.');
    await menu(page, 'file.save');
    await openDialog(page).getByRole('button', { name: 'Reload from disk' }).click();
    await expect(statusBar(page)).not.toContainText('Autosave paused');
    await fault(page, 'changedOnDisk', false);
    await caretOnWord(page, 'thousand');
    await page.keyboard.type('s');
    await expect(page.locator('header .state')).not.toHaveText('unsaved');
  });

  test('autosave paused: the last save failed', async ({ page }) => {
    await openApp(page, 'light', {}, AUTOSAVE);
    await openPage(page, 'Marketing/Launch plan.md');
    await fault(page, 'saveFails', true);
    await caretOnWord(page, 'thousand');
    await page.keyboard.type('s');
    await expect(statusMessage(page)).toHaveText('Autosave paused: the last save failed. Save to retry.');
  });

  test('the settings could not be read', async ({ page }) => {
    await openApp(page, 'light', {}, { failSettings: true });
    await expect(statusMessage(page)).toHaveText('Settings could not be read; changes will not be saved.');
  });

  test('a setting could not be saved', async ({ page }) => {
    await openDocument(page, 'light', 'Marketing/Launch plan.md');
    await fault(page, 'settingsSaveFails', true);
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'Canvas' }).click();
    await openDialog(page).getByRole('radiogroup').last().getByText('On', { exact: true }).click();
    await page.keyboard.press('Escape');
    await expect(openDialog(page)).toHaveCount(0);
    await expect(statusMessage(page)).toHaveText('That setting could not be saved.');
  });

  test('a name Go refuses', async ({ page }) => {
    await openApp(page, 'light');
    await openPage(page, 'Marketing/Launch plan.md');
    await menu(page, 'file.new');
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await field.fill('Brand guide');
    await field.press('Enter');
    await expect(statusMessage(page)).toHaveText('Something with that name is already there.');
  });
});

// Quitting or closing the window with work not saved: Go refuses and sends
// `app:quit`; the page settles the work, then says quit.
test.describe('quitting with unsaved work', () => {
  type QuitHarness = { __bava: { fakes: { harness: { quits: number; stays: number; unsaved: boolean } } } };
  type LooseHarness = { __bava: { fakes: { harness: { fileToOpen: string } } } };
  const stays = (page: Page) => page.evaluate(() => (window as unknown as QuitHarness).__bava.fakes.harness.stays);
  const quits = (page: Page) => page.evaluate(() => (window as unknown as QuitHarness).__bava.fakes.harness.quits);
  const unsaved = (page: Page) => page.evaluate(() => (window as unknown as QuitHarness).__bava.fakes.harness.unsaved);

  async function typeOnAPage(page: Page, boot = {}) {
    await openApp(page, 'light', {}, boot);
    await openPage(page, 'Marketing/Launch plan.md');
    await caretOnWord(page, 'thousand');
    await page.keyboard.type('s');
    await expect(page.locator('header .state')).toHaveText('unsaved');
  }

  test('Go is told when work is unsaved, and when it is saved again', async ({ page }) => {
    await typeOnAPage(page);
    await expect.poll(() => unsaved(page)).toBe(true);
    await menu(page, 'file.save');
    await expect.poll(() => unsaved(page)).toBe(false);
  });

  test('asks first, and Cancel keeps bava open', async ({ page }) => {
    await typeOnAPage(page);
    await emit(page, 'app:quit', null);
    await expect(openDialog(page)).toContainText('Unsaved changes');
    await openDialog(page).getByRole('button', { name: 'Cancel' }).click();
    await expect(openDialog(page)).toHaveCount(0);
    expect(await quits(page)).toBe(0);
    await expect(page.locator('header .state')).toHaveText('unsaved');
  });

  test('Discard quits without saving', async ({ page }) => {
    await typeOnAPage(page);
    await emit(page, 'app:quit', null);
    await openDialog(page).getByRole('button', { name: 'Discard' }).click();
    await expect.poll(() => quits(page)).toBe(1);
    await expect(page.locator('header .state')).toHaveText('unsaved');
  });

  test('Save saves, then quits', async ({ page }) => {
    await typeOnAPage(page);
    await emit(page, 'app:quit', null);
    await openDialog(page).getByRole('button', { name: 'Save' }).click();
    await expect.poll(() => quits(page)).toBe(1);
    await expect(page.locator('header .state')).not.toHaveText('unsaved');
  });

  test('with autosave on, a page with a file is saved without asking', async ({ page }) => {
    await typeOnAPage(page, { settings: { autosave: 'afterDelay', autosaveDelayMs: 60_000 } });
    await emit(page, 'app:quit', null);
    await expect.poll(() => quits(page)).toBe(1);
    await expect(openDialog(page)).toHaveCount(0);
    await expect(page.locator('header .state')).not.toHaveText('unsaved');
  });

  test('Cancel tells Go bava stays open', async ({ page }) => {
    await typeOnAPage(page);
    await emit(page, 'app:quit', null);
    await openDialog(page).getByRole('button', { name: 'Cancel' }).click();
    await expect.poll(() => stays(page)).toBe(1);
  });

  // Another question taking the prompt's place left the quit waiting for
  // ever, and the next quit went ahead without asking.
  test('a question asked over the quit question cancels it, and the next quit asks again', async ({ page }) => {
    await typeOnAPage(page);
    await emit(page, 'app:quit', null);
    await expect(openDialog(page)).toContainText('Unsaved changes');
    await page.evaluate(() => Object.assign((window as unknown as LooseHarness).__bava.fakes.harness, { fileToOpen: '/Users/you/Documents/Notes.md' }));
    await menu(page, 'file.open');
    await expect.poll(() => stays(page)).toBe(1);
    await expect(openDialog(page)).toContainText('Unsaved changes');
    await openDialog(page).getByRole('button', { name: 'Cancel' }).click();
    await expect(openDialog(page)).toHaveCount(0);
    await emit(page, 'app:quit', null);
    await expect(openDialog(page)).toContainText('Unsaved changes');
    expect(await quits(page)).toBe(0);
  });

  test('quitting again while it asks quits anyway', async ({ page }) => {
    await typeOnAPage(page);
    await emit(page, 'app:quit', null);
    await expect(openDialog(page)).toContainText('Unsaved changes');
    await emit(page, 'app:quit', null);
    await expect.poll(() => quits(page)).toBe(1);
  });
});
