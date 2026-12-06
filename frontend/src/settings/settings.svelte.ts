/**
 * User preferences, as the frontend sees them.
 *
 * Go owns the file and its validation (`internal/config`); this module holds
 * the loaded values and writes back the whole object, so keys it does not edit
 * survive a save.
 */
import { FileService, LogService } from '../../bindings/github.com/tharabyte/bava/internal/app';
import type { Settings } from '../../bindings/github.com/tharabyte/bava/internal/config/models';
import type { AutosaveMode } from '../files/autosave.svelte';
import { isLayoutEngine, type LayoutEngine } from './layout-engine';

export type SettingsIO = {
  load(): Promise<Settings>;
  /** Resolves with an error message, or '' on success. */
  save(settings: Settings): Promise<string>;
  /** Switches the live log level and saves the preference, in Go. */
  setVerbose(on: boolean): Promise<string>;
};

const overIPC: SettingsIO = {
  load: () => FileService.Settings(),
  save: (settings) => FileService.SaveSettings(settings),
  setVerbose: (on) => LogService.SetVerbose(on),
};

export { AUTOSAVE_DELAY_LIMITS } from './limits';

// Mirrors config.Defaults; a test reads config.go to hold them equal.
export const SETTINGS_DEFAULTS: Settings = {
  debounceMs: 250,
  layoutEngine: 'tala',
  autosave: 'off',
  autosaveDelayMs: 1000,
  verboseLogging: false,
  arrowBinding: true,
  midpointSnap: true,
  objectSnap: false,
  pageWidth: 'wide',
  allowAgents: false,
  agentPort: 7341,
  agentIdleMinutes: 0,
  modelWaitSeconds: 10,
  allowAIEdits: false,
  localApp: '',
  localAddress: '',
  localModel: '',
  localRoom: 4096,
  localRoomSet: false,
  localSees: 'unknown',
  onlineModels: [],
  aiConsent: false,
  aiConsentAt: '',
  activeModel: 'local',
};

function isMode(value: string): value is AutosaveMode {
  return value === 'off' || value === 'afterDelay' || value === 'onFocusChange';
}

