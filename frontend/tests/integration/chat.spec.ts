import { expect, test, type Page } from '@playwright/test';
import { menu, openApp, openDialog, openSpace } from '../helpers';

type ChatHarness = {
  __bava: {
    fakes: {
      harness: {
        chatSends: { space: string; id: string }[];
        chatEvent(event: unknown): void;
        addChat(chat: { id: string; name: string; page: string; at: string; records: unknown[] }): void;
        busyChat(id: string, busy?: boolean): void;
      };
    };
  };
};

const sends = (page: Page) => page.evaluate(() => (window as unknown as ChatHarness).__bava.fakes.harness.chatSends);
const chatEvent = (page: Page, event: unknown) => page.evaluate((e) => (window as unknown as ChatHarness).__bava.fakes.harness.chatEvent(e), event);
const pane = (page: Page) => page.locator('[data-ai-pane]');

async function connectModel(page: Page) {
  await menu(page, 'app.settings');
  await page.getByRole('tab', { name: 'AI' }).click();
  const local = openDialog(page).locator('[data-local-model]');
  await local.locator('.bava-select-trigger').first().click();
  await page.locator(".bava-select-item[data-value='ollama']").click();
  await local.locator('[data-local-connect]').click();
  await expect(openDialog(page).locator('[data-local-status]')).toHaveText('Connected · 2 models');
  await page.keyboard.press('Escape');
}

// Opening another chat while a reply ran dropped it: it ran on unseen, with
// no Stop. It keeps running, and coming back shows it live.
test('a reply keeps running while another chat is open', async ({ page }) => {
  await openApp(page, 'light');
  await openSpace(page);
  await connectModel(page);
  await menu(page, 'view.ai');
  const box = pane(page).getByRole('textbox');
  await box.fill('Draw how an order flows');
  await box.press('Enter');
  await expect.poll(async () => (await sends(page)).length).toBe(1);
  const id = (await sends(page))[0].id;
  await chatEvent(page, { chat: id, kind: 'text', text: 'First the warehouse, ' });
  await page.evaluate((replying) => {
    const h = (window as unknown as ChatHarness).__bava.fakes.harness;
    h.addChat({ id: replying, name: 'Draw how an order flows', page: '', at: new Date().toISOString(), records: [] });
    h.busyChat(replying);
    h.addChat({ id: 'older', name: 'Make the intro shorter', page: '', at: new Date(Date.now() - 86400000).toISOString(), records: [] });
  }, id);

  await pane(page).getByRole('button', { name: 'Chats' }).click();
  await pane(page).locator('[data-chat-list]').getByRole('button', { name: /^Make the intro shorter/ }).click();
  await expect(pane(page).getByRole('button', { name: 'Stop' })).toHaveCount(0);
  await chatEvent(page, { chat: id, kind: 'text', text: 'then the shelves.' });

  await pane(page).getByRole('button', { name: 'Chats' }).click();
  await pane(page).locator('[data-chat-list]').getByRole('button', { name: /^Draw how an order flows/ }).click();
  await expect(pane(page)).toContainText('First the warehouse, then the shelves.');
  await pane(page).getByRole('button', { name: 'Stop' }).click();
  await expect(pane(page).locator('[data-chat-note="stopped"]')).toBeVisible();
});

// Once removals let every chip fit, "+N more" went away and the list it
// opened stayed, with nothing to close it.
test('the list of every chip closes once they all fit', async ({ page }) => {
  await openApp(page, 'light');
  await openSpace(page);
  await connectModel(page);
  await menu(page, 'view.ai');
  for (let i = 1; i <= 8; i++) {
    await page.evaluate((p) => ((window as unknown as { __bava: { fakes: { harness: { nextPick: string } } } }).__bava.fakes.harness.nextPick = p), `/Users/you/Code/a-long-folder-name-${i}`);
    await pane(page).getByRole('button', { name: 'Attach' }).click();
    await page.locator('.bava-menu-item').filter({ hasText: 'A folder' }).click();
  }
  const more = pane(page).locator('[data-chat-composer] .chip.more');
  await expect(more).toBeVisible();
  await more.click();
  const list = pane(page).locator('[data-chat-composer] .attached');
  await expect(list).toBeVisible();
  while (await more.count()) await list.locator('.attached-row .x').first().click();
  await expect(list).toHaveCount(0);
});
