import { expect, test, type Page } from '@playwright/test';
import { emit, holdFrames, menu, nextFrames, openApp, openDialog, placed, savedSettings } from '../helpers';

// Settings as a person changes them: each control's new state, and what it saves.

/** An online model being added, its service's many models listed and searched down to the last. */
async function searchModels(page: Page) {
  await openApp(page, 'light');
  await menu(page, 'app.settings');
  await page.getByRole('tab', { name: 'AI' }).click();
  const dialog = openDialog(page);
  await dialog.locator('[data-online-add]').click();
  const form = dialog.locator('[data-online-form]');
  await form.locator('.bava-select-trigger').first().click();
  await page.locator(".bava-select-item[data-value='openai']").click();
  await form.locator('[data-online-key]').fill('many');
  await form.locator('[data-consent-box]').check();
  await form.locator('[data-online-check]').click();
  const field = form.locator('.bava-combobox-input');
  await expect(field).toHaveValue('model-01');
  await field.click();
  await field.fill('model-60');
  const list = page.locator('.bava-combobox-content');
  await expect(list.locator('.bava-select-item[data-highlighted]')).toHaveText('model-60');
  await placed(list);
  return { form, field, list };
}

test.describe('settings changed', () => {
  test('Appearance: following the system, pages narrow', async ({ page }) => {
    // The system is light, so following it keeps the page light.
    await page.emulateMedia({ colorScheme: 'light' });
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    const dialog = openDialog(page);
    await dialog.getByText('Follow system', { exact: true }).click();
    await dialog.getByText('Narrow', { exact: true }).click();
    await expect(dialog.getByRole('radio', { name: 'Follow system' })).toBeChecked();
    await expect(dialog.getByRole('radio', { name: 'Narrow' })).toBeChecked();
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  });

  test('Files: autosave after a delay, and a delay out of range', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'Files' }).click();
    const dialog = openDialog(page);
    await dialog.getByText('After a delay', { exact: true }).click();
    const delay = dialog.getByRole('spinbutton', { name: 'Delay (ms)' });
    await delay.fill('2500');
    // Taken when the field is left.
    await delay.blur();
    await expect(dialog.getByRole('radio', { name: 'After a delay' })).toBeChecked();
    await expect(delay).toHaveValue('2500');
    await expect.poll(() => savedSettings(page)).toMatchObject({ autosave: 'afterDelay', autosaveDelayMs: 2500 });
    // Below the shortest delay: it is held at the shortest.
    await delay.fill('50');
    await delay.blur();
    await expect(delay).toHaveValue('200');
    await expect.poll(() => savedSettings(page)).toMatchObject({ autosaveDelayMs: 200 });
  });

  test('Files: autosave when focus leaves', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'Files' }).click();
    const dialog = openDialog(page);
    await dialog.getByText('When focus leaves', { exact: true }).click();
    await expect(dialog.getByRole('radio', { name: 'When focus leaves' })).toBeChecked();
    // No delay to set in this mode.
    await expect(dialog.getByRole('spinbutton')).toHaveCount(0);
    await expect.poll(() => savedSettings(page)).toMatchObject({ autosave: 'onFocusChange' });
  });

  test('Canvas: every setting turned the other way', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'Canvas' }).click();
    const dialog = openDialog(page);
    const groups = dialog.getByRole('radiogroup');
    await expect(groups).toHaveCount(3);
    // Arrow binding and midpoint snap start on, object snap off.
    await groups.nth(0).getByText('Off', { exact: true }).click();
    await groups.nth(1).getByText('Off', { exact: true }).click();
    await groups.nth(2).getByText('On', { exact: true }).click();
    await expect(groups.nth(0).getByRole('radio', { name: 'Off' })).toBeChecked();
    await expect(groups.nth(1).getByRole('radio', { name: 'Off' })).toBeChecked();
    await expect(groups.nth(2).getByRole('radio', { name: 'On' })).toBeChecked();
    await expect.poll(() => savedSettings(page)).toMatchObject({ arrowBinding: false, midpointSnap: false, objectSnap: true });
  });

  test('Advanced: verbose logging on', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'Advanced' }).click();
    const dialog = openDialog(page);
    await dialog.getByRole('radiogroup').getByText('On', { exact: true }).click();
    await expect(dialog.getByRole('radiogroup').getByRole('radio', { name: 'On' })).toBeChecked();
    await expect.poll(() => savedSettings(page)).toMatchObject({ verboseLogging: true });
  });

  // The agent's idle time and the model wait are saved; the plug is told the idle time.
  test('AI: an idle time for agents and a longer wait', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'AI' }).click();
    const dialog = openDialog(page);
    const idle = dialog.locator('[data-agent-idle] .bava-select-trigger');
    await expect(idle).toHaveText('Never');
    await idle.click();
    await page.locator(".bava-select-item[data-value='30']").click();
    await expect(idle).toHaveText('30 minutes');
    const wait = dialog.locator('[data-model-wait] .bava-select-trigger');
    await expect(wait).toHaveText('10 seconds');
    await wait.click();
    await page.locator(".bava-select-item[data-value='60']").click();
    await expect(wait).toHaveText('1 minute');
    await expect.poll(() => savedSettings(page)).toMatchObject({ agentIdleMinutes: 30, modelWaitSeconds: 60 });
    const told = () => page.evaluate(() => (window as unknown as { __bava: { fakes: { harness: { agentIdle: number } } } }).__bava.fakes.harness.agentIdle);
    await expect.poll(told).toBe(30);
  });

  // A dropdown gives focus back to itself a frame after a choice: a field reached before then keeps it.
  test('AI: the key keeps the focus when reached right after a service is chosen', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'AI' }).click();
    const dialog = openDialog(page);
    await dialog.locator('[data-online-add]').click();
    const form = dialog.locator('[data-online-form]');
    const service = form.locator('.bava-select-trigger').first();
    await service.click();
    const list = page.locator('.bava-select-content').filter({ visible: true });
    await expect(list).toBeFocused();
    await placed(list);
    const release = await holdFrames(page);
    await list.locator(".bava-select-item[data-value='anthropic']").click();
    await expect(service).toHaveText('Anthropic');
    const key = form.locator('[data-online-key]');
    await key.click();
    await expect(key).toBeFocused();
    await release();
    await nextFrames(page);
    await expect(key).toBeFocused();
    await page.keyboard.type('sk-ant');
    await expect(key).toHaveValue('sk-ant');
    await expect(service).toHaveText('Anthropic');
  });

  // So does the searchable list of models.
  test('AI: the name keeps the focus when reached right after a model is picked', async ({ page }) => {
    const { form, field, list } = await searchModels(page);
    const release = await holdFrames(page);
    await list.locator(".bava-select-item[data-value='model-60']").click();
    await expect(field).toHaveValue('model-60');
    const name = form.locator('[data-online-name]');
    await name.click();
    await expect(name).toBeFocused();
    await release();
    await nextFrames(page);
    await expect(name).toBeFocused();
    await name.fill('');
    await page.keyboard.type('Team');
    await expect(name).toHaveValue('Team');
    await expect(field).toHaveValue('model-60');
    await expect(form.locator(".bava-combobox[data-value='model-60']")).toHaveCount(1);
  });

  test('AI: the searchable list has the focus back after a pick, by click and by Enter', async ({ page }) => {
    const { field, list } = await searchModels(page);
    // Nothing has the focus when the pick is made: it goes back to the list's field.
    await field.blur();
    await list.locator(".bava-select-item[data-value='model-60']").click();
    await expect(list).toHaveCount(0);
    await expect(field).toHaveValue('model-60');
    await expect(field).toBeFocused();
    // Picked by Enter, the focus never leaves it.
    await field.fill('model-59');
    await expect(list.locator('.bava-select-item[data-highlighted]')).toHaveText('model-59');
    await page.keyboard.press('Enter');
    await expect(list).toHaveCount(0);
    await nextFrames(page);
    await expect(field).toHaveValue('model-59');
    await expect(field).toBeFocused();
  });

  // A key in a safe that stayed locked is still there: its model stays too, and settings say why.
  // A new key is used, and said to last until bava quits.
  test('AI: a locked password safe keeps the model, and says so', async ({ page }) => {
    const settings = { aiConsent: true, onlineModels: [{ id: 'w', name: 'Work account', service: 'anthropic', address: 'https://api.anthropic.com', model: 'claude-sonnet-4-5', room: 200000, roomSet: false }] };
    await openApp(page, 'light', {}, { settings, keysLocked: true });
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'AI' }).click();
    const dialog = openDialog(page);
    await dialog.getByRole('button', { name: 'Remove Work account' }).click();
    await expect(dialog.locator('[data-online-problem]')).toHaveText('This computer’s password safe is locked, so bava cannot get to the key. Try again, and unlock it when your computer asks.');
    await expect(dialog.locator('[data-online-models]')).toContainText('Work account');
    await dialog.locator('[data-online-add]').click();
    const form = dialog.locator('[data-online-form]');
    await form.locator('.bava-select-trigger').first().click();
    await page.locator(".bava-select-item[data-value='openai']").click();
    await form.locator('[data-online-key]').fill('sk-new');
    await form.locator('[data-online-check]').click();
    await expect(form.locator('.bava-combobox-input')).not.toHaveValue('');
    await form.locator('[data-online-name]').fill('New account');
    await form.getByRole('button', { name: 'Add model' }).click();
    await expect(dialog.locator('[data-online-models]')).toContainText('New account');
    await expect(dialog.getByText('bava could not use this computer’s password safe, so keys last until bava quits.')).toBeVisible();
  });

  // A program shut out with a new code must not come back unsaid.
  test('AI: a new code the password safe did not take says the old one may come back', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'AI' }).click();
    const dialog = openDialog(page);
    await dialog.getByText('Allow agents', { exact: true }).click();
    await expect(dialog.locator('[data-agent-code]')).toHaveText('K7Q2-9XFM-T4WD-3HNP');
    const said = dialog.getByText('An earlier one may still be in it, and works again once bava restarts.');
    await expect(said).toHaveCount(0);
    await emit(page, 'agent:status', { on: true, address: 'http://127.0.0.1:7341/bava', code: 'AAAA-BBBB-CCCC-DDDD', codeKept: false, oldCodeStays: true, connected: 0, editing: false, problem: '' });
    await expect(said).toBeVisible();
    await expect(dialog.getByText('so the code lasts until bava quits')).toHaveCount(0);
  });

  // A service can offer dozens of models: typing finds one, and the list stays on screen.
  test('AI: a long list of models is searched, and stays on screen', async ({ page }) => {
    await openApp(page, 'light');
    await menu(page, 'app.settings');
    await page.getByRole('tab', { name: 'AI' }).click();
    const dialog = openDialog(page);
    await dialog.locator('[data-online-add]').click();
    const form = dialog.locator('[data-online-form]');
    await form.locator('.bava-select-trigger').first().click();
    await page.locator(".bava-select-item[data-value='openai']").click();
    await form.locator('[data-online-key]').fill('many');
    // Nothing reaches the service before the box is ticked.
    await expect(form.locator('[data-online-check]')).toBeDisabled();
    await form.locator('[data-consent-box]').check();
    await form.locator('[data-online-check]').click();
    const field = form.locator('.bava-combobox-input');
    await expect(field).toHaveValue('model-01');
    await field.click();
    await page.keyboard.type('5');
    const list = page.locator('.bava-combobox-content');
    await expect(list.locator('.bava-select-item')).toHaveCount(15);
    await expect(list.locator('.bava-combobox-note')).toHaveText('15 of 60');
    const box = (await list.boundingBox())!;
    expect(box.y).toBeGreaterThanOrEqual(0);
    expect(box.y + box.height).toBeLessThanOrEqual(page.viewportSize()!.height);
    await field.fill('model-60');
    await list.locator(".bava-select-item[data-value='model-60']").click();
    await expect(field).toHaveValue('model-60');
    await expect(form.locator(".bava-combobox[data-value='model-60']")).toHaveCount(1);
  });
});
