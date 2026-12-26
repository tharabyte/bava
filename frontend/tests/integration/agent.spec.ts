import { expect, test, type Page } from '@playwright/test';
import { editor, emit, fault, menu, menus, openApp, openPage, openSpace, restPointer, rightClick, SPACE } from '../helpers';

type SaveHarness = { __bava: { fakes: { FileService: { Save(path: string, source: string, scene: unknown): Promise<unknown> } } } };

// The user's own agent, played by the stand-in for Go: it asks the page what
// Go's plug asks (`agent:ask`) and tells it the claims (`agent:claims`).

type AgentHarness = {
  __bava: {
    fakes: {
      harness: {
        agentAsk(kind: string, args: unknown): Promise<{ result: unknown; failure: string }>;
        agentClaims(pages: string[]): void;
        stopped: string[];
      };
    };
  };
};

const ask = (page: Page, kind: string, args: unknown) =>
  page.evaluate(([k, a]) => (window as unknown as AgentHarness).__bava.fakes.harness.agentAsk(k as string, a), [kind, args] as const);

const claims = (page: Page, pages: string[]) => page.evaluate((p) => (window as unknown as AgentHarness).__bava.fakes.harness.agentClaims(p), pages);

const versionIn = (text: string) => /^Version: ([0-9a-f]{8})$/m.exec(text)?.[1] ?? '';

