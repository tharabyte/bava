import { expect, test, type Page } from '@playwright/test';
import { PARENT, SPACE, anotherSpace, editor, emit, fault, menu, menus, newLineAtEnd, openApp, openDialog, openPage, openSpace, restPointer, rightClick, sidePane, statusMessage } from '../helpers';

const RECENTS = [
  { path: '/Users/you/Documents/Acme Product', kind: 'space', openedAt: Date.UTC(2026, 8, 26) },
  { path: '/Users/you/Documents/Thesis', kind: 'space', openedAt: Date.UTC(2026, 8, 20) },
];

// The side pane as a person works in it: what its menus offer, the switcher,
// naming and renaming, searching Media, a page dropped into a folder, and a
// folder folded.

test.describe('the side pane at work', () => {
  // Choosing the Space already open closes nothing: the page keeps its undo
  // history, and a folder named straight after is still made.
  test('opening the Space already open leaves it and its page as they are', async ({ page }) => {
    await openApp(page, 'light');
    await openPage(page, 'Roadmap.md');
    await newLineAtEnd(page);
    await page.keyboard.type('kept here');
    await menu(page, 'view.files');
    await expect(sidePane(page).locator('[data-path="Roadmap.md"]')).toBeHidden();
    await menu(page, 'file.openSpace');
    // Shown in Files, and nothing else.
    await expect(sidePane(page).locator('[data-path="Roadmap.md"]')).toBeVisible();
    await menu(page, 'file.newFolder');
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await field.fill('Inbox');
    await page.keyboard.press('Enter');
    await expect(sidePane(page).locator('[data-path="Inbox"]')).toBeVisible();
    await editor(page).locator('p', { hasText: 'kept here' }).click();
    await menu(page, 'edit.undo');
    await expect(editor(page)).not.toContainText('kept here');
  });

  test('the Add menu', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const add = page.getByRole('button', { name: 'Add to Files' });
    await add.click();
    await expect(menus(page)).toHaveCount(1);
    await restPointer(page);
    await expect(menus(page).locator('[data-highlighted]')).toHaveCount(0);
  });

  test('New page from the Add menu is named in place, the menu gone', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await page.getByRole('button', { name: 'Add to Files' }).click();
    await page.getByRole('menuitem', { name: 'New page', exact: true }).click();
    await expect(menus(page)).toHaveCount(0);
    await expect(page.locator('input.rename').filter({ visible: true })).toBeFocused();
  });

  // A folder's right-click makes the page inside that folder, not beside it.
  test("New page from a folder's right-click is made in that folder", async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await rightClick(page, sidePane(page).locator('[data-path="Engineering"]'));
    await menus(page).getByRole('menuitem', { name: 'New page', exact: true }).click();
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await field.fill('Plan B');
    await page.keyboard.press('Enter');
    await expect(sidePane(page).locator('[data-path="Engineering/Plan B.md"]')).toBeVisible();
  });

  test('naming a new page', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'file.new');
    await expect(page.locator('input.rename').filter({ visible: true })).toBeFocused();
  });

  test('the Space switcher', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const switcher = page.locator('.bava-space-switcher');
    await switcher.click();
    await expect(menus(page)).toHaveCount(1);
    await restPointer(page);
    await expect(menus(page).locator('[data-highlighted]')).toHaveCount(0);
  });

  test('the right-click menu below the rows', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    // The tree's own room under its last row.
    const box = (await sidePane(page).locator('.space-tree .tree').boundingBox())!;
    await page.mouse.click(box.x + box.width / 2, box.y + box.height - 4, { button: 'right' });
    await expect(menus(page)).toHaveCount(1);
    await expect(menus(page).getByRole('menuitem')).toHaveText(['New page', 'New page from template', 'New folder']);
    await restPointer(page);
    await expect(menus(page).locator('[data-highlighted]')).toHaveCount(0);
    await expect(sidePane(page).locator('[data-menu]')).toHaveCount(0);
  });

  test('renaming a page, and a name another page has', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await rightClick(page, page.locator('[data-path="Roadmap.md"]'));
    await menus(page).getByRole('menuitem', { name: 'Rename' }).click();
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await expect(field).toHaveValue('Roadmap');
    await restPointer(page);
    await field.fill('Team handbook');
    await field.press('Enter');
    await expect(statusMessage(page)).toHaveText('Something with that name is already there.');
    await expect(page.locator('[data-path="Roadmap.md"]')).toBeVisible();
  });

  test('the Space switcher with recent Spaces', async ({ page }) => {
    await openApp(page, 'light', { 'bava.recents': JSON.stringify(RECENTS) });
    await openSpace(page);
    const switcher = page.locator('.bava-space-switcher');
    await switcher.click();
    await expect(menus(page).getByRole('menuitem', { name: /Thesis/ })).toBeVisible();
    await restPointer(page);
    await expect(menus(page).locator('[data-highlighted]')).toHaveCount(0);
  });

  for (const [what, path] of [
    ['page', 'Roadmap.md'],
    ['folder', 'Marketing'],
  ] as const) {
    test(`the right-click menu on a ${what}`, async ({ page }) => {
      await openApp(page, 'light');
      await openSpace(page);
      const row = page.locator(`[data-path="${path}"]`);
      await rightClick(page, row);
      await expect(menus(page)).toHaveCount(1);
      await expect(menus(page).getByRole('menuitem', { name: 'Rename' })).toBeVisible();
      await restPointer(page);
      await expect(menus(page).locator('[data-highlighted]')).toHaveCount(0);
      // The row the menu is for stays marked while it is open.
      await expect(row).toHaveAttribute('data-menu', '');
    });
  }

  test('a folder opens and folds on a click', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const folder = page.locator('[data-path="Engineering"]');
    const inside = page.locator('[data-path="Engineering/Architecture.md"]');
    await folder.click();
    await expect(inside).toBeVisible();
    await folder.click();
    await expect(inside).toBeHidden();
  });
});

