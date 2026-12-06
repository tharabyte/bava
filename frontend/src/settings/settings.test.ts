import { describe, expect, it, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { AUTOSAVE_DELAY_LIMITS, SETTINGS_DEFAULTS, createSettings, type SettingsIO } from './settings.svelte';

const defaults = {
  debounceMs: 250,
  layoutEngine: 'tala',
  autosave: 'off',
  autosaveDelayMs: 1000,
  verboseLogging: false,
  arrowBinding: true,
  midpointSnap: true,
  objectSnap: false,
  pageWidth: 'wide',
};

function io(over: Partial<SettingsIO> = {}): SettingsIO {
  return {
    load: vi.fn().mockResolvedValue({ ...defaults }),
    save: vi.fn().mockResolvedValue(''),
    setVerbose: vi.fn().mockResolvedValue(''),
    ...over,
  };
}

describe('settings', () => {
  it('uses defaults until loaded, then the stored values', async () => {
    const stored = io({ load: vi.fn().mockResolvedValue({ ...defaults, autosave: 'afterDelay' }) });
    const settings = createSettings(stored);
    expect(settings.autosave).toBe('off');
    await settings.load();
    expect(settings.autosave).toBe('afterDelay');
  });

  it('TestChangingAutosaveModeIsPersisted', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    await settings.setAutosave('onFocusChange');
    expect(settings.autosave).toBe('onFocusChange');
    expect(stored.save).toHaveBeenCalledWith({ ...defaults, autosave: 'onFocusChange' });
  });

  // Keys this frontend does not edit must survive a save untouched.
  it('keeps every other value when saving', async () => {
    const stored = io({ load: vi.fn().mockResolvedValue({ ...defaults, layoutEngine: 'elk' }) });
    const settings = createSettings(stored);
    await settings.load();
    await settings.setAutosaveDelay(2500);
    expect(stored.save).toHaveBeenCalledWith({ ...defaults, layoutEngine: 'elk', autosaveDelayMs: 2500 });
  });

  it('reports a failed save', async () => {
    const settings = createSettings(io({ save: vi.fn().mockResolvedValue('disk full') }));
    await settings.load();
    expect(await settings.setAutosave('afterDelay')).toBe('disk full');
  });

  it('treats a mode it does not know as off', async () => {
    const settings = createSettings(io({ load: vi.fn().mockResolvedValue({ ...defaults, autosave: 'sometimes' }) }));
    await settings.load();
    expect(settings.autosave).toBe('off');
  });

  it('rolls back and reports when the save fails', async () => {
    const settings = createSettings(io({ save: vi.fn().mockResolvedValue('disk full') }));
    await settings.load();
    await settings.setAutosave('afterDelay');
    expect(settings.autosave).toBe('off');
  });

  // Saving before the file was read would write the frontend's defaults over
  // every value the user had set.
  it('refuses to save before the settings have loaded', async () => {
    const stored = io({ load: vi.fn().mockRejectedValue(new Error('no backend')) });
    const settings = createSettings(stored);
    await settings.load().catch(() => {});
    expect(await settings.setAutosave('afterDelay')).not.toBe('');
    expect(stored.save).not.toHaveBeenCalled();
    expect(settings.autosave).toBe('off');
  });

  // The defaults and limits are copied from Go. Read Go's source so they
  // cannot drift apart unnoticed.
  it('mirrors the limits and defaults in internal/config', () => {
    const go = readFileSync(resolve(__dirname, '../../../internal/config/config.go'), 'utf8');
    const constant = (name: string) => Number(new RegExp(`${name}\\s*=\\s*([\\d_]+)`).exec(go)?.[1].replace(/_/g, ''));
    expect(AUTOSAVE_DELAY_LIMITS).toEqual({ min: constant('MinAutosaveDelayMS'), max: constant('MaxAutosaveDelayMS') });
    expect(go).toContain(`AutosaveDelayMS: ${SETTINGS_DEFAULTS.autosaveDelayMs},`);
    expect(go).toContain(`DebounceMS:   ${SETTINGS_DEFAULTS.debounceMs},`);
    expect(go).toContain(`ArrowBinding: ${SETTINGS_DEFAULTS.arrowBinding},`);
    expect(go).toContain(`MidpointSnap: ${SETTINGS_DEFAULTS.midpointSnap},`);
    expect(go).toContain(`ObjectSnap: ${SETTINGS_DEFAULTS.objectSnap},`);
    expect(constant('DefaultAgentPort')).toBe(SETTINGS_DEFAULTS.agentPort);
    expect(go).toContain(`AllowAgents:  ${SETTINGS_DEFAULTS.allowAgents},`);
    expect(go).toContain(`AllowAIEdits: ${SETTINGS_DEFAULTS.allowAIEdits},`);
    expect(go).toContain(`AgentIdleMinutes: ${SETTINGS_DEFAULTS.agentIdleMinutes},`);
    expect(constant('DefaultModelWaitSeconds')).toBe(SETTINGS_DEFAULTS.modelWaitSeconds);
  });

  it('gives the typing pause before a D2 render from the file, else 250', async () => {
    const settings = createSettings(io({ load: vi.fn().mockResolvedValue({ ...defaults, debounceMs: 600 }) }));
    expect(settings.debounceMs).toBe(250);
    await settings.load();
    expect(settings.debounceMs).toBe(600);
  });

  it('saves the two limits and reads a file without them as never and 10 seconds', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    expect([settings.agentIdleMinutes, settings.modelWaitSeconds]).toEqual([0, 10]);
    await settings.setAgentIdleMinutes(30);
    await settings.setModelWaitSeconds(60);
    expect(stored.save).toHaveBeenLastCalledWith(expect.objectContaining({ agentIdleMinutes: 30, modelWaitSeconds: 60 }));
    expect([settings.agentIdleMinutes, settings.modelWaitSeconds]).toEqual([30, 60]);
  });

  it('saves the AI settings with the rest', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    await settings.setAllowAgents(true);
    await settings.setAgentPort(7400);
    await settings.setAllowAIEdits(true);
    expect(stored.save).toHaveBeenLastCalledWith(expect.objectContaining({ allowAgents: true, agentPort: 7400, allowAIEdits: true }));
    expect([settings.allowAgents, settings.agentPort, settings.allowAIEdits]).toEqual([true, 7400, true]);
  });

  // Go owns the verbose flag: it changes the live log level as well as the
  // saved preference, so the settings module asks it rather than saving itself.
  it('toggling verbose logging goes through the log service and reflects the result', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    expect(await settings.setVerboseLogging(true)).toBe('');
    expect(stored.setVerbose).toHaveBeenCalledWith(true);
    expect(stored.save).not.toHaveBeenCalled();
    expect(settings.verboseLogging).toBe(true);
  });

  // Each save is sent once the one before has answered, so Go writes them
  // in the order they were made and the last change is the one kept.
  it('sends saves to Go one after another, in order', async () => {
    const answers: ((error: string) => void)[] = [];
    const save = vi.fn(() => new Promise<string>((answer) => answers.push(answer)));
    const settings = createSettings(io({ save }));
    await settings.load();

    const first = settings.setAutosave('afterDelay');
    const second = settings.setPageWidth('full');
    await Promise.resolve();
    expect(save).toHaveBeenCalledTimes(1);
    expect(save).toHaveBeenLastCalledWith(expect.objectContaining({ autosave: 'afterDelay' }));

    answers[0]('');
    await first;
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(2));
    expect(save).toHaveBeenLastCalledWith(expect.objectContaining({ autosave: 'afterDelay', pageWidth: 'full' }));
    answers[1]('');
    expect(await second).toBe('');
  });

  // A save that fails takes back its own change, not one made while it was
  // on its way, and the next save does not write it.
  it('a failed save takes back only its own change', async () => {
    const answers: ((error: string) => void)[] = [];
    const save = vi.fn(() => new Promise<string>((answer) => answers.push(answer)));
    const settings = createSettings(io({ save }));
    await settings.load();

    const first = settings.setAutosave('afterDelay');
    const second = settings.setPageWidth('full');
    await vi.waitFor(() => expect(answers).toHaveLength(1));
    answers[0]('disk full');
    expect(await first).toBe('disk full');
    await vi.waitFor(() => expect(answers).toHaveLength(2));
    expect(save).toHaveBeenLastCalledWith(expect.objectContaining({ autosave: 'off', pageWidth: 'full' }));
    answers[1]('');
    await second;
    expect([settings.autosave, settings.pageWidth]).toEqual(['off', 'full']);
  });

  // Go saves the verbose flag itself; a save sent while that is on its way
  // must carry it rather than write the old value back.
  it('a save made while verbose logging changes carries the new value', async () => {
    let answerVerbose: (error: string) => void = () => {};
    const stored = io({ setVerbose: vi.fn(() => new Promise<string>((answer) => (answerVerbose = answer))) });
    const settings = createSettings(stored);
    await settings.load();

    const verbose = settings.setVerboseLogging(true);
    const width = settings.setPageWidth('full');
    await Promise.resolve();
    expect(stored.save).not.toHaveBeenCalled();
    answerVerbose('');
    await verbose;
    await width;
    expect(stored.save).toHaveBeenLastCalledWith(expect.objectContaining({ verboseLogging: true, pageWidth: 'full' }));
  });

  it('keeps verbose logging as it was when the change fails', async () => {
    const settings = createSettings(io({ setVerbose: vi.fn().mockResolvedValue('disk full') }));
    await settings.load();
    expect(await settings.setVerboseLogging(true)).toBe('disk full');
    expect(settings.verboseLogging).toBe(false);
  });
});

