import { expect, test, type Page } from '@playwright/test';
import { THEMES, menu, openApp, openDialog, openPage, openSpace, restPointer, savedSettings, shot, shotDialog, shotFloating, shotPane } from '../helpers';

type ChatHarness = {
  __bava: {
    fakes: {
      harness: {
        chatSends: { space: string; id: string; draft: { text: string; open: string; attach: unknown[] } }[];
        chatEvent(event: unknown): void;
        addChat(chat: { id: string; name: string; page: string; at: string; records: unknown[]; needsPicking?: string[] }): void;
        nextPick: string;
        modelApp: { models: string[]; room: number; roomTold: boolean; sees: string; down: boolean };
      };
    };
  };
};

/** The messages the pane sent to Go so far. */
const sends = (page: Page) => page.evaluate(() => (window as unknown as ChatHarness).__bava.fakes.harness.chatSends);

/** AI settings, connected to a model on this computer, then closed. */
async function connectModel(page: Page, keepOpen = false) {
  await menu(page, 'app.settings');
  await page.getByRole('tab', { name: 'AI' }).click();
  const dialog = openDialog(page);
  const local = dialog.locator('[data-local-model]');
  await local.locator('.bava-select-trigger').first().click();
  await page.locator(".bava-select-item[data-value='ollama']").click();
  await expect(local.locator('[data-local-address]')).toHaveValue('http://localhost:11434');
  await local.locator('[data-local-connect]').click();
  await expect(dialog.locator('[data-local-status]')).toHaveText('Connected · 2 models');
  if (!keepOpen) await page.keyboard.press('Escape');
}


/** AI settings: an online model added, with the consent ticked the first time. */
async function addOnline(page: Page, keepOpen = false) {
  await menu(page, 'app.settings');
  await page.getByRole('tab', { name: 'AI' }).click();
  const dialog = openDialog(page);
  await dialog.locator('[data-online-add]').click();
  const form = dialog.locator('[data-online-form]');
  await form.locator('.bava-select-trigger').first().click();
  await page.locator(".bava-select-item[data-value='anthropic']").click();
  await expect(form.locator('[data-online-address]')).toHaveValue('https://api.anthropic.com');
  await form.locator('[data-online-key]').fill('sk-ant-test-key');
  await form.locator('[data-online-check]').click();
  await expect(form).toContainText('claude-sonnet-4-5');
  await form.locator('[data-online-name]').fill('Work account');
  return { dialog, form, finish: async () => {
    await form.locator('[data-consent-box]').check();
    await form.locator('[data-online-confirm]').click();
    await expect(dialog.locator('[data-online-models]')).toContainText('Work account');
    if (!keepOpen) await page.keyboard.press('Escape');
  } };
}

const chatEvent = (page: Page, event: unknown) =>
  page.evaluate((e) => (window as unknown as ChatHarness).__bava.fakes.harness.chatEvent(e), event);

const pane = (page: Page) => page.locator('[data-ai-pane]');