// Tags across the Space: the tree narrowed to chosen tags, and a tag
// renamed, merged or deleted in every page's file.
test.describe('tags', () => {
  type SourceHarness = { __bava: { fakes: { harness: { source(root: string, path: string): string | undefined } } } };
  const source = (page: Page, path: string) => page.evaluate(([root, at]) => (window as unknown as SourceHarness).__bava.fakes.harness.source(root, at), [SPACE, path] as const);
  const tagButton = (page: Page) => page.getByRole('button', { name: 'Filter by tag' });
  const tagList = (page: Page) => page.getByRole('dialog', { name: 'Filter by tag' });

  test('choosing two tags narrows the tree to the pages that have both', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await tagButton(page).click();
    await expect(tagList(page).getByRole('option')).toHaveText([/design\s*1/, /launch\s*2/, /q4\s*1/, /road-map\s*1/]);
    await tagList(page).getByRole('option', { name: /launch/ }).click();
    await tagList(page).getByRole('option', { name: /q4/ }).click();
    await page.keyboard.press('Escape');
    await expect(tagList(page)).toHaveCount(0);
    // Ark marks its own nodes with index paths ("0"); the rows carry the Space's.
    const paths = () => sidePane(page).evaluate((pane) => [...new Set([...pane.querySelectorAll('[role="tree"] [data-path]')].map((row) => row.getAttribute('data-path')))].filter((path) => !/^[\d/]+$/.test(path ?? '')));
    await expect.poll(paths).toEqual(['Marketing', 'Marketing/Launch plan.md']);
    await sidePane(page).getByRole('button', { name: 'Clear' }).click();
    await expect(sidePane(page).locator('[data-path="Roadmap.md"]')).toBeVisible();
  });

  test('renaming a tag from its menu rewrites every page that has it', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await tagButton(page).click();
    await tagList(page).getByRole('option', { name: /launch/ }).hover();
    await tagList(page).getByRole('button', { name: 'More for launch' }).click();
    await expect(menus(page)).toBeFocused();
    await page.getByRole('menuitem', { name: 'Rename' }).click();
    const field = page.getByRole('textbox', { name: 'New name for launch' });
    await expect(field).toBeFocused();
    await field.fill('Release');
    await page.keyboard.press('Enter');
    await expect.poll(() => source(page, 'Roadmap.md')).toContain('tags: [release, road-map]');
    expect(await source(page, 'Marketing/Launch plan.md')).toContain('tags: [release, q4, design]');
  });

  test('the Tags dialog merges several into one, and deletes, asking first', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await page.locator('.bava-space-switcher').click();
    await page.getByRole('menuitem', { name: 'Tags' }).click();
    const dialog = page.getByRole('dialog', { name: 'Tags' });
    await dialog.getByRole('checkbox', { name: 'Select launch' }).check();
    await dialog.getByRole('checkbox', { name: 'Select road-map' }).check();
    await dialog.getByRole('button', { name: 'Merge into' }).click();
    // Ark takes the keys into a menu once it is ready for a choice; a click
    // before then counts as one outside it, faster than any person.
    await expect(menus(page)).toBeFocused();
    await page.getByRole('menuitem', { name: 'q4' }).click();
    const ask = page.getByRole('alertdialog').or(page.getByRole('dialog', { name: /Merge/ }));
    await expect(ask).toContainText('Merge launch, road-map into q4?');
    await ask.getByRole('button', { name: 'Merge' }).click();
    await expect.poll(() => source(page, 'Roadmap.md')).toContain('tags: [q4]');
    expect(await source(page, 'Marketing/Launch plan.md')).toContain('tags: [q4, design]');

    await dialog.getByRole('checkbox', { name: 'Select design' }).check();
    await dialog.getByRole('button', { name: 'Delete 1 tag' }).click();
    const sure = page.getByRole('alertdialog').or(page.getByRole('dialog', { name: /Delete/ }));
    await expect(sure).toContainText('It comes off 1 page.');
    await sure.getByRole('button', { name: 'Delete' }).click();
    await expect.poll(() => source(page, 'Marketing/Launch plan.md')).toContain('tags: [q4]\n');
    // The page's own words are untouched.
    expect(await source(page, 'Marketing/Launch plan.md')).toContain('# Launch plan\n\nHow we take bava 1.0');
  });
});