// The D2 diagram dialog opens with the engine used last:
// inserting saves it as the default, and an engine the app does not know
// reads as TALA rather than reaching the renderer.
describe('the layout engine', () => {
  it('is saved as the default when set', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    await settings.setLayoutEngine('dagre');
    expect(settings.layoutEngine).toBe('dagre');
    expect(stored.save).toHaveBeenCalledWith({ ...defaults, layoutEngine: 'dagre' });
  });

  it('reads an engine it does not know as TALA', async () => {
    const settings = createSettings(io({ load: vi.fn().mockResolvedValue({ ...defaults, layoutEngine: 'nomnoml' }) }));
    await settings.load();
    expect(settings.layoutEngine).toBe('tala');
  });
});

// Settings ▸ Canvas.
describe('the canvas settings', () => {
  it('attach arrows and snap to side middles by default, and save a change', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    expect(settings.arrowBinding).toBe(true);
    expect(settings.midpointSnap).toBe(true);
    await settings.setArrowBinding(false);
    await settings.setMidpointSnap(false);
    expect(settings.arrowBinding).toBe(false);
    expect(stored.save).toHaveBeenLastCalledWith({ ...defaults, arrowBinding: false, midpointSnap: false });
  });
});


// Snapping to objects is off until the user turns it on.
describe('snapping to objects', () => {
  it('is off by default, and saves a change', async () => {
    const stored = io();
    const settings = createSettings(stored);
    await settings.load();
    expect(settings.objectSnap).toBe(false);
    await settings.setObjectSnap(true);
    expect(settings.objectSnap).toBe(true);
    expect(stored.save).toHaveBeenLastCalledWith({ ...defaults, objectSnap: true });
  });

  it('reads a settings file without it as off', async () => {
    const older: Partial<typeof defaults> = { ...defaults };
    delete older.objectSnap;
    const settings = createSettings(io({ load: vi.fn().mockResolvedValue(older) }));
    await settings.load();
    expect(settings.objectSnap).toBe(false);
  });

  // The width a page shows at when neither it nor its Space sets one.
  it('reads the page width, wide unless narrow or full, and saves a change', async () => {
    const stored = io({ load: vi.fn().mockResolvedValue({ ...defaults, pageWidth: 'narrow' }) });
    const settings = createSettings(stored);
    expect(settings.pageWidth).toBe('wide');
    await settings.load();
    expect(settings.pageWidth).toBe('narrow');
    await settings.setPageWidth('full');
    expect(stored.save).toHaveBeenCalledWith(expect.objectContaining({ pageWidth: 'full' }));
    const odd = createSettings(io({ load: vi.fn().mockResolvedValue({ ...defaults, pageWidth: 'huge' }) }));
    await odd.load();
    expect(odd.pageWidth).toBe('wide');
  });
});