test.describe('the agent changes the open page', () => {
  test('claim, change, release, then ⌘Z takes it back', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await openPage(page, 'Roadmap.md');
    await menu(page, 'view.ai');
    await emit(page, 'agent:status', { on: true, address: 'http://127.0.0.1:7341/bava', code: 'K7Q2-9XFM-T4WD-3HNP', codeKept: true, oldCodeStays: false, connected: 1, editing: true, problem: '' });

    // Claiming waits for a pause in typing, then the page is read-only.
    const claimed = await ask(page, 'claim', { path: 'Roadmap.md', file: null });
    expect(claimed).toEqual({ result: { locked: false }, failure: '' });
    await claims(page, ['Roadmap.md']);
    await expect(page.locator('[data-claim-bar]')).toBeVisible();
    await expect(page.locator('[data-agent-editing]')).toContainText('Roadmap');
    await expect(page.locator('.space-tree [data-path="Roadmap.md"] .claim-mark')).toBeVisible();
    await expect(editor(page).locator('[contenteditable="true"]')).toHaveCount(0);

    // The agent reads the page as on screen, then changes it against that version.
    const read = await ask(page, 'pageText', { path: 'Roadmap.md', file: null });
    const text = (read.result as { text: string }).text;
    expect(text).toContain('[b1]');
    const applied = await ask(page, 'apply', {
      path: 'Roadmap.md',
      file: null,
      edit: {
        version: versionIn(text),
        document: [{ op: 'insert', after: 'b1', markdown: 'Added by the agent.' }],
        canvas: [{ op: 'add', element: { id: 'agent-box', type: 'rect', x: 0, y: 0, w: 120, h: 60, label: 'From the agent' } }],
      },
    });
    const report = (applied.result as { report: { applied: string[]; refused: string[] } }).report;
    expect(report.refused).toEqual([]);
    expect(report.applied).toEqual(['inserted a block after b1', 'added agent-box']);
    await expect(editor(page)).toContainText('Added by the agent.');

    // A stale version changes nothing.
    const stale = await ask(page, 'apply', { path: 'Roadmap.md', file: null, edit: { version: '00000000', document: [{ op: 'remove', block: 'b1' }] } });
    expect((stale.result as { stale: boolean }).stale).toBe(true);

    // Released, the round's summary shows, and the page is the user's again.
    await claims(page, []);
    await expect(page.locator('[data-claim-bar]')).toHaveCount(0);
    await expect(page.locator('[data-agent-summary]')).toContainText('Roadmap');
    await expect(page.locator('[data-agent-summary]')).toContainText('2 changes');

    // ⌘Z on the page takes the agent's words back.
    await editor(page).click();
    await page.keyboard.press('ControlOrMeta+z');
    await expect(editor(page)).not.toContainText('Added by the agent.');
  });

  test('the bar stays put above the page and adds no scroll of its own', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await openPage(page, 'Roadmap.md');
    await ask(page, 'claim', { path: 'Roadmap.md', file: null });
    await claims(page, ['Roadmap.md']);
    const bar = page.locator('[data-claim-bar]');
    await expect(bar).toBeVisible();

    // The pane around the page and the bar never scrolls, so the bar cannot
    // scroll away: only the page scrolls, inside itself.
    const region = page.locator('[data-side="document"] .body').first();
    const overflow = await region.evaluate((el) => el.scrollHeight - el.clientHeight);
    expect(overflow).toBe(0);
  });

  test('a long run scrolls under the status row, inside the pane', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'view.ai');
    await emit(page, 'agent:status', { on: true, address: 'http://127.0.0.1:7341/bava', code: 'K7Q2-9XFM-T4WD-3HNP', codeKept: true, oldCodeStays: false, connected: 1, editing: false, problem: '' });
    for (let i = 0; i < 60; i++) {
      await emit(page, 'agent:step', { id: `s${i}`, tool: i % 2 === 0 ? 'search' : 'list_pages', state: 'done', subject: i % 2 === 0 ? `term ${i}` : '' });
    }
    const status = page.locator('[data-agent-status]');
    await expect(status).toContainText('Connected');
    const last = page.locator('[data-agent-pane] [role="listitem"]').last();
    await expect(last).toBeAttached();

    // The AI region never grows past the window: the run scrolls inside the pane.
    const region = page.locator('.region-ai');
    expect(await region.evaluate((el) => el.scrollHeight - el.clientHeight)).toBe(0);
    const run = page.locator('[data-agent-scroll]');
    expect(await run.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);

    // Scrolled to the end, the last step is on screen and the status row has not moved.
    const before = await status.boundingBox();
    await last.scrollIntoViewIfNeeded();
    const regionBox = (await region.boundingBox())!;
    const lastBox = (await last.boundingBox())!;
    expect(lastBox.y + lastBox.height).toBeLessThanOrEqual(regionBox.y + regionBox.height + 1);
    expect(await status.boundingBox()).toEqual(before);
  });

  test('an opened run pushes the summary down, whole, below the calls', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await openPage(page, 'Roadmap.md');
    await menu(page, 'view.ai');
    await emit(page, 'agent:status', { on: true, address: 'http://127.0.0.1:7341/bava', code: 'K7Q2-9XFM-T4WD-3HNP', codeKept: true, oldCodeStays: false, connected: 1, editing: false, problem: '' });
    for (let i = 0; i < 60; i++) {
      await emit(page, 'agent:step', { id: `s${i}`, tool: 'search', state: 'done', subject: `term ${i}` });
    }
    await ask(page, 'claim', { path: 'Roadmap.md', file: null });
    await claims(page, ['Roadmap.md']);
    const read = await ask(page, 'pageText', { path: 'Roadmap.md', file: null });
    const version = versionIn((read.result as { text: string }).text);
    await ask(page, 'apply', { path: 'Roadmap.md', file: null, edit: { version, document: [{ op: 'insert', after: 'b1', markdown: 'Added by the agent.' }] } });
    await claims(page, []);
    const summary = page.locator('[data-agent-summary]');
    await expect(summary).toBeVisible();
    const fullHeight = await summary.evaluate((el) => el.scrollHeight);

    // Opened, the run's calls take room: the summary keeps its height below
    // them, and scrolled to, it shows whole.
    await page.locator('[data-agent-pane] button[aria-expanded]').first().click();
    await expect(page.locator('[data-agent-pane] button[aria-expanded="true"]')).toHaveCount(1);
    const run = page.locator('[data-agent-scroll]');
    expect(await run.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
    expect(await summary.evaluate((el) => el.clientHeight)).toBe(fullHeight);
    await summary.scrollIntoViewIfNeeded();
    const runBox = (await run.boundingBox())!;
    const summaryBox = (await summary.boundingBox())!;
    expect(summaryBox.y + summaryBox.height).toBeLessThanOrEqual(runBox.y + runBox.height + 1);
  });

  test('Stop on the bar ends the claim', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await openPage(page, 'Roadmap.md');
    await ask(page, 'claim', { path: 'Roadmap.md', file: null });
    await claims(page, ['Roadmap.md']);
    await page.locator('[data-claim-bar]').getByRole('button', { name: 'Stop' }).click();
    await expect(page.locator('[data-claim-bar]')).toHaveCount(0);
    expect(await page.evaluate(() => (window as unknown as AgentHarness).__bava.fakes.harness.stopped)).toEqual(['Roadmap.md']);
  });
});