// Templates: a page made from one, a page saved as one, one edited and one deleted.
test.describe('templates', () => {
  type Harness = { __bava: { fakes: { harness: { source(root: string, path: string): string | undefined }; SpaceService: { Templates(root: string): Promise<{ templates: { path: string }[] }> } } } };
  const source = (page: Page, path: string) => page.evaluate(([root, at]) => (window as unknown as Harness).__bava.fakes.harness.source(root, at), [SPACE, path] as const);
  const templatePaths = async (page: Page) =>
    (await page.evaluate((root) => (window as unknown as Harness).__bava.fakes.SpaceService.Templates(root), SPACE)).templates.map((each) => each.path);
  const openTemplates = async (page: Page) => {
    await page.locator('.bava-space-switcher').click();
    await page.getByRole('menuitem', { name: 'Templates' }).click();
    return page.getByRole('dialog', { name: 'Templates' });
  };

  test('a page made from a template, named in place, its links and image still reaching what they did', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await page.getByRole('button', { name: 'Add to Files' }).click();
    await page.getByRole('menuitem', { name: 'New page from template' }).click();
    await page.getByRole('menuitem', { name: 'Meetings' }).click();
    await page.getByRole('menuitem', { name: 'Weekly sync' }).click();
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await expect(field).toHaveValue('Weekly sync');
    await field.fill('Monday');
    await page.keyboard.press('Enter');
    await expect(page.locator('header')).toContainText('Monday');
    const made = await source(page, 'Monday.md');
    expect(made).toContain('tags: [meeting]');
    expect(made).toContain('[Roadmap](Roadmap.md)');
    expect(made).toContain('![Logo](.bava/attachments/logo.png)');
  });

  test('a page saved as a template in a group, and asked before replacing one', async ({ page }) => {
    await openApp(page, 'light');
    await openPage(page, 'Marketing/Launch plan.md');
    await page.getByRole('button', { name: 'Page menu' }).click();
    await page.getByRole('menuitem', { name: 'Save as template' }).click();
    const dialog = page.getByRole('dialog', { name: 'Save as template' });
    await expect(dialog.getByRole('textbox', { name: 'Name' })).toHaveValue('Launch plan');
    await dialog.getByRole('button', { name: 'Meetings' }).click();
    await dialog.getByRole('button', { name: 'Save' }).click();
    await expect(dialog).toHaveCount(0);
    expect(await templatePaths(page)).toContain('.bava/templates/Meetings/Launch plan.md');
    expect(await source(page, '.bava/templates/Meetings/Launch plan.md')).toContain('# Launch plan');

    await page.getByRole('button', { name: 'Page menu' }).click();
    await page.getByRole('menuitem', { name: 'Save as template' }).click();
    await dialog.getByRole('button', { name: 'Meetings' }).click();
    await dialog.getByRole('button', { name: 'Save' }).click();
    await expect(page.getByRole('alertdialog').or(page.getByRole('dialog', { name: /Replace/ }))).toContainText('Replace Launch plan?');
  });

  test('a template edited like a page under its bar, and Done brings the Templates back', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const dialog = await openTemplates(page);
    await dialog.getByRole('button', { name: 'Edit Weekly sync' }).click();
    const bar = page.locator('.template-bar');
    await expect(bar).toContainText('Meetings / Weekly sync');
    await menu(page, 'view.document');
    await newLineAtEnd(page);
    await page.keyboard.type('Added to the template');
    await bar.getByRole('button', { name: 'Done' }).click();
    await expect(page.getByRole('dialog', { name: 'Templates' })).toBeVisible();
    await expect.poll(() => source(page, '.bava/templates/Meetings/Weekly sync.md')).toContain('Added to the template');
  });

  test('a menu opened from a button gives the keys back to it on Escape', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const dialog = await openTemplates(page);
    await dialog.getByRole('listitem').filter({ hasText: 'Bug report' }).hover();
    const more = dialog.getByRole('button', { name: 'More for Bug report' });
    await more.click();
    await expect(menus(page)).toBeFocused();
    await page.keyboard.press('Escape');
    await expect(menus(page)).toHaveCount(0);
    await expect(more).toBeFocused();
    await expect(dialog).toBeVisible();
  });

  test('a template deleted, asked first', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const dialog = await openTemplates(page);
    await dialog.getByRole('listitem').filter({ hasText: 'Bug report' }).hover();
    await dialog.getByRole('button', { name: 'More for Bug report' }).click();
    await expect(menus(page)).toBeFocused();
    await page.getByRole('menuitem', { name: 'Delete' }).click();
    const ask = page.getByRole('alertdialog').or(page.getByRole('dialog', { name: /Delete Bug report/ }));
    await expect(ask).toContainText('deleted for good');
    await ask.getByRole('button', { name: 'Delete' }).click();
    await expect.poll(() => templatePaths(page)).not.toContain('.bava/templates/Bug report.md');
  });
});

// A card for a file outside the Space: said so, asked for once on opening,
// then opened without asking again.
test('a file outside the Space is asked for once, then opens', async ({ page }) => {
  type Files = { __bava: { fakes: { harness: { askedForFiles: string[]; openedFiles: string[]; setSource(r: string, p: string, s: string): void } } } };
  await openApp(page, 'light');
  await page.evaluate((root) => (window as unknown as Files).__bava.fakes.harness.setSource(root, 'Roadmap.md', '# Roadmap\n\n<!-- bava: card -->\n[Deal](../Contracts/deal.pdf)\n'), SPACE);
  await openPage(page, 'Roadmap.md');
  const card = editor(page).locator('.card');
  await expect(card).toHaveAttribute('data-state', 'outside');
  await expect(card).toContainText('Outside this Space');
  await card.click();
  await card.click();
  const files = await page.evaluate(() => (window as unknown as Files).__bava.fakes.harness);
  expect(files.askedForFiles).toEqual(['../Contracts/deal.pdf']);
  expect(files.openedFiles).toEqual(['../Contracts/deal.pdf', '../Contracts/deal.pdf']);
});