export function createSettings(io: SettingsIO = overIPC) {
  let values = $state.raw<Settings>(SETTINGS_DEFAULTS);
  let loaded = false;
  // Each write to Go waits for the one before to answer: sent together, they
  // can reach the file in either order and an older one land last.
  let writes: Promise<unknown> = Promise.resolve();

  function inTurn(write: () => Promise<string>): Promise<string> {
    const turn = writes.then(write, write);
    writes = turn.catch(() => undefined);
    return turn;
  }

  /** Resolves with an error message, or '' once saved. */
  async function update(changes: Partial<Settings>): Promise<string> {
    if (!loaded) return 'settings have not loaded';
    const previous = values;
    values = { ...values, ...changes };
    const changed = values;
    // Sent when its turn comes, with every change made by then.
    const error = await inTurn(() => io.save(values));
    // The screen must not show a preference the file does not hold. Only this
    // change is taken back; one made since stays.
    if (error) {
      const restored = { ...values };
      for (const key of Object.keys(changes) as (keyof Settings)[]) {
        if (values[key] === changed[key]) Object.assign(restored, { [key]: previous[key] });
      }
      values = restored;
    }
    return error;
  }

  return {
    get autosave(): AutosaveMode {
      return isMode(values.autosave) ? values.autosave : 'off';
    },
    get autosaveDelayMs(): number {
      return values.autosaveDelayMs;
    },
    get verboseLogging(): boolean {
      return values.verboseLogging;
    },
    /** Whether arrow ends attach to shapes (Cmd/Ctrl turns it over for a drag). */
    get arrowBinding(): boolean {
      return values.arrowBinding;
    },
    /** Whether an arrow end snaps to a side's middle. */
    get midpointSnap(): boolean {
      return values.midpointSnap;
    },
    /** Whether a moved, resized or drawn shape snaps to other elements (Cmd/Ctrl turns it over for a drag). */
    get objectSnap(): boolean {
      return values.objectSnap === true;
    },
    /** The width a page shows at when neither it nor its Space sets one. */
    get pageWidth(): 'narrow' | 'wide' | 'full' {
      const w = values.pageWidth;
      return w === 'narrow' || w === 'full' ? w : 'wide';
    },
    /** Whether an AI agent the user runs on this computer may connect. */
    get allowAgents(): boolean {
      return values.allowAgents === true;
    },
    /** The loopback port agents connect to. */
    get agentPort(): number {
      return values.agentPort || SETTINGS_DEFAULTS.agentPort;
    },
    /** Milliseconds of quiet before a D2 render is sent. */
    get debounceMs(): number {
      const n = values.debounceMs;
      return Number.isFinite(n) && n > 0 ? n : SETTINGS_DEFAULTS.debounceMs;
    },
    /** Minutes an agent may make no call before it is let go; 0, never. */
    get agentIdleMinutes(): number {
      const n = values.agentIdleMinutes;
      return Number.isInteger(n) && n > 0 ? n : 0;
    },
    /** Seconds a question to a model app or service waits for an answer. */
    get modelWaitSeconds(): number {
      const n = values.modelWaitSeconds;
      return Number.isInteger(n) && n > 0 ? n : SETTINGS_DEFAULTS.modelWaitSeconds;
    },
    /** Whether any AI may change pages; off, it only reads and answers. */
    get allowAIEdits(): boolean {
      return values.allowAIEdits === true;
    },
    /** The engine the D2 diagram dialog opens with; one it does not know reads as TALA. */
    get layoutEngine(): LayoutEngine {
      return isLayoutEngine(values.layoutEngine) ? values.layoutEngine : 'tala';
    },

    async load(): Promise<void> {
      values = await io.load();
      loaded = true;
    },

    setAutosave: (mode: AutosaveMode) => update({ autosave: mode }),
    setAutosaveDelay: (ms: number) => update({ autosaveDelayMs: ms }),
    setLayoutEngine: (engine: LayoutEngine) => update({ layoutEngine: engine }),
    setArrowBinding: (on: boolean) => update({ arrowBinding: on }),
    setMidpointSnap: (on: boolean) => update({ midpointSnap: on }),
    setObjectSnap: (on: boolean) => update({ objectSnap: on }),
    setPageWidth: (width: 'narrow' | 'wide' | 'full') => update({ pageWidth: width }),
    /** A model on this computer, as AI settings keep it. */
    get local() {
      return {
        localApp: values.localApp ?? '',
        localAddress: values.localAddress ?? '',
        localModel: values.localModel ?? '',
        localRoom: values.localRoom || SETTINGS_DEFAULTS.localRoom,
        localRoomSet: values.localRoomSet === true,
        localSees: values.localSees || 'unknown',
      };
    },
    setLocal: (changes: Partial<Pick<Settings, 'localApp' | 'localAddress' | 'localModel' | 'localRoom' | 'localRoomSet' | 'localSees'>>) => update(changes),
    /** Online models (no keys), the consent and which model answers. */
    get online() {
      return (values.onlineModels ?? []) as import('./online-models.svelte').OnlineModel[];
    },
    get aiConsent(): boolean {
      return values.aiConsent === true;
    },
    get activeModel(): string {
      return values.activeModel || 'local';
    },
    saveAI: (changes: Partial<Pick<Settings, 'onlineModels' | 'aiConsent' | 'aiConsentAt' | 'activeModel'>>) => update(changes),
    setAllowAgents: (on: boolean) => update({ allowAgents: on }),
    setAgentPort: (port: number) => update({ agentPort: port }),
    setAgentIdleMinutes: (minutes: number) => update({ agentIdleMinutes: minutes }),
    setModelWaitSeconds: (seconds: number) => update({ modelWaitSeconds: seconds }),
    setAllowAIEdits: (on: boolean) => update({ allowAIEdits: on }),

    /**
     * Go owns this one: it changes the live log level too. Saving it here as
     * well would race Go's write of the same file.
     */
    async setVerboseLogging(on: boolean): Promise<string> {
      // In turn with the saves, so one sent after carries the new value.
      return inTurn(async () => {
        const error = await io.setVerbose(on);
        if (!error) values = { ...values, verboseLogging: on };
        return error;
      });
    },
  };
}

export type SettingsState = ReturnType<typeof createSettings>;