for (const theme of THEMES) {
  test.describe(`The AI chat, ${theme}`, () => {
    test('nothing set up shows the three ways in', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await menu(page, 'view.ai');
      await expect(pane(page).locator('[data-ai-setup]')).toBeVisible();
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'setup', theme));
    });

    test('settings: a model on this computer, before Connect', async ({ page }) => {
      await openApp(page, theme);
      await menu(page, 'app.settings');
      await page.getByRole('tab', { name: 'AI' }).click();
      const local = openDialog(page).locator('[data-local-model]');
      await local.locator('.bava-select-trigger').first().click();
      await page.locator(".bava-select-item[data-value='ollama']").click();
      await expect(local.locator('[data-local-address]')).toHaveValue('http://localhost:11434');
      await expect(openDialog(page).getByText('Bava contacts it only when you press Connect.', { exact: false })).toBeVisible();
      await restPointer(page);
      await shotDialog(page, shot('settings', 'ai', 'local-before', theme));
    });

    test('settings: a model on this computer, connected', async ({ page }) => {
      await openApp(page, theme);
      await connectModel(page, true);
      await expect(openDialog(page).locator('[data-room-from="app"]')).toBeVisible();
      await openDialog(page).locator('[data-room-from="app"]').scrollIntoViewIfNeeded();
      await restPointer(page);
      await shotDialog(page, shot('settings', 'ai', 'local-connected', theme));
    });

    test('a reply with steps, notes and tokens', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await openPage(page, 'Roadmap.md');
      await connectModel(page);
      await menu(page, 'view.ai');
      const box = pane(page).getByRole('textbox');
      await box.fill('How do payment retries work?');
      await box.press('Enter');
      await expect.poll(async () => (await sends(page)).length).toBe(1);
      const sent = (await sends(page))[0];
      expect(sent.draft).toMatchObject({ text: 'How do payment retries work?', open: 'Roadmap.md' });
      const id = sent.id;
      for (const s of ['a', 'b', 'c']) {
        await chatEvent(page, { chat: id, kind: 'step', step: { id: s, tool: 'read_page', state: 'done', subject: `Page ${s}` } });
      }
      await chatEvent(page, { chat: id, kind: 'note', note: 'checking' });
      for (const text of ['### Payment retries\n\n', 'When a payment fails, the Orders API:\n\n', '- waits **one minute**;\n- tries `twice`.\n\n', '```d2\norders -> payments: charge\n```\n']) {
        await chatEvent(page, { chat: id, kind: 'text', text });
      }
      await chatEvent(page, { chat: id, kind: 'done', done: { sent: 11480, received: 392, prompt: 9000, stopped: false, stepLimit: true, model: 'qwen3:8b' } });
      await expect(pane(page).locator('[data-chat-note="stepLimit"]')).toHaveText('Stopped at 20 steps');
      await expect(pane(page).getByRole('button', { name: 'Read 3 pages' })).toBeVisible();
      await expect(pane(page).locator('[data-chat-reply] h3')).toHaveText('Payment retries');
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'reply', theme));
    });

    test('a long job paused at 20 steps, with Continue', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await openPage(page, 'Roadmap.md');
      await connectModel(page);
      await menu(page, 'view.ai');
      const box = pane(page).getByRole('textbox');
      await box.fill('Document the shop project');
      await box.press('Enter');
      await expect.poll(async () => (await sends(page)).length).toBe(1);
      const id = (await sends(page))[0].id;
      for (const [s, tool, subject] of [['a', 'list_pages', 'Shop'], ['b', 'create_page', 'Orders'], ['c', 'change_document', 'Orders'], ['d', 'create_page', 'Payments']]) {
        await chatEvent(page, { chat: id, kind: 'step', step: { id: s, tool, state: 'done', subject } });
      }
      await chatEvent(page, { chat: id, kind: 'done', done: { sent: 30120, received: 2210, prompt: 21000, stopped: false, stepLimit: true, paused: true, model: 'qwen3:8b' } });
      const resume = pane(page).getByRole('button', { name: 'Continue' });
      await expect(resume).toBeVisible();
      await expect(pane(page).getByRole('button', { name: 'Stop' })).toBeVisible();
      await expect(pane(page).locator('.tokens')).toHaveCount(0);
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'paused', theme));
      await resume.click();
      await expect.poll(async () => (await sends(page)).length).toBe(2);
      await expect(resume).toHaveCount(0);
    });

    test('a reply streaming, with Stop', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await connectModel(page);
      await menu(page, 'view.ai');
      const box = pane(page).getByRole('textbox');
      await box.fill('Draw how an order flows');
      await box.press('Enter');
      await expect.poll(async () => (await sends(page)).length).toBe(1);
      const id = (await sends(page))[0].id;
      await chatEvent(page, { chat: id, kind: 'text', text: "I'll add the warehouse below **Orders** and connect it to" });
      await expect(pane(page).getByRole('button', { name: 'Stop' })).toBeVisible();
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'streaming', theme));
      await pane(page).getByRole('button', { name: 'Stop' }).click();
      await expect(pane(page).locator('[data-chat-note="stopped"]')).toBeVisible();
    });

    test('an error offers Retry', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await connectModel(page);
      await menu(page, 'view.ai');
      const box = pane(page).getByRole('textbox');
      await box.fill('Hello');
      await box.press('Enter');
      await expect.poll(async () => (await sends(page)).length).toBe(1);
      const id = (await sends(page))[0].id;
      await chatEvent(page, {
        chat: id,
        kind: 'done',
        done: { sent: 0, received: 0, prompt: 0, stopped: false, stepLimit: false, failed: 'Post "http://localhost:11434/v1/chat/completions": dial tcp 127.0.0.1:11434: connect: connection refused' },
      });
      await expect(pane(page).locator('[data-chat-error]')).toBeVisible();
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'error', theme));
      await pane(page).getByRole('button', { name: 'Retry' }).click();
      await expect.poll(async () => (await sends(page)).length).toBe(2);
      await expect(pane(page).locator('[data-chat-error]')).toHaveCount(0);
    });

    test('chips in the message box', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await openPage(page, 'Roadmap.md');
      await connectModel(page);
      await menu(page, 'view.ai');
      for (const path of ['/Users/you/Code/orders-service', '/Users/you/Desktop/whiteboard.png']) {
        await page.evaluate((p) => ((window as unknown as ChatHarness).__bava.fakes.harness.nextPick = p), path);
        await pane(page).getByRole('button', { name: 'Attach' }).click();
        await page.locator('.bava-menu-item').filter({ hasText: path.endsWith('.png') ? 'A picture' : 'A folder' }).click();
      }
      await expect(pane(page).locator('[data-chat-composer] .chip')).toHaveCount(2);
      await pane(page).getByRole('textbox').fill('Turn this whiteboard into the refund flow');
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'chips', theme));
    });

    test('settings: adding an online model, with the consent statement', async ({ page }) => {
      await openApp(page, theme);
      const { dialog, form } = await addOnline(page);
      await expect(form.locator('[data-consent]')).toBeVisible();
      await expect(form.locator('[data-online-confirm]')).toBeDisabled();
      await form.locator('[data-consent]').scrollIntoViewIfNeeded();
      await restPointer(page);
      await shotDialog(page, shot('settings', 'ai', 'online-add', theme));
      expect(await dialog.locator('[data-online-key]').getAttribute('type')).toBe('password');
    });

    test('settings: online models added', async ({ page }) => {
      await openApp(page, theme);
      const { dialog, finish } = await addOnline(page, true);
      await finish();
      expect(JSON.stringify(await savedSettings(page))).not.toContain('sk-ant-test-key');
      await dialog.locator('[data-online-models]').scrollIntoViewIfNeeded();
      await restPointer(page);
      await shotDialog(page, shot('settings', 'ai', 'online-list', theme));
      await dialog.locator('[data-online-withdraw]').click();
      await page.getByRole('button', { name: 'Withdraw', exact: true }).click();
      await expect(dialog.locator('[data-online-models]')).toHaveCount(0);
      expect(await savedSettings(page)).toMatchObject({ onlineModels: [], aiConsent: false, activeModel: 'local' });
    });

    test('choosing which model answers', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await connectModel(page);
      const { finish } = await addOnline(page);
      await finish();
      await menu(page, 'view.ai');
      await pane(page).locator('[data-model-picker]').click();
      const list = page.locator('.bava-menu').filter({ visible: true });
      await expect(list).toContainText('Work account');
      await restPointer(page);
      await shotFloating(page, pane(page), list, shot('ai', 'chat', 'models', theme));
      await page.locator(".bava-menu-item[data-value^='model:']:not([data-value='model:local'])").click();
      await expect(pane(page).locator('[data-model-picker]')).toContainText('claude-sonnet-4-5 · Work account');
      expect(await savedSettings(page)).toMatchObject({ activeModel: 'm1' });
    });

    test('the chat list, and an old chat’s folder to pick again', async ({ page }) => {
      await openApp(page, theme);
      await openSpace(page);
      await connectModel(page);
      // The page's own clock, which the tests hold still.
      await page.evaluate(() => {
        const at = Date.now();
        const h = (window as unknown as ChatHarness).__bava.fakes.harness;
        h.addChat({
          id: 'old',
          name: 'What does the refund handler do?',
          page: 'Roadmap.md',
          at: new Date(at - 60 * 60 * 1000).toISOString(),
          records: [
            { v: 1, kind: 'user', at: 't', text: 'What does the refund handler do?', attach: [{ kind: 'folder', name: 'orders-service', path: '/Users/you/Code/orders-service' }] },
            { v: 1, kind: 'step', at: 't', step: { id: 's1', tool: 'read_attached_file', state: 'done', subject: 'refund' } },
            { v: 1, kind: 'reply', at: 't', text: 'It reverses the charge and restocks the order.', done: { sent: 1200, received: 40, prompt: 1200, stopped: false, stepLimit: false } },
          ],
          needsPicking: ['/Users/you/Code/orders-service'],
        });
        h.addChat({ id: 'older', name: 'Draw how an order flows', page: '', at: new Date(at - 3 * 24 * 60 * 60 * 1000).toISOString(), records: [] });
      });
      await menu(page, 'view.ai');
      await pane(page).getByRole('button', { name: 'Chats' }).click();
      await expect(pane(page).locator('[data-chat-list]')).toContainText('What does the refund handler do?');
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'list', theme));
      await pane(page).locator('[data-chat-list]').getByRole('button', { name: /refund handler/ }).click();
      await expect(pane(page).getByRole('button', { name: 'Pick again' })).toBeVisible();
      await restPointer(page);
      await shotPane(pane(page), shot('ai', 'chat', 'pick-again', theme));
      await page.evaluate(() => ((window as unknown as ChatHarness).__bava.fakes.harness.nextPick = '/Users/you/Code/orders-service'));
      await pane(page).getByRole('button', { name: 'Pick again' }).click();
      await expect(pane(page).getByRole('button', { name: 'Pick again' })).toHaveCount(0);
    });
  });
}