// A rename shows in the tree before the other pages' links have followed it.
// What is opened in between waits for them: a page read too early would show
// the old link, and the page left would keep it in its file.
test.describe('opening while a rename is under way', () => {
  type Harness = {
    __bava: {
      fakes: {
        harness: { source(root: string, path: string): string | undefined; setSource(root: string, path: string, source: string): void; pagesOpened: string[]; spacesOpened: number; quits: number };
        SpaceService: { Open(dir: string): Promise<{ error: string }> };
      };
    };
  };
  const HANDBOOK = 'Team handbook.md';
  const PRESS = 'Marketing/Press release.md';
  const source = (page: Page, path: string, space = SPACE) => page.evaluate(([root, at]) => (window as unknown as Harness).__bava.fakes.harness.source(root, at), [space, path] as const);
  const pagesOpened = (page: Page) => page.evaluate(() => (window as unknown as Harness).__bava.fakes.harness.pagesOpened);
  const row = (page: Page, path: string) => sidePane(page).locator(`[data-path="${path}"]`);

  /** The Space with two pages linking to the handbook, one of them or the handbook open. */
  async function openLinked(page: Page, open: string, storage: Record<string, string> = {}) {
    await openApp(page, 'light', { 'bava.recents': JSON.stringify(RECENTS), ...storage });
    await page.evaluate((root) => {
      const { harness } = (window as unknown as Harness).__bava.fakes;
      harness.setSource(root, 'Roadmap.md', '# Roadmap\n\nSee [Team handbook](Team%20handbook.md) and [Brand guide](Marketing/Brand%20guide.md).\n');
      harness.setSource(root, 'Marketing/Press release.md', '# Press\n\nSee [Team handbook](../Team%20handbook.md).\n');
    }, SPACE);
    await openPage(page, open);
  }

  async function rename(page: Page, path: string, name: string) {
    await rightClick(page, row(page, path));
    await menus(page).getByRole('menuitem', { name: 'Rename' }).click();
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await field.fill(name);
    await field.press('Enter');
    await expect(field).toHaveCount(0);
  }

  /** Lets the operation held go on, once what was asked for meanwhile has had a turn to happen. */
  async function letGo(page: Page) {
    await page.evaluate(() => new Promise((resolve) => setTimeout(resolve, 0)));
    await fault(page, 'heldOperations', []);
  }

  /** Lets the rename go on to its end, and what waited for it take its turn. */
  async function letRenameEnd(page: Page) {
    await letGo(page);
    await expect.poll(() => source(page, PRESS)).toContain('[Goal](../Goal.md)');
    await page.evaluate(() => new Promise((resolve) => setTimeout(resolve, 0)));
  }

  async function chooseSpace(page: Page, name: string) {
    await page.locator('.bava-space-switcher').click();
    await menus(page).getByRole('menuitem', { name }).click();
    await expect(menus(page)).toHaveCount(0);
  }

  /** Lets the Space held while it loads be read, `held` still held back, and what comes next have a turn to happen. */
  async function letSpaceBeRead(page: Page, held: string[]) {
    const read = () => page.evaluate(() => (window as unknown as Harness).__bava.fakes.harness.spacesOpened);
    const before = await read();
    await fault(page, 'heldOperations', held);
    await expect.poll(read).toBe(before + 1);
    await page.evaluate(() => new Promise((resolve) => setTimeout(resolve, 0)));
  }

  async function saveSpaceSettings(page: Page, name: string, width?: string) {
    await menu(page, 'file.spaceSettings');
    await page.locator('#space-name').fill(name);
    if (width) await openDialog(page).getByText(width, { exact: true }).click();
    await openDialog(page).getByRole('button', { name: 'Save' }).click();
    await expect(openDialog(page)).toHaveCount(0);
  }

  test('a page opened before its links are rewritten shows the new link, and saves it', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    await row(page, 'Roadmap.md').click();
    await letGo(page);
    await expect(page.locator('header')).toContainText('Roadmap');
    await expect(editor(page).locator("a[href='Goal.md']")).toHaveText('Goal');
    await newLineAtEnd(page);
    await page.keyboard.type('Agreed');
    await menu(page, 'file.save');
    await expect.poll(() => source(page, 'Roadmap.md')).toContain('Agreed');
    expect(await source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
    await expect(openDialog(page)).toHaveCount(0);
  });

  test('the page left for another keeps its new link', async ({ page }) => {
    await openLinked(page, 'Roadmap.md');
    await fault(page, 'heldOperations', ['rename']);
    await rename(page, HANDBOOK, 'Goal');
    await row(page, 'Marketing').click();
    await row(page, 'Marketing/Press release.md').click();
    await letGo(page);
    // Its link followed as an edit, so leaving it asks.
    await openDialog(page).getByRole('button', { name: 'Save' }).click();
    await expect(page.locator('header')).toContainText('Press release');
    expect(await source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
    // The page opened was read with its own link already new.
    await expect(editor(page).locator("a[href='../Goal.md']")).toHaveText('Goal');
    await expect(page.locator('header .state')).not.toHaveText('unsaved');
  });

  test('a template opened keeps the new link of the page left for it', async ({ page }) => {
    await openLinked(page, 'Roadmap.md');
    await fault(page, 'heldOperations', ['rename']);
    await rename(page, HANDBOOK, 'Goal');
    await page.locator('.bava-space-switcher').click();
    await page.getByRole('menuitem', { name: 'Templates' }).click();
    await page.getByRole('dialog', { name: 'Templates' }).getByRole('button', { name: 'Edit Weekly sync' }).click();
    await letGo(page);
    await openDialog(page).getByRole('button', { name: 'Save' }).click();
    await expect(page.locator('.template-bar')).toContainText('Weekly sync');
    expect(await source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
  });

  test('another Space opened leaves the links of the one before rewritten', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await anotherSpace(page, 'Thesis');
    await fault(page, 'heldOperations', ['rename']);
    await rename(page, HANDBOOK, 'Goal');
    await page.locator('.bava-space-switcher').click();
    await menus(page).getByRole('menuitem', { name: 'Thesis' }).click();
    await letGo(page);
    await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
    expect(await source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
  });

  test('a page waits for a second rename asked for before the first is done', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    await row(page, 'Roadmap.md').click();
    await rename(page, 'Marketing', 'Growth');
    // The first goes on to its end, and the second is held as it starts.
    await fault(page, 'heldOperations', ['rename']);
    await expect.poll(() => source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
    await letGo(page);
    await expect(page.locator('header')).toContainText('Roadmap');
    await expect(editor(page).locator("a[href='Growth/Brand%20guide.md']")).toHaveText('Brand guide');
    // Read with both links new, not changed on the page once it was open.
    await expect(page.locator('header .state')).not.toHaveText('unsaved');
  });

  test('a page renamed while it waits opens under its new name', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    await row(page, 'Roadmap.md').click();
    await rename(page, 'Roadmap.md', 'Plan');
    await letGo(page);
    await expect(row(page, 'Plan.md')).toHaveAttribute('data-selected', '');
    await expect(page.locator('header')).toContainText('Plan');
    await expect(editor(page).locator("a[href='Goal.md']")).toHaveText('Goal');
    await expect(statusMessage(page)).toHaveCount(0);
  });

  test('a page opens at its new place when the rename of its folder was still to come', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await row(page, 'Marketing').click();
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    await rename(page, 'Marketing', 'Growth');
    await row(page, 'Marketing/Press release.md').click();
    await letGo(page);
    await expect(row(page, 'Growth/Press release.md')).toHaveAttribute('data-selected', '');
    await expect(editor(page).locator("a[href='../Goal.md']")).toHaveText('Goal');
    await expect(statusMessage(page)).toHaveCount(0);
  });

  test('a page clicked under its old name, its file already renamed, opens', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['list']);
    await rename(page, 'Roadmap.md', 'Plan');
    await expect.poll(() => source(page, 'Plan.md')).toContain('# Roadmap');
    await row(page, 'Roadmap.md').click();
    await letGo(page);
    await expect(row(page, 'Plan.md')).toHaveAttribute('data-selected', '');
    await expect(page.locator('header')).toContainText('Plan');
    await expect(statusMessage(page)).toHaveCount(0);
  });

  test('a search result opens at its match when its page is renamed while it waits', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    await menu(page, 'file.search');
    const search = page.getByRole('dialog', { name: 'Search' });
    await search.getByRole('searchbox', { name: 'Search' }).fill('see');
    await search.getByRole('option').filter({ hasText: 'Roadmap' }).click();
    await expect(search).toHaveCount(0);
    await rename(page, 'Roadmap.md', 'Plan');
    await letGo(page);
    await expect(row(page, 'Plan.md')).toHaveAttribute('data-selected', '');
    await expect(page.getByRole('search', { name: 'Find in page' }).getByRole('searchbox', { name: 'Find' })).toHaveValue('see');
  });

  test('a page opens in its Space, its link new, when the Space is renamed while it waits', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    await row(page, 'Roadmap.md').click();
    await saveSpaceSettings(page, 'Acme Launch');
    await letGo(page);
    await expect(row(page, 'Roadmap.md')).toHaveAttribute('data-selected', '');
    await expect(page.locator('.bava-space-switcher')).toContainText('Acme Launch');
    await expect(editor(page).locator("a[href='Goal.md']")).toHaveText('Goal');
    await expect(statusMessage(page)).toHaveCount(0);
  });

  test('a template renamed while it waits opens under its new name', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['relink']);
    await rename(page, HANDBOOK, 'Goal');
    await expect(row(page, 'Goal.md')).toBeVisible();
    const dialog = page.getByRole('dialog', { name: 'Templates' });
    await menu(page, 'space.templates');
    await dialog.getByRole('button', { name: 'Edit Weekly sync' }).click();
    await expect(dialog).toHaveCount(0);
    await menu(page, 'space.templates');
    await dialog.getByRole('listitem').filter({ hasText: 'Weekly sync' }).hover();
    await dialog.getByRole('button', { name: 'Rename Weekly sync' }).click();
    const field = dialog.locator('input.rename');
    await expect(field).toBeFocused();
    await field.fill('Monday sync');
    await field.press('Enter');
    await expect(dialog.getByRole('button', { name: 'Edit Monday sync' })).toHaveCount(1);
    await letGo(page);
    await expect(page.locator('.template-bar')).toContainText('Monday sync');
    await expect(statusMessage(page)).toHaveCount(0);
  });

  // A Space chosen before the rename, and slow to load, shows only once what
  // was asked for in the Space still open is done there.
  test.describe('another Space still loading', () => {
    const isSpace = (page: Page, name: string) =>
      page.evaluate(async (dir) => (await (window as unknown as Harness).__bava.fakes.SpaceService.Open(dir)).error === '', `${PARENT}/${name}`);

    /** Another Space chosen, and held while it loads, with `held` held from then on. */
    async function loadAnother(page: Page, held: string[]) {
      await openLinked(page, HANDBOOK);
      await anotherSpace(page, 'Thesis');
      await fault(page, 'heldOperations', ['open', ...held]);
      await chooseSpace(page, 'Thesis');
    }

    test('keeps its name when the open one is renamed', async ({ page }) => {
      await loadAnother(page, ['relink']);
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await saveSpaceSettings(page, 'Acme Launch');
      await letSpaceBeRead(page, ['relink']);
      await letGo(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
      expect(await isSpace(page, 'Thesis')).toBe(true);
      // The name went to the Space it was typed for.
      expect(await source(page, 'Roadmap.md', `${PARENT}/Acme Launch`)).toContain('See [Goal](Goal.md) and');
    });

    test('keeps its name when the open one is renamed and its page width set', async ({ page }) => {
      await loadAnother(page, ['setPageWidth']);
      await saveSpaceSettings(page, 'Acme Launch', 'Wide');
      await letSpaceBeRead(page, ['setPageWidth']);
      await letGo(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
      await expect.poll(() => isSpace(page, 'Acme Launch')).toBe(true);
      expect(await isSpace(page, 'Thesis')).toBe(true);
    });

    test('leaves the links of the one before rewritten', async ({ page }) => {
      await loadAnother(page, ['rename']);
      await rename(page, HANDBOOK, 'Goal');
      await letSpaceBeRead(page, ['rename']);
      await letGo(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
      expect(await source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
    });
  });

  // Asked for one after the other while a rename is under way, only the last
  // goes on: the one before it is not even read.
  test.describe('the last thing asked for wins', () => {
    /** A page open, the handbook's rename under way, and `path` clicked meanwhile. */
    async function clickDuringRename(page: Page, open: string, path: string) {
      await openLinked(page, open);
      await anotherSpace(page, 'Thesis');
      if (path === PRESS) await row(page, 'Marketing').click();
      await fault(page, 'heldOperations', ['relink']);
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await row(page, path).click();
    }

    test('a template after a page', async ({ page }) => {
      await clickDuringRename(page, HANDBOOK, 'Roadmap.md');
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Templates' }).click();
      await page.getByRole('dialog', { name: 'Templates' }).getByRole('button', { name: 'Edit Weekly sync' }).click();
      await letRenameEnd(page);
      await expect(page.locator('.template-bar')).toContainText('Weekly sync');
      expect(await pagesOpened(page)).not.toContain(`${SPACE}/Roadmap.md`);
    });

    test('another Space after a page', async ({ page }) => {
      await clickDuringRename(page, HANDBOOK, 'Roadmap.md');
      await chooseSpace(page, 'Thesis');
      await letRenameEnd(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
      await expect(page.locator('header')).not.toContainText('Roadmap');
      expect(await pagesOpened(page)).not.toContain(`${SPACE}/Roadmap.md`);
    });

    test('another Space after a page, the open page asked about once', async ({ page }) => {
      // The open page's own link follows the rename as an edit, so leaving it asks.
      await clickDuringRename(page, 'Roadmap.md', PRESS);
      await chooseSpace(page, 'Thesis');
      await letRenameEnd(page);
      await openDialog(page).getByRole('button', { name: 'Save' }).click();
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
      await expect(openDialog(page)).toHaveCount(0);
      expect(await source(page, 'Roadmap.md')).toContain('See [Goal](Goal.md) and');
      expect(await pagesOpened(page)).not.toContain(`${SPACE}/${PRESS}`);
    });

    test('a page after another Space', async ({ page }) => {
      await openLinked(page, HANDBOOK);
      await anotherSpace(page, 'Thesis');
      await fault(page, 'heldOperations', ['relink']);
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await chooseSpace(page, 'Thesis');
      await row(page, 'Roadmap.md').click();
      await letRenameEnd(page);
      await expect(page.locator('header')).toContainText('Roadmap');
      await expect(row(page, 'Roadmap.md')).toHaveAttribute('data-selected', '');
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
    });

    test('another Space after one still loading, which never shows', async ({ page }) => {
      const thesis = `${PARENT}/Thesis`;
      await openLinked(page, HANDBOOK, {
        'bava.recents': JSON.stringify([...RECENTS, { path: `${PARENT}/Drafts`, kind: 'space', openedAt: Date.UTC(2026, 8, 19) }]),
        [`bava.space.lastPage:${thesis}`]: JSON.stringify('Chapter 1.md'),
      });
      await anotherSpace(page, 'Thesis');
      await anotherSpace(page, 'Drafts');
      await fault(page, 'heldOperations', ['open', 'relink']);
      await chooseSpace(page, 'Thesis');
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await chooseSpace(page, 'Drafts');
      // The first is read while the second still waits for the rename.
      await letSpaceBeRead(page, ['relink']);
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
      await letRenameEnd(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Drafts');
      expect(await pagesOpened(page)).not.toContain(`${thesis}/Chapter 1.md`);
    });

    /** Two Spaces chosen one after the other, Thesis then Drafts, both held while they load. */
    async function loadTwo(page: Page) {
      await openLinked(page, HANDBOOK, { 'bava.recents': JSON.stringify([...RECENTS, { path: `${PARENT}/Drafts`, kind: 'space', openedAt: Date.UTC(2026, 8, 19) }]) });
      await anotherSpace(page, 'Thesis');
      await anotherSpace(page, 'Drafts');
      await fault(page, 'heldOperations', ['open']);
      await chooseSpace(page, 'Thesis');
      await chooseSpace(page, 'Drafts');
    }

    test('the second of two slow Spaces, both read during a rename, the first one first', async ({ page }) => {
      await loadTwo(page);
      await fault(page, 'heldOperations', ['open', 'relink']);
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await letSpaceBeRead(page, [`open:${PARENT}/Drafts`, 'relink']);
      await letSpaceBeRead(page, ['relink']);
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
      await letRenameEnd(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Drafts');
    });

    test('the second of two slow Spaces, read before the first', async ({ page }) => {
      await loadTwo(page);
      await letSpaceBeRead(page, [`open:${PARENT}/Thesis`]);
      await expect(page.locator('.bava-space-switcher')).toContainText('Drafts');
      await letSpaceBeRead(page, []);
      await expect(page.locator('.bava-space-switcher')).toContainText('Drafts');
    });

    test('the open Space, chosen again after a slow one', async ({ page }) => {
      await openLinked(page, HANDBOOK);
      await anotherSpace(page, 'Thesis');
      await fault(page, 'heldOperations', ['open']);
      await chooseSpace(page, 'Thesis');
      await chooseSpace(page, 'Acme Product');
      await letSpaceBeRead(page, []);
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
    });

    test('a Space chosen while launch still opens the last one, and the next launch opens it', async ({ page }) => {
      const thesis = `${PARENT}/Thesis`;
      await openApp(page, 'light', { 'bava.recents': JSON.stringify(RECENTS), 'bava.lastSpace': thesis }, { heldOperations: [`open:${thesis}`] });
      await anotherSpace(page, 'Thesis');
      await page.locator('.recent', { hasText: 'Acme Product' }).click();
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
      await letSpaceBeRead(page, []);
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
      expect(await page.evaluate(() => localStorage.getItem('bava.lastSpace'))).toBe(SPACE);
    });

    test('a page after a Space already read, which waits to show', async ({ page }) => {
      await openLinked(page, HANDBOOK);
      await anotherSpace(page, 'Thesis');
      await fault(page, 'heldOperations', ['open', 'relink']);
      await chooseSpace(page, 'Thesis');
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await letSpaceBeRead(page, ['relink']);
      await row(page, 'Roadmap.md').click();
      await letRenameEnd(page);
      await expect(page.locator('header')).toContainText('Roadmap');
      await expect(row(page, 'Roadmap.md')).toHaveAttribute('data-selected', '');
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
    });

    test('another Space after one whose tree is being read, whose last page is left alone', async ({ page }) => {
      const thesis = `${PARENT}/Thesis`;
      await openLinked(page, HANDBOOK, {
        'bava.recents': JSON.stringify([...RECENTS, { path: `${PARENT}/Drafts`, kind: 'space', openedAt: Date.UTC(2026, 8, 19) }]),
        [`bava.space.lastPage:${thesis}`]: JSON.stringify('Chapter 1.md'),
      });
      await anotherSpace(page, 'Thesis');
      await anotherSpace(page, 'Drafts');
      await fault(page, 'heldOperations', ['list', 'renameSpace']);
      await chooseSpace(page, 'Thesis');
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
      await saveSpaceSettings(page, 'Essay');
      await chooseSpace(page, 'Drafts');
      // Its tree is there, and what opening it does next has a turn to happen.
      await fault(page, 'heldOperations', ['renameSpace']);
      await expect(row(page, HANDBOOK)).toHaveCount(0);
      await letGo(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Drafts');
      expect((await pagesOpened(page)).filter((path) => path.endsWith('Chapter 1.md'))).toEqual([]);
    });

    test('the open Space after another one', async ({ page }) => {
      await openLinked(page, HANDBOOK);
      await anotherSpace(page, 'Thesis');
      await fault(page, 'heldOperations', ['relink']);
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await chooseSpace(page, 'Thesis');
      await chooseSpace(page, 'Acme Product');
      await letRenameEnd(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
      await expect(page.locator('header')).toContainText('Goal');
    });

    test('a page of the open Space, that Space chosen again after it', async ({ page }) => {
      await clickDuringRename(page, HANDBOOK, 'Roadmap.md');
      await chooseSpace(page, 'Acme Product');
      await letRenameEnd(page);
      await expect(page.locator('header')).toContainText('Roadmap');
    });

    test('a search result on the open page after another page', async ({ page }) => {
      await clickDuringRename(page, 'Roadmap.md', PRESS);
      await menu(page, 'file.search');
      const search = page.getByRole('dialog', { name: 'Search' });
      await search.getByRole('searchbox', { name: 'Search' }).fill('see');
      await search.getByRole('option').filter({ hasText: 'Roadmap' }).click();
      await expect(search).toHaveCount(0);
      await letRenameEnd(page);
      await expect(openDialog(page)).toHaveCount(0);
      await expect(page.locator('header')).toContainText('Roadmap');
      await expect(page.getByRole('search', { name: 'Find in page' }).getByRole('searchbox', { name: 'Find' })).toHaveValue('see');
    });

    for (const how of ['clicked', 'chosen by Enter'] as const) {
      test(`the open page ${how} in the tree after another page`, async ({ page }) => {
        // Its own link follows the rename as an edit, so leaving it would ask.
        await clickDuringRename(page, 'Roadmap.md', PRESS);
        const read = await pagesOpened(page);
        if (how === 'clicked') await row(page, 'Roadmap.md').click();
        else {
          await row(page, 'Roadmap.md').focus();
          await page.keyboard.press('Enter');
        }
        await letRenameEnd(page);
        await expect(page.locator('header .state')).toHaveText('unsaved');
        await expect(openDialog(page)).toHaveCount(0);
        await expect(page.locator('header')).toContainText('Roadmap');
        await expect(row(page, 'Roadmap.md')).toHaveAttribute('data-selected', '');
        // Neither page was read: the open one is the same, its edit with it.
        expect(await pagesOpened(page)).toEqual(read);
      });
    }

    test('the open page clicked under its old name after another page', async ({ page }) => {
      await openLinked(page, 'Roadmap.md');
      await page.evaluate(([root, path]) => (window as unknown as Harness).__bava.fakes.harness.setSource(root, path, '# Handbook\n\nSee [Roadmap](Roadmap.md).\n'), [SPACE, HANDBOOK] as const);
      const read = await pagesOpened(page);
      await fault(page, 'heldOperations', ['list']);
      await rename(page, 'Roadmap.md', 'Plan');
      await expect(page.locator('header')).toContainText('Plan');
      await row(page, HANDBOOK).click();
      await row(page, 'Roadmap.md').click();
      await letGo(page);
      await expect.poll(() => source(page, HANDBOOK)).toContain('[Plan](Plan.md)');
      await expect(row(page, 'Plan.md')).toHaveAttribute('data-selected', '');
      expect(await pagesOpened(page)).toEqual(read);
    });

    test('the Space taken off the list after a page in it', async ({ page }) => {
      await clickDuringRename(page, HANDBOOK, 'Roadmap.md');
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Remove from List' }).click();
      await openDialog(page).getByRole('button', { name: 'Remove' }).click();
      await expect(page.getByRole('button', { name: 'New Space' })).toBeVisible();
      await letRenameEnd(page);
      await expect(page.getByRole('button', { name: 'New Space' })).toBeVisible();
      expect(await pagesOpened(page)).not.toContain(`${SPACE}/Roadmap.md`);
    });

    test('another Space still opens when the open one is taken off the list after it', async ({ page }) => {
      await openLinked(page, HANDBOOK);
      await anotherSpace(page, 'Thesis');
      await fault(page, 'heldOperations', ['relink']);
      await rename(page, HANDBOOK, 'Goal');
      await expect(row(page, 'Goal.md')).toBeVisible();
      await chooseSpace(page, 'Thesis');
      await page.locator('.bava-space-switcher').click();
      await page.getByRole('menuitem', { name: 'Remove from List' }).click();
      await openDialog(page).getByRole('button', { name: 'Remove' }).click();
      await expect(page.getByRole('button', { name: 'New Space' })).toBeVisible();
      await letRenameEnd(page);
      await expect(page.locator('.bava-space-switcher')).toContainText('Thesis');
    });

    test('quitting after a page', async ({ page }) => {
      await clickDuringRename(page, 'Roadmap.md', PRESS);
      await emit(page, 'app:quit', null);
      await expect(openDialog(page)).toContainText('Unsaved changes');
      await letRenameEnd(page);
      await openDialog(page).getByRole('button', { name: 'Discard' }).click();
      await expect.poll(() => page.evaluate(() => (window as unknown as Harness).__bava.fakes.harness.quits)).toBe(1);
      expect(await pagesOpened(page)).not.toContain(`${SPACE}/${PRESS}`);
    });
  });

  test('a rename refused lets the page waiting for it open', async ({ page }) => {
    await openLinked(page, HANDBOOK);
    await fault(page, 'heldOperations', ['rename']);
    await rename(page, HANDBOOK, 'Roadmap');
    await row(page, 'Roadmap.md').click();
    await letGo(page);
    await expect(statusMessage(page)).toHaveText('Something with that name is already there.');
    await expect(page.locator('header')).toContainText('Roadmap');
  });
});

// A page opened while another Space loads was asked for later, so it stays,
// in its own Space: never read again from disk over what was drawn on it
// meanwhile.
test('a page opened while the Space loads is not opened again by it', async ({ page }) => {
  type Counts = { __bava: { fakes: { harness: { spacesOpened: number; pagesOpened: string[] } } } };
  const counts = () => page.evaluate(() => (window as unknown as Counts).__bava.fakes.harness);
  const thesis = `${PARENT}/Thesis`;
  await openApp(page, 'light', {
    'bava.recents': JSON.stringify([{ path: thesis, kind: 'space', openedAt: Date.UTC(2026, 8, 20) }]),
    // The page the other Space would reopen.
    [`bava.space.lastPage:${thesis}`]: JSON.stringify('Chapter 1.md'),
  });
  await anotherSpace(page, 'Thesis');
  await openPage(page, 'Roadmap.md');
  await fault(page, 'slowSpaceOpen', 400);
  const before = (await counts()).spacesOpened;
  await page.locator('.bava-space-switcher').click();
  await menus(page).getByRole('menuitem', { name: 'Thesis' }).click();
  // Clicked at once, as a hand can while the Space is still loading.
  await page.locator('[data-path="Team handbook.md"]').dispatchEvent('click');
  await expect(page.locator('header')).toContainText('Team handbook');
  const opened = (await counts()).pagesOpened.length;
  // The slow open answers; what it does next has a turn to happen.
  await expect.poll(async () => (await counts()).spacesOpened).toBe(before + 1);
  await page.evaluate(() => new Promise((resolve) => setTimeout(resolve, 0)));
  expect((await counts()).pagesOpened.slice(opened)).toEqual([]);
  await expect(page.locator('.bava-space-switcher')).toContainText('Acme Product');
});
