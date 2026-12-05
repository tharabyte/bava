/**
 * "Online models" in AI settings. The user picks a service and its usual
 * address is filled in; Check key asks the service which models the key can
 * use and sends nothing else; the first model added needs the consent box
 * ticked. The key goes to Go, which keeps it in the password safe; it never
 * reaches the settings. Remove deletes a model's key; Withdraw deletes every
 * key, the models and the consent.
 */
export type Service = { id: string; name: string; address: string; format: string };

export type OnlineModel = { id: string; name: string; service: string; address: string; model: string; room: number; roomSet: boolean };

export type CheckResult = { models: string[] | null; rooms: Record<string, number> | null; problem: string; cause: string };

/** Go's ModelService, as settings need it. */
export type OnlineIO = {
  services(): Promise<Service[]>;
  checkKey(service: string, address: string, key: string): Promise<CheckResult>;
  add(model: OnlineModel, key: string): Promise<{ id: string; kept: boolean; problem: string }>;
  /** Why the safe kept the key, or ''. */
  remove(id: string): Promise<string>;
  withdraw(): Promise<string>;
};

/** The settings as these models need them. */
export type OnlineStore = {
  readonly online: OnlineModel[];
  readonly consent: boolean;
  readonly active: string;
  /** Whether a model on this computer is set up to answer. */
  readonly localSetUp: boolean;
  save(changes: { onlineModels?: OnlineModel[]; aiConsent?: boolean; aiConsentAt?: string; activeModel?: string }): Promise<string>;
};

/** An online model's room when the service does not say. */
export const ONLINE_ROOM = 128_000;

export const LOCAL_MODEL = 'local';

function createForm(services: () => Service[], consented: () => boolean, io: OnlineIO) {
  let service = $state('');
  let address = $state('');
  let key = $state('');
  let name = $state('');
  let models = $state.raw<string[]>([]);
  let rooms: Record<string, number> = {};
  let model = $state('');
  let agreed = $state(false);
  let problem = $state('');
  let cause = $state('');
  let checking = $state(false);
  // A check answered after the key or the address changed is dropped.
  let asked = 0;

  const forget = () => {
    asked += 1;
    models = [];
    model = '';
    problem = '';
    cause = '';
  };

  return {
    get service() {
      return service;
    },
    get address() {
      return address;
    },
    set address(next: string) {
      address = next.trim();
      forget();
    },
    get key() {
      return key;
    },
    set key(next: string) {
      key = next.trim();
      forget();
    },
    get name() {
      return name;
    },
    set name(next: string) {
      name = next;
    },
    get models() {
      return models;
    },
    get model() {
      return model;
    },
    set model(next: string) {
      model = next;
    },
    get agreed() {
      return agreed;
    },
    set agreed(on: boolean) {
      agreed = on;
    },
    get problem() {
      return problem;
    },
    get cause() {
      return cause;
    },
    get checking() {
      return checking;
    },
    /** The consent statement shows the first time only. */
    get needsConsent() {
      return !consented();
    },
    get canAdd(): boolean {
      return model !== '' && name.trim() !== '' && key !== '' && address !== '' && (consented() || agreed);
    },
    get room(): number {
      return rooms[model] ?? ONLINE_ROOM;
    },
    pickService(id: string) {
      service = id;
      address = services().find((s) => s.id === id)?.address ?? '';
      if (!name.trim()) name = services().find((s) => s.id === id && s.id !== 'other')?.name ?? '';
      forget();
    },
    async check() {
      if (!key || !address) return;
      const ask = ++asked;
      checking = true;
      const answer = await io.checkKey(service, address, key);
      if (ask !== asked) return;
      checking = false;
      problem = answer.problem;
      cause = answer.cause;
      models = answer.models ?? [];
      rooms = answer.rooms ?? {};
      model = models[0] ?? '';
    },
    reset() {
      service = '';
      address = '';
      key = '';
      name = '';
      agreed = false;
      checking = false;
      rooms = {};
      forget();
    },
  };
}

export function createOnlineModels(io: OnlineIO, store: OnlineStore) {
  let services = $state.raw<Service[]>([]);
  let adding = $state(false);
  let problem = $state('');
  let kept = $state(true);
  const form = createForm(() => services, () => store.consent, io);

  return {
    form,
    get services() {
      return services;
    },
    get adding() {
      return adding;
    },
    /** Why the last add failed, as a code the window words. */
    get problem() {
      return problem;
    },
    /** False when this system has no password safe: the key lasts until bava quits. */
    get kept() {
      return kept;
    },
    async startAdding() {
      if (services.length === 0) services = (await io.services()) ?? [];
      form.reset();
      problem = '';
      adding = true;
    },
    cancel() {
      form.reset();
      adding = false;
    },
    async add() {
      if (!form.canAdd) return;
      const agreedNow = !store.consent;
      // A timestamp written once, never kept as state.
      // eslint-disable-next-line svelte/prefer-svelte-reactivity
      if (agreedNow) await store.save({ aiConsent: true, aiConsentAt: new Date().toISOString() });
      const entry: OnlineModel = { id: '', name: form.name.trim(), service: form.service, address: form.address, model: form.model, room: form.room, roomSet: false };
      const added = await io.add(entry, form.key);
      if (added.problem) {
        problem = added.problem;
        // Agreed for a model that was not added: the agreement goes with it.
        if (agreedNow) await store.save({ aiConsent: false, aiConsentAt: '' });
        return;
      }
      kept = added.kept;
      // With nothing on this computer to answer, the model just added answers.
      const answers = store.active === LOCAL_MODEL && !store.localSetUp ? { activeModel: added.id } : {};
      await store.save({ onlineModels: [...store.online, { ...entry, id: added.id }], ...answers });
      form.reset();
      adding = false;
    },
    async remove(id: string) {
      problem = await io.remove(id);
      if (problem) return;
      await store.save({ onlineModels: store.online.filter((m) => m.id !== id), ...(store.active === id ? { activeModel: LOCAL_MODEL } : {}) });
    },
    async withdraw() {
      problem = await io.withdraw();
      if (problem) return;
      await store.save({ onlineModels: [], aiConsent: false, aiConsentAt: '', activeModel: LOCAL_MODEL });
    },
    async setActive(id: string) {
      await store.save({ activeModel: id });
    },
  };
}

export type OnlineModels = ReturnType<typeof createOnlineModels>;