test.describe('the agent changes a page not on screen', () => {
  // Applied on screen, the change could never be saved, yet was reported done.
  test('the open page whose canvas cannot be read is refused, as a closed one is', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await fault(page, 'canvasUnreadable', 'Roadmap.md');
    await openPage(page, 'Roadmap.md');
    const read = await ask(page, 'pageText', { path: 'Roadmap.md', file: null });
    await claims(page, ['Roadmap.md']);
    const applied = await ask(page, 'apply', {
      path: 'Roadmap.md',
      file: null,
      edit: { version: versionIn((read.result as { text: string }).text), document: [{ op: 'insert', after: 'b1', markdown: 'Added by the agent.' }] },
    });
    expect(applied.failure).toBe('The canvas of Roadmap.md cannot be read.');
    await expect(editor(page)).not.toContainText('Added by the agent.');
  });

  test('the worker changes its file and sizes its text', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const source = '# Handbook\n\nHow we work.\n';
    const read = await ask(page, 'pageText', { path: 'Team handbook.md', file: { source, scene: { version: 1, elements: [] } } });
    const text = (read.result as { text: string }).text;
    expect(text).toContain('[b2]\nHow we work.');
    await claims(page, ['Team handbook.md']);
    const applied = await ask(page, 'apply', {
      path: 'Team handbook.md',
      file: { source, scene: { version: 1, elements: [] } },
      edit: {
        version: versionIn(text),
        document: [{ op: 'replace', block: 'b2', markdown: 'How we work, rewritten.' }],
        canvas: [{ op: 'add', element: { id: 'note', type: 'text', text: 'Sized in the worker', x: 0, y: 0 } }],
      },
    });
    const answer = applied.result as { file: { source: string; scene: { elements: { id: string; measuredWidth: number }[] } } };
    expect(answer.file.source).toBe('# Handbook\n\nHow we work, rewritten.\n');
    expect(answer.file.scene.elements[0].measuredWidth).toBeGreaterThan(0);
  });

  // The page the AI changed while closed kept its state from before only
  // under its old name: renamed, ⌘Z had nothing to take back.
  test('a page the AI changed while closed, renamed, then opened: ⌘Z takes the change back', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const file = { source: '# Handbook\n\nHow we work.\n', scene: { version: 1, elements: [] } };
    const read = await ask(page, 'pageText', { path: 'Team handbook.md', file });
    await claims(page, ['Team handbook.md']);
    const applied = await ask(page, 'apply', {
      path: 'Team handbook.md',
      file,
      edit: { version: versionIn((read.result as { text: string }).text), document: [{ op: 'replace', block: 'b2', markdown: 'How we work, rewritten.' }] },
    });
    // Go saves what the worker made.
    const made = (applied.result as { file: { source: string; scene: unknown } }).file;
    await page.evaluate(
      ([path, made]) => (window as unknown as SaveHarness).__bava.fakes.FileService.Save(path, made.source, made.scene),
      [`${SPACE}/Team handbook.md`, made] as const,
    );
    await claims(page, []);

    await rightClick(page, page.locator('[data-path="Team handbook.md"]'));
    await menus(page).getByRole('menuitem', { name: 'Rename' }).click();
    const field = page.locator('input.rename').filter({ visible: true });
    await expect(field).toBeFocused();
    await restPointer(page);
    await field.fill('Handbook');
    await field.press('Enter');
    await expect(page.locator('[data-path="Handbook.md"]')).toBeVisible();

    await openPage(page, 'Handbook.md');
    await expect(editor(page)).toContainText('How we work, rewritten.');
    await editor(page).click();
    await page.keyboard.press('ControlOrMeta+z');
    await expect(editor(page)).toContainText('How we work.');
    await expect(editor(page)).not.toContainText('rewritten');
  });

  test("a drawn diagram's markdown title becomes words, sized as the canvas draws them", async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    const file = { source: '# Loop\n', scene: { version: 1, elements: [] } };
    await claims(page, ['Loop.md']);
    const title = { id: 'title', type: 'text', x: 0, y: 0, w: 300, h: 50, label: '# The core loop', markdown: true };
    const applied = await ask(page, 'apply', { path: 'Loop.md', file, edit: { version: '', canvas: [{ op: 'diagram', layout: { shapes: [title], connections: [] } }] } });
    const answer = applied.result as { file: { scene: { elements: { type: string; text?: string; fontSize?: number; measuredWidth: number; w: number }[] } } };
    const words = answer.file.scene.elements.find((e) => e.type === 'text')!;
    expect(words).toMatchObject({ text: 'The core loop', fontSize: 36 });
    // Measured here, not D2's box.
    expect(words.measuredWidth).toBeGreaterThan(0);
    expect(words.measuredWidth).not.toBe(300);
    expect(words.w).toBe(words.measuredWidth);
  });
});

  test('Open AI settings lands on AI', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'view.ai');
    await page.locator('[data-ai-pane]').getByRole('button', { name: 'Open AI settings' }).first().click();
    await expect(page.getByRole('tab', { name: 'AI' })).toHaveAttribute('aria-selected', 'true');
  });

  test('⌘Z in Files takes back the AI’s move', async ({ page }) => {
    await openApp(page, 'light');
    await openSpace(page);
    await menu(page, 'view.ai');
    await emit(page, 'agent:status', { on: true, address: 'http://127.0.0.1:7341/bava', code: 'K7Q2-9XFM-T4WD-3HNP', codeKept: true, oldCodeStays: false, connected: 1, editing: false, problem: '' });
    await page.evaluate(() =>
      (window as unknown as AgentHarness).__bava.fakes.harness.agentAsk('organise', { op: 'move', path: 'Roadmap.md', name: '', folder: 'Engineering', holder: 'agent' }),
    );
    const top = page.locator('.space-tree [data-path="Roadmap.md"]');
    await expect(top).toHaveCount(0);
    // With the Files tree focused, as after clicking a row in it.
    await page.locator('.space-tree [data-path="Team handbook.md"]').click();
    await expect.poll(() => page.evaluate(() => Boolean(document.activeElement?.closest('.space-tree')))).toBe(true);
    await menu(page, 'edit.undo');
    await expect(top).toBeVisible();
  });
