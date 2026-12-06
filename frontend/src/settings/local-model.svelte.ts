/**
 * "Models on this computer" in AI settings. The user picks the kind of app
 * and bava fills in its usual address, which they can change. bava calls
 * that address only on Connect and on choosing a model, never by itself.
 * The room is the app's figure for the model, or 4,096 where it says
 * nothing, and the user can set their own.
 */
import { t } from '../i18n/t';

export type LocalSettings = {
  localApp: string;
  localAddress: string;
  localModel: string;
  localRoom: number;
  localRoomSet: boolean;
  localSees: string;
};

export type ModelReport = { room: number; roomTold: boolean; sees: string };

/** Go's ModelService, as settings need it. */
export type ModelIO = {
  connect(kind: string, address: string): Promise<{ models: string[]; problem: string }>;
  read(kind: string, address: string, model: string): Promise<ModelReport>;
};

export const LOCAL_APPS = ['ollama', 'lmstudio', 'other'] as const;
export type LocalApp = (typeof LOCAL_APPS)[number];

const USUAL: Record<LocalApp, string> = {
  ollama: 'http://localhost:11434',
  lmstudio: 'http://localhost:1234',
  other: '',
};

export type LocalState = 'notConnected' | 'connecting' | 'connected' | 'failed';

/** Where the room shown came from: the app, the usual default, or the user. Unknown before Connect. */
export type RoomFrom = 'app' | 'default' | 'you' | 'unknown';

export function createLocalModel(io: ModelIO, store: { readonly local: LocalSettings; setLocal(changes: Partial<LocalSettings>): Promise<string> }) {
  let state = $state<LocalState>('notConnected');
  let models = $state.raw<string[]>([]);
  let problem = $state('');
  let told = $state<boolean | null>(null);
  // Each question to the app is numbered; an answer to an older one, asked
  // before the app or address changed, is dropped.
  let asked = 0;

  async function read(model: string) {
    const ask = ++asked;
    const { localApp, localAddress, localRoomSet } = store.local;
    const report = await io.read(localApp, localAddress, model);
    if (ask !== asked) return;
    told = report.roomTold;
    await store.setLocal(localRoomSet ? { localSees: report.sees } : { localRoom: report.room, localSees: report.sees });
  }

  return {
    get state() {
      return state;
    },
    get models() {
      return models;
    },
    get problem() {
      return problem;
    },
    /** Whether chats can be sent: an address and a model are saved. */
    get setUp(): boolean {
      return store.local.localAddress !== '' && store.local.localModel !== '';
    },
    get roomFrom(): RoomFrom {
      if (store.local.localRoomSet) return 'you';
      if (told === null) return 'unknown';
      return told ? 'app' : 'default';
    },
    async pickApp(kind: LocalApp) {
      asked += 1;
      state = 'notConnected';
      models = [];
      told = null;
      await store.setLocal({ localApp: kind, localAddress: USUAL[kind], localModel: '' });
    },
    async setAddress(address: string) {
      asked += 1;
      state = 'notConnected';
      models = [];
      await store.setLocal({ localAddress: address.trim() });
    },
    async connect() {
      state = 'connecting';
      problem = '';
      const ask = ++asked;
      const { localApp, localAddress } = store.local;
      // A call that fails outright is a failed Connect, never one left running.
      const answer = await io.connect(localApp, localAddress).catch(() => ({ models: [] as string[], problem: t('settings.ai.local.unfinished') }));
      if (ask !== asked) return;
      if (answer.problem) {
        state = 'failed';
        problem = answer.problem;
        models = [];
        return;
      }
      models = answer.models ?? [];
      state = 'connected';
      const chosen = models.includes(store.local.localModel) ? store.local.localModel : (models[0] ?? '');
      if (chosen !== store.local.localModel) await store.setLocal({ localModel: chosen });
      if (chosen) await read(chosen);
    },
    async choose(model: string) {
      await store.setLocal({ localModel: model });
      await read(model);
    },
    async setRoom(room: number) {
      if (!Number.isFinite(room) || room < 1) return;
      await store.setLocal({ localRoom: Math.round(room), localRoomSet: true });
    },
  };
}

export type LocalModel = ReturnType<typeof createLocalModel>;
