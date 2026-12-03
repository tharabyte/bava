import { expect, test } from '@playwright/test';
import {
  THEMES,
  emit,
  fault,
  imagesLoaded,
  menu,
  openApp,
  openAtLaunch,
  openDialog,
  openLoosePage,
  openPage,
  openSpace,
  restPointer,
  shot,
  shotPane,
  sidePane,
  statusBar,
  statusMessage,
} from '../helpers';

for (const theme of THEMES) {
  test.describe(`the main window, ${theme}`, () => {
    test('a Space open, a page in Both', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await restPointer(page);
      await imagesLoaded(sidePane(page));
      await expect(page.locator('[data-side="document"]')).toBeVisible();
      await expect(page.locator("[data-side='canvas']")).toBeVisible();
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'both', theme));
    });

    test('a template being edited, under its bar', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Templates' }).click();
      await page.getByRole('dialog', { name: 'Templates' }).getByRole('button', { name: 'Edit Weekly sync' }).click();
      await expect(page.locator('.template-bar')).toContainText('Meetings / Weekly sync');
      await restPointer(page);
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'template', theme));
    });

    test('the Document view', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await menu(page, 'view.document');
      await restPointer(page);
      await imagesLoaded(sidePane(page));
      await expect(page.locator("[data-side='canvas']")).toBeHidden();
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'document', theme));
    });

    test('the Canvas view, with shapes on the dot grid', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Engineering/Architecture.md');
      await menu(page, 'view.canvas');
      await restPointer(page);
      await imagesLoaded(sidePane(page));
      // The scene is in: three shapes and an arrow.
      await expect(page.locator('.canvas-region')).toHaveAttribute('data-elements', '4');
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'canvas', theme));
    });

    test('no page open in a Space', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await restPointer(page);
      await imagesLoaded(sidePane(page));
      await expect(page.getByText('Pick a page in Files, or make a new one.')).toBeVisible();
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'no-page', theme));
    });

    test('the Files pane hidden and the AI pane shown', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await menu(page, 'view.files');
      await menu(page, 'view.ai');
      await restPointer(page);
      await expect(sidePane(page)).toHaveCount(0);
      await expect(page.locator('.region-ai')).toBeVisible();
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'ai-no-files', theme));
    });

    test('a page opened on its own, in no Space', async ({ page }) => {
      await openApp(page, theme);
      await openLoosePage(page);
      await restPointer(page);
      await expect(sidePane(page).getByRole('button', { name: 'Open folder as Space' })).toBeVisible();
      await expect(page).toHaveScreenshot(shot('shell', 'main', 'loose-page', theme));
    });

    test('the splash at launch', async ({ page }) => {
      await openAtLaunch(page, theme);
      await expect(page.locator('[data-part="splash"] .status')).toHaveText('Starting');
      // Nothing behind it takes focus or a click while it covers the window.
      await expect(page.locator('.app')).toHaveAttribute('inert', '');
      await expect(page).toHaveScreenshot(shot('shell', 'splash', 'launch', theme));
    });

    test('a pane that failed to draw', async ({ page }) => {
      await openApp(page, theme);
      await fault(page, 'undrawable', '');
      await menu(page, 'file.openSpace');
      const failed = sidePane(page).getByRole('alert');
      await expect(failed).toContainText('This panel hit a problem');
      await expect(failed).toContainText('The Files panel stopped working');
      // Only that pane: the rest of the window carries on.
      await expect(page.getByText('Pick a page in Files, or make a new one.')).toBeVisible();
      await restPointer(page);
      await shotPane(sidePane(page), shot('shell', 'pane', 'failed', theme));
    });
  });

  test.describe(`status notices, ${theme}`, () => {
    test('another unexpected error, after the first was shown', async ({ page }) => {
      await openApp(page, theme);
      await openPage(page, 'Marketing/Launch plan.md');
      await emit(page, 'app:error', { id: 'e-7f3a91', kind: 'panic' });
      await openDialog(page).getByRole('button', { name: 'Close' }).click();
      await expect(openDialog(page)).toHaveCount(0);
      await emit(page, 'app:error', { id: 'e-7f3a92', kind: 'panic' });
      await expect(statusMessage(page)).toHaveText('Another error was logged. Help ▸ Open Logs Folder has the details.');
      // Told once by a dialog: after that, only the status bar.
      await expect(openDialog(page)).toHaveCount(0);
      await restPointer(page);
      await shotPane(statusBar(page), shot('shell', 'notice', 'another-error', theme));
    });

  });
}
