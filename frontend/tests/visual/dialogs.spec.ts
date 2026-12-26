import { expect, test, type Locator, type Page } from '@playwright/test';
import {
  PARENT,
  THEMES,
  canvasPane,
  shotPane,
  newSpaceFromSwitcher,
  emit,
  emptyTrash,
  imagesLoaded,
  menu,
  onDisk,
  openApp,
  openDialog,
  openExport,
  openPage,
  openSpace,
  restPointer,
  shot,
  shotDialog,
  shotFloating,
} from '../helpers';

for (const theme of THEMES) {
  test.describe(`dialogs, ${theme}`, () => {
    test('New Space', async ({ page }) => {
      await openApp(page, theme);
      await page.getByRole('button', { name: 'New Space' }).click();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'new-space', 'empty', theme));
    });

    // The search palette (File ▸ Search): before typing, with results, and with none.
    test('search', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'file.search');
      const palette = page.getByRole('dialog', { name: 'Search' });
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'search', 'empty', theme), palette);
      await palette.getByRole('searchbox', { name: 'Search' }).fill('launch');
      await expect(palette.getByRole('option').first()).toContainText('Launch plan');
      await shotDialog(page, shot('dialogs', 'search', 'results', theme), palette);
      await palette.getByRole('searchbox', { name: 'Search' }).fill('zzzz');
      await expect(palette).toContainText('No results');
      await shotDialog(page, shot('dialogs', 'search', 'none', theme), palette);
    });

    // The command palette (⇧⌘P): opened, after a command run from it so
    // Recent shows, and with words typed.
    test('command palette', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      const palette = page.getByRole('dialog', { name: 'Command Palette' });
      const field = palette.getByRole('searchbox', { name: 'Command Palette' });
      await menu(page, 'view.commandPalette');
      await field.fill('zoom fit');
      await page.keyboard.press('Enter');
      await expect(palette).toHaveCount(0);
      await menu(page, 'view.commandPalette');
      await expect(palette.locator('.group-title').first()).toHaveText('Recent');
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'palette', 'opened', theme), palette);
      await field.fill('zoom');
      await expect(palette.getByRole('option').first()).toContainText('Zoom In');
      await shotDialog(page, shot('dialogs', 'palette', 'typed', theme), palette);
    });

    // Export a page as a PDF, its first sheet previewed, and as a Markdown
    // zip; the whole Space as a zip.
    test('export a page as a PDF', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await menu(page, 'file.exportPage');
      const dialog = page.getByRole('dialog', { name: 'Export page' });
      await expect(dialog.getByRole('button', { name: 'Export PDF' })).toBeEnabled();
      await expect(dialog.frameLocator('iframe').locator('h1').first()).toBeVisible();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-page', 'pdf', theme), dialog);
    });

    /** Picks an option from one of a dialog's dropdowns. */
    async function chooseFrom(page: Page, dialog: Locator, name: string, option: string) {
      await dialog.getByRole('combobox', { name }).click();
      await page.locator('.bava-select-content').filter({ visible: true }).getByRole('option', { name: option }).click();
    }

    test('export a page as a PDF, Custom paper and margins, dark', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await menu(page, 'file.exportPage');
      const dialog = page.getByRole('dialog', { name: 'Export page' });
      await expect(dialog.getByRole('button', { name: 'Export PDF' })).toBeEnabled();
      await chooseFrom(page, dialog, 'Paper', 'Custom');
      await chooseFrom(page, dialog, 'Margins', 'Custom');
      await dialog.locator('[data-part="item"]', { hasText: 'Dark' }).click();
      await expect(dialog.locator('input[aria-label="Width"]')).toBeVisible();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-page', 'pdf-custom', theme), dialog);
    });

    test('export a page as a zip', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await menu(page, 'file.exportPage');
      const dialog = page.getByRole('dialog', { name: 'Export page' });
      await dialog.locator('[data-part="item"]', { hasText: 'Markdown zip' }).click();
      await expect(dialog).toContainText('Launch plan');
      await expect(dialog.getByRole('button', { name: 'Export zip' })).toBeEnabled();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-page', 'zip', theme), dialog);
    });

    test('export the Space as a PDF', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'file.exportSpace');
      const dialog = page.getByRole('dialog', { name: 'Export Space' });
      await expect(dialog.frameLocator('iframe').locator('.bava-print')).toBeVisible();
      await expect(dialog.getByRole('button', { name: 'Export PDF' })).toBeEnabled();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-space', 'pdf', theme), dialog);
    });

    test('export the Space', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'file.exportSpace');
      const dialog = page.getByRole('dialog', { name: 'Export Space' });
      await dialog.locator('[data-part="item"]', { hasText: 'Markdown zip' }).click();
      await expect(dialog).toContainText('Settings');
      await expect(dialog.getByRole('button', { name: 'Export zip' })).toBeEnabled();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-space', 'zip', theme), dialog);
    });

    // Held at its first file, so the count reads the same every run.
    test('writing the Space as a zip', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.evaluate(() => Object.assign((window as unknown as { __bava: { fakes: { harness: { faults: object } } } }).__bava.fakes.harness.faults, { slowZip: 600000 }));
      await menu(page, 'file.exportSpace');
      const dialog = page.getByRole('dialog', { name: 'Export Space' });
      await dialog.locator('[data-part="item"]', { hasText: 'Markdown zip' }).click();
      await dialog.getByRole('button', { name: 'Export zip' }).click();
      await expect(dialog).toContainText('Writing 0 of');
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-space', 'writing', theme), dialog);
    });

    test('printing the Space', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.evaluate(() => Object.assign((window as unknown as { __bava: { fakes: { harness: { faults: object } } } }).__bava.fakes.harness.faults, { slowPrint: 600000 }));
      await menu(page, 'file.exportSpace');
      const dialog = page.getByRole('dialog', { name: 'Export Space' });
      await expect(dialog.frameLocator('iframe').locator('.bava-print')).toBeVisible();
      await dialog.getByRole('button', { name: 'Export PDF' }).click();
      await expect(dialog).toContainText('Printing');
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export-space', 'printing', theme), dialog);
    });

    // Importing a folder a second time: it comes in numbered to keep both.
    test('import a folder', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'file.importFolder');
      const dialog = page.getByRole('dialog', { name: 'Import' });
      await dialog.getByRole('button', { name: 'Import' }).click();
      await expect(dialog).toHaveCount(0);
      await menu(page, 'file.importFolder');
      await expect(dialog).toContainText('Renamed to keep both');
      await expect(dialog.getByRole('button', { name: 'Import' })).toBeEnabled();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'import', 'renamed', theme), dialog);
    });

    // A folder holding names a Space cannot hold: they are listed as left behind.
    test('import, some left behind', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.evaluate((folder) => Object.assign((window as unknown as { __bava: { fakes: { harness: object } } }).__bava.fakes.harness, { importFolder: folder }), `${PARENT}/Old notes`);
      await menu(page, 'file.importFolder');
      const dialog = page.getByRole('dialog', { name: 'Import' });
      await expect(dialog).toContainText('Left behind');
      await expect(dialog.getByRole('button', { name: 'Import' })).toBeEnabled();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'import', 'left-behind', theme), dialog);
    });

    // What an import's pages show from outside what was picked, asked about once.
    test('import, files from outside', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      const pictures = ['/Users/you/Pictures/beach.png', '/Users/you/Documents/Clients/Northwind Traders/Brand guidelines 2026/Photography/Office, front.jpg', '/Users/you/Movies/demo.mp4'];
      const shown = pictures.map((path) => `![](<../../../..${path}>)`).join('\n\n');
      await onDisk(page, { ...Object.fromEntries(pictures.map((path) => [path, 'x'])), [`${PARENT}/From Sam/Brief.md`]: shown }, { folder: `${PARENT}/From Sam` });
      await menu(page, 'file.importFolder');
      await page.getByRole('dialog', { name: 'Import', exact: true }).getByRole('button', { name: 'Import' }).click();
      const question = page.getByRole('dialog', { name: 'Copy in files from outside the import?' });
      await expect(question.getByRole('listitem')).toHaveText(pictures);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'import', 'outside', theme), question);
    });

    // Held at its first item, so the count reads the same every run.
    test('importing', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.evaluate(() => Object.assign((window as unknown as { __bava: { fakes: { harness: { faults: object } } } }).__bava.fakes.harness.faults, { slowImport: 600000 }));
      await menu(page, 'file.importFolder');
      const dialog = page.getByRole('dialog', { name: 'Import' });
      await dialog.getByRole('button', { name: 'Import' }).click();
      await expect(dialog).toContainText('Importing 0 of');
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'import', 'importing', theme), dialog);
    });

    // Find on the Canvas: every match outlined, the current one chosen.
    test('find on the Canvas', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Engineering/Architecture.md');
      await menu(page, 'view.canvas');
      await menu(page, 'edit.find');
      const find = canvasPane(page).getByRole('search', { name: 'Find on canvas' });
      await find.getByRole('searchbox', { name: 'Find' }).fill('e');
      await expect(find).toContainText('1 of');
      await restPointer(page);
      await shotPane(canvasPane(page), shot('dialogs', 'find', 'canvas', theme));
    });

    test('Space settings', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'file.spaceSettings');
      // It opens on the name, not on its close button.
      await expect(page.locator('#space-name')).toBeFocused();
      await shotDialog(page, shot('dialogs', 'space-settings', 'default', theme));
    });

    test('the Trash, with items', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'space.trash');
      await expect(openDialog(page).locator('li.item')).toHaveCount(2);
      // It opens on the search field, never on Empty Trash.
      await expect(openDialog(page).locator('input[type="search"]')).toBeFocused();
      await shotDialog(page, shot('dialogs', 'trash', 'with-items', theme));
    });

    test('the Tags dialog: a rename refused, three selected', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Tags' }).click();
      const dialog = page.getByRole('dialog', { name: 'Tags' });
      for (const tag of ['design', 'q4', 'road-map']) await dialog.getByRole('checkbox', { name: `Select ${tag}` }).check();
      await dialog.getByRole('button', { name: 'Rename launch' }).click();
      await dialog.getByRole('textbox', { name: 'New name for launch' }).fill('q4');
      await page.keyboard.press('Enter');
      await expect(dialog.getByRole('alert')).toContainText('q4 is already a tag');
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'tags', 'managing', theme), dialog);
      await page.keyboard.press('Escape');
      await dialog.getByRole('button', { name: 'Delete 3 tags' }).click();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'tags', 'delete-asked', theme), page.getByRole('dialog', { name: /Delete/ }).or(page.getByRole('alertdialog')));
    });

    test('a tag\'s menu, open inside the Tags dialog', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Tags' }).click();
      const dialog = page.getByRole('dialog', { name: 'Tags' });
      await dialog.getByRole('button', { name: 'More for launch' }).click();
      const menu = page.locator('.bava-menu').filter({ visible: true });
      await expect(menu).toBeFocused();
      await menu.getByRole('menuitem', { name: 'Merge into' }).hover();
      await expect(page.getByRole('menuitem', { name: 'q4' })).toBeVisible();
      await restPointer(page);
      // The menu and its submenu reach past the dialog's edge: framed on them, not the dialog.
      await shotFloating(page, dialog.getByRole('button', { name: 'More for launch' }), page.locator('.bava-menu').filter({ visible: true }), shot('dialogs', 'tags', 'row-menu', theme));
    });

    test('the Media dialog\'s Type list, open', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.getByRole('button', { name: 'Open Media' }).click();
      const type = openDialog(page).getByRole('combobox', { name: 'Type' });
      await type.click();
      const list = page.locator('.bava-select-content').filter({ visible: true });
      await list.getByRole('option', { name: 'Images', exact: true }).hover();
      await shotFloating(page, type, list, shot('dialogs', 'media', 'type-list', theme));
    });

    test('the Templates dialog', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Templates' }).click();
      const dialog = page.getByRole('dialog', { name: 'Templates' });
      await expect(dialog.locator('.templates-list .name')).toHaveText(['Weekly sync', 'Bug report']);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'templates', 'list', theme), dialog);
    });

    test('Save as template', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await page.getByRole('button', { name: 'Page menu' }).click();
      await page.getByRole('menuitem', { name: 'Save as template' }).click();
      const dialog = page.getByRole('dialog', { name: 'Save as template' });
      await dialog.getByRole('button', { name: 'Meetings' }).click();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'save-template', 'group-chosen', theme), dialog);
    });

    test('the Media dialog', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.getByRole('button', { name: 'Open Media' }).click();
      const dialog = openDialog(page);
      await expect(dialog.locator('.media-item')).toHaveCount(9);
      // Which pages use each file is read from the pages: Unused follows.
      await expect(dialog.locator('.media-item').filter({ hasText: 'Unused' })).toHaveCount(2);
      await imagesLoaded(dialog);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'media', 'grid', theme));
      await dialog.locator('[data-name="logo.png"]').click();
      await restPointer(page);
      await expect(dialog.locator('.media-used-by button')).toHaveText(['Media']);
      await shotDialog(page, shot('dialogs', 'media', 'chosen', theme));
      await dialog.getByText('List', { exact: true }).click();
      await dialog.getByRole('combobox', { name: 'Type' }).click();
      await page.locator('.bava-select-content').getByRole('option', { name: 'Unused', exact: true }).click();
      await restPointer(page);
      await expect(dialog.locator('.media-item')).toHaveCount(2);
      await shotDialog(page, shot('dialogs', 'media', 'unused-list', theme));
    });

    test('deleting a file pages use asks first', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.getByRole('button', { name: 'Open Media' }).click();
      await expect(openDialog(page).locator('.media-item').filter({ hasText: 'Unused' })).toHaveCount(2);
      // Every thumbnail drawn first: one that loads late repaints the dialog under the question.
      await imagesLoaded(openDialog(page));
      await openDialog(page).locator('[data-name="logo.png"]').click();
      await openDialog(page).getByRole('button', { name: 'Delete', exact: true }).click();
      const confirm = openDialog(page).filter({ hasText: 'Delete “logo.png”?' });
      await expect(confirm).toBeVisible();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'media', 'confirm-delete', theme), confirm);
    });

    test('unused files moved to the Trash, and listed there', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.getByRole('button', { name: 'Open Media' }).click();
      await expect(openDialog(page).locator('.media-item').filter({ hasText: 'Unused' })).toHaveCount(2);
      await page.getByRole('button', { name: 'Move unused to Trash' }).click();
      await expect(page.getByText('Move 2 unused files to the Trash?')).toBeVisible();
      await page.getByRole('button', { name: 'Move unused to Trash' }).last().click();
      await expect(openDialog(page).locator('.media-item')).toHaveCount(7);
      await page.keyboard.press('Escape');
      await expect(page.getByRole('dialog', { name: 'Media' })).toBeHidden();
      await menu(page, 'space.trash');
      await expect(openDialog(page).locator('li.item')).toHaveCount(4);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'trash', 'with-attachments', theme));
    });

    test('the Trash, empty', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await emptyTrash(page);
      await menu(page, 'space.trash');
      await expect(openDialog(page).locator('li.item')).toHaveCount(0);
      await shotDialog(page, shot('dialogs', 'trash', 'empty', theme));
    });

    test('confirming a delete from the Trash', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'space.trash');
      await openDialog(page).locator('li.item').first().hover();
      await page.getByRole('button', { name: /^Delete Q3 retro$/ }).click();
      const confirm = openDialog(page).filter({ hasText: 'for good?' });
      await expect(confirm).toBeVisible();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'confirm', 'delete-forever', theme), confirm);
    });

    test('Keyboard shortcuts', async ({ page }) => {
      await openApp(page, theme);
      await menu(page, 'help.shortcuts');
      // Every group within the dialog's width: more than three columns hold
      // flows down, to be scrolled to, never off to the side.
      const dialog = page.getByRole('dialog', { name: 'Keyboard shortcuts' });
      const frame = (await dialog.boundingBox())!;
      const headings = dialog.locator('.heading');
      await expect(headings.filter({ hasText: 'Canvas: Tools' })).toHaveCount(1);
      for (const box of await headings.evaluateAll((all) => all.map((h) => h.getBoundingClientRect().toJSON() as DOMRect))) {
        expect(box.x).toBeGreaterThanOrEqual(frame.x);
        expect(box.x + box.width).toBeLessThanOrEqual(frame.x + frame.width);
      }
      await shotDialog(page, shot('dialogs', 'shortcuts', 'default', theme));
    });

    test('About', async ({ page }) => {
      await openApp(page, theme);
      await menu(page, 'help.about');
      await expect(openDialog(page)).toContainText('Version 1.0.0');
      await shotDialog(page, shot('dialogs', 'about', 'default', theme));
    });

    // The list itself changes with every package: its first lines, NOTICE, do not.
    test('Licences', async ({ page }) => {
      await openApp(page, theme);
      await menu(page, 'help.about');
      await openDialog(page).getByRole('button', { name: 'Licences' }).click();
      await expect(page.locator('[data-licences]')).toContainText('Licensed under the Apache License');
      // About is on its way out, and still there for a moment.
      await shotDialog(page, shot('dialogs', 'licences', 'default', theme), page.getByRole('dialog', { name: 'Licences' }));
    });

    test('an unexpected error', async ({ page }) => {
      await openApp(page, theme);
      await emit(page, 'app:error', { id: 'e-7f3a91', kind: 'panic' });
      await shotDialog(page, shot('dialogs', 'error', 'with-details', theme));
    });

    test('Export', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Engineering/Architecture.md');
      await menu(page, 'file.export');
      await expect(openDialog(page)).toBeVisible();
      // The preview fits its frame whole: nothing cut off at an edge.
      const fits = await page.evaluate(() => {
        const frame = document.querySelector('.preview-frame')!.getBoundingClientRect();
        const svg = document.querySelector('.bava-export-preview svg')!.getBoundingClientRect();
        return svg.top >= frame.top - 0.5 && svg.bottom <= frame.bottom + 0.5 && svg.left >= frame.left - 0.5 && svg.right <= frame.right + 0.5;
      });
      expect(fits).toBe(true);
      // Nothing is selected, so Only selected is off and drawn faded.
      const onlySelected = openDialog(page).locator('.bava-toggle', { hasText: 'Only selected' });
      await expect(onlySelected).toHaveAttribute('data-disabled', '');
      await expect.poll(() => onlySelected.locator('.bava-toggle-track').evaluate((track) => getComputedStyle(track).opacity)).not.toBe('1');
      await shotDialog(page, shot('dialogs', 'export', 'canvas', theme));
    });

    test('D2 diagram', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Engineering/Architecture.md');
      await menu(page, 'insert.d2Diagram');
      await expect(openDialog(page)).toBeVisible();
      // The dialog opens with the code in focus: pictured once it is there.
      await expect(openDialog(page).locator('.cm-content')).toBeFocused();
      // The editor follows the theme: its gutter and current line are no
      // lighter than the page in dark, no darker in light.
      const shades = await page.evaluate(() => {
        const lum = (el: Element | null) => {
          const [r, g, b] = (getComputedStyle(el!).backgroundColor.match(/[\d.]+/g) ?? ['0', '0', '0']).map(Number);
          const alpha = Number(getComputedStyle(el!).backgroundColor.match(/[\d.]+/g)?.[3] ?? 1);
          return { lum: (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255, alpha };
        };
        const parts = ['.cm-gutters', '.cm-activeLine', '.cm-activeLineGutter'];
        return parts
          .map((part) => document.querySelector(`.bava-dialog-content ${part}`))
          .filter((el): el is Element => el !== null)
          .map((el) => ({ part: el.className, ...lum(el) }));
      });
      expect(shades.length).toBeGreaterThan(0);
      for (const shade of shades) {
        if (shade.alpha > 0.5) expect(theme === 'dark' ? shade.lum < 0.35 : shade.lum > 0.65).toBe(true);
      }
      await shotDialog(page, shot('dialogs', 'd2-diagram', 'empty', theme));
    });
  });

  test.describe(`unexpected errors, ${theme}`, () => {
    test('the last session closed unexpectedly, with no log', async ({ page }) => {
      await openApp(page, theme, {}, { notices: [{ kind: 'unexpectedExit', session: '' }] });
      await expect(openDialog(page)).toContainText('bava closed unexpectedly');
      // Nothing to copy: no details, and no button for them.
      await expect(openDialog(page).getByRole('button', { name: 'Copy details' })).toHaveCount(0);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'error', 'unexpected-exit-no-log', theme));
    });

  });

  test.describe(`dialogs in each state, ${theme}`, () => {
    test('New Space with a name taken', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await newSpaceFromSwitcher(page);
      await openDialog(page).getByRole('textbox').fill('Acme Product');
      await openDialog(page).getByRole('button', { name: 'Create' }).click();
      // Told under the name, in the dialog, which stays with what was typed to try another.
      await expect(openDialog(page).getByRole('alert')).toHaveText('Something with that name is already there.');
      await expect(openDialog(page).getByRole('textbox')).toHaveAttribute('aria-invalid', 'true');
      await expect(openDialog(page).getByRole('textbox')).toHaveValue('Acme Product');
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'new-space', 'name-taken', theme));
    });

    test('D2 diagram with code D2 cannot read', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Engineering/Architecture.md');
      await menu(page, 'insert.d2Diagram');
      const code = openDialog(page).locator('.cm-content');
      await expect(code).toBeFocused();
      // The preview the dialog opens with stays beside the error: waited for,
      // as a fast machine would have replaced the code before it was drawn.
      await expect(openDialog(page).locator('.bava-d2-diagram-preview svg').first()).toBeVisible();
      await page.keyboard.press('ControlOrMeta+a');
      // In one go, as a paste: typed, the editor would close the brace.
      await page.keyboard.insertText('api -> db\ndb: {\n  shape: cylinder\n');
      await expect(openDialog(page).locator('.errors li')).toHaveText(['maps must be terminated with }'].map((text) => new RegExp(text)));
      await expect(openDialog(page).getByRole('button', { name: 'Insert' })).toBeDisabled();
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'd2-diagram', 'error', theme));
    });

    test('Export with no background', async ({ page }) => {
      const dialog = await openExport(page, theme);
      await dialog.getByText('Background', { exact: true }).click();
      await expect(dialog.getByRole('checkbox', { name: 'Background' })).not.toBeChecked();
      // A press on the label rings nothing: the ring is for the keyboard.
      await expect(dialog.locator('.bava-toggle:has(input:focus-visible)')).toHaveCount(0);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export', 'no-background', theme));
    });

    test('Export in dark', async ({ page }) => {
      const dialog = await openExport(page, theme);
      await dialog.getByText('Dark mode', { exact: true }).click();
      await expect(dialog.getByRole('checkbox', { name: 'Dark mode' })).toBeChecked();
      // A press on the label rings nothing: the ring is for the keyboard.
      await expect(dialog.locator('.bava-toggle:has(input:focus-visible)')).toHaveCount(0);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export', 'dark-mode', theme));
    });

    test('Export with something selected', async ({ page }) => {
      const dialog = await openExport(page, theme, true);
      const only = dialog.getByRole('checkbox', { name: 'Only selected' });
      await expect(only).toBeEnabled();
      await expect(only).not.toBeChecked();
      await restPointer(page);
      await dialog.getByText('Only selected', { exact: true }).click();
      await expect(only).toBeChecked();
      await expect(dialog.locator('.bava-toggle:has(input:focus-visible)')).toHaveCount(0);
      await restPointer(page);
      await shotDialog(page, shot('dialogs', 'export', 'only-selected', theme));
    });

    test('renaming a file in Media, and a name another file has', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.getByRole('button', { name: 'Open Media' }).click();
      const dialog = openDialog(page);
      await imagesLoaded(dialog);
      await dialog.locator('[data-name="logo.png"]').click();
      await dialog.getByRole('button', { name: 'Rename' }).click();
      const field = dialog.locator('.media-rename');
      await expect(field).toBeFocused();
      await expect(field).toHaveValue('logo');
      await restPointer(page);
      await imagesLoaded(dialog);
      await shotDialog(page, shot('dialogs', 'media', 'renaming', theme));
      await field.fill('landscape');
      await field.press('Enter');
      // Told under the field, which stays open with the name to try another.
      await expect(dialog.getByRole('alert')).toHaveText('Something with that name is already there.');
      await expect(field).toHaveAttribute('aria-invalid', 'true');
      await expect(field).toHaveValue('landscape');
      await expect(dialog.locator('[data-name="logo.png"]')).toBeVisible();
      await restPointer(page);
      await imagesLoaded(dialog);
    });

  });
}
