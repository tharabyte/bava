import { describe, expect, it, vi } from 'vitest';
import { messages } from '../i18n/messages';
import { createOnlineModels, type OnlineIO, type OnlineModel, type OnlineStore } from './online-models.svelte';

const SERVICES = [
  { id: 'openai', name: 'OpenAI', address: 'https://api.openai.com/v1', format: 'common' },
  { id: 'anthropic', name: 'Anthropic', address: 'https://api.anthropic.com', format: 'anthropic' },
  { id: 'other', name: 'Other', address: '', format: 'common' },
];

function store(start: Partial<{ online: OnlineModel[]; consent: boolean; active: string; localSetUp: boolean }> = {}) {
  const localSetUp = start.localSetUp ?? false;
  let state = { online: [] as OnlineModel[], consent: false, consentAt: '', active: 'local', ...start };
  const saved: unknown[] = [];
  const s: OnlineStore & { saved: unknown[] } = {
    get online() {
      return state.online;
    },
    get consent() {
      return state.consent;
    },
    get active() {
      return state.active;
    },
    localSetUp,
    save: vi.fn(async (changes) => {
      saved.push(changes);
      state = {
        online: changes.onlineModels ?? state.online,
        consent: changes.aiConsent ?? state.consent,
        consentAt: changes.aiConsentAt ?? state.consentAt,
        active: changes.activeModel ?? state.active,
        localSetUp,
      };
      return '';
    }),
    saved,
  };
  return s;
}

function io(over: Partial<OnlineIO> = {}): OnlineIO {
  return {
    services: vi.fn(async () => SERVICES),
    checkKey: vi.fn(async () => ({ models: ['claude-x', 'claude-y'], rooms: {}, problem: '', cause: '' })),
    add: vi.fn(async () => ({ id: 'm1', kept: true, problem: '' })),
    remove: vi.fn(async () => ''),
    withdraw: vi.fn(async () => ''),
    checkSavedKey: vi.fn(async () => ({ models: ['claude-y', 'claude-x'], rooms: { 'claude-y': 200000 }, problem: '', cause: '' })),
    ...over,
  };
}

describe('online models in AI settings', () => {
  // A safe that stayed locked still holds the key: the model is not dropped as if its key were gone.
  it('keeps a model whose key is in a safe that stayed locked, with why', async () => {
    const s = store({ consent: true, online: [{ id: 'w', name: 'Work', service: 'anthropic', address: 'https://api.anthropic.com', model: 'claude-x', room: 200000, roomSet: false }] });
    const m = createOnlineModels(io({ remove: vi.fn(async () => 'keysLocked'), withdraw: vi.fn(async () => 'keysLocked') }), s);
    await m.remove('w');
    expect(m.problem).toBe('keysLocked');
    await m.withdraw();
    expect(m.problem).toBe('keysLocked');
    expect(s.online).toHaveLength(1);
    expect(s.consent).toBe(true);
  });

  // The safe could not be reached: the models go, with a word about what it may still hold.
  it('drops the models when the safe is gone, and says a key may stay in it', async () => {
    const entry = (id: string) => ({ id, name: id, service: 'anthropic', address: 'https://api.anthropic.com', model: 'claude-x', room: 200000, roomSet: false });
    const s = store({ consent: true, online: [entry('a'), entry('b')] });
    const m = createOnlineModels(io({ remove: vi.fn(async () => 'keyMayStay'), withdraw: vi.fn(async () => 'keyMayStay') }), s);
    await m.remove('a');
    expect(m.problem).toBe('keyMayStay');
    expect(s.online.map((o) => o.id)).toEqual(['b']);
    await m.withdraw();
    expect(m.problem).toBe('keyMayStay');
    expect(s.online).toEqual([]);
    expect(s.consent).toBe(false);
  });

  // With nothing on this computer to answer, the model just added answers.
  it('makes the model added answer when this computer has none set up', async () => {
    const s = store({ consent: true });
    const m = createOnlineModels(io(), s);
    await m.startAdding();
    m.form.pickService('anthropic');
    m.form.key = 'sk-x';
    await m.form.check();
    await m.add();
    expect(s.active).toBe('m1');
  });

  it('leaves the model answering as it is when this computer has one set up', async () => {
    const s = store({ consent: true, localSetUp: true });
    const m = createOnlineModels(io(), s);
    await m.startAdding();
    m.form.pickService('anthropic');
    m.form.key = 'sk-x';
    await m.form.check();
    await m.add();
    expect(s.active).toBe('local');
  });

  // The key edited while it was being checked: the check's answer is dropped,
  // and the form stayed on Checking... for good.
  it('a key edited mid-check leaves Checking', async () => {
    let answer: (a: { models: string[]; rooms: Record<string, number>; problem: string; cause: string }) => void = () => {};
    const m = createOnlineModels(io({ checkKey: vi.fn(() => new Promise<{ models: string[]; rooms: Record<string, number>; problem: string; cause: string }>((done) => (answer = done))) }), store({ consent: true }));
    await m.startAdding();
    m.form.pickService('anthropic');
    m.form.key = 'sk-x';
    const checking = m.form.check();
    expect(m.form.checking).toBe(true);
    m.form.key = 'sk-y';
    answer({ models: ['claude-x'], rooms: {}, problem: '', cause: '' });
    await checking;
    expect(m.form.checking).toBe(false);
    expect(m.form.models).toEqual([]);
  });

  // Nothing reaches an online service before the user agrees.
  it('checks a key only once the box is ticked, or consent was given', async () => {
    const fake = io();
    const m = createOnlineModels(fake, store({ consent: false }));
    await m.startAdding();
    m.form.pickService('anthropic');
    m.form.key = 'sk-x';
    await m.form.check();
    expect(fake.checkKey).not.toHaveBeenCalled();
    m.form.agreed = true;
    await m.form.check();
    expect(fake.checkKey).toHaveBeenCalledWith('anthropic', 'https://api.anthropic.com', 'sk-x', true);
  });

  it('picking a service fills its address', async () => {
    const m = createOnlineModels(io(), store());
    await m.startAdding();
    m.form.pickService('anthropic');
    expect(m.form.address).toBe('https://api.anthropic.com');
    m.form.pickService('other');
    expect(m.form.address).toBe('');
  });

  it('nothing is called before Check key', async () => {
    const fake = io();
    const m = createOnlineModels(fake, store());
    await m.startAdding();
    m.form.pickService('openai');
    m.form.key = 'sk-x';
    m.form.agreed = true;
    expect(fake.checkKey).not.toHaveBeenCalled();
    await m.form.check();
    expect(fake.checkKey).toHaveBeenCalledWith('openai', 'https://api.openai.com/v1', 'sk-x', true);
    expect(m.form.models).toEqual(['claude-x', 'claude-y']);
    expect(m.form.model).toBe('claude-x');
  });

  it('Add needs the box ticked the first time only', async () => {
    const s = store();
    const m = createOnlineModels(io(), s);
    await m.startAdding();
    m.form.pickService('anthropic');
    m.form.key = 'sk-x';
    m.form.name = 'Work account';
    m.form.agreed = true;
    await m.form.check();
    m.form.agreed = false;
    expect(m.form.needsConsent).toBe(true);
    expect(m.form.canAdd).toBe(false);
    m.form.agreed = true;
    expect(m.form.canAdd).toBe(true);
    await m.add();
    expect(s.consent).toBe(true);
    await m.startAdding();
    expect(m.form.needsConsent).toBe(false);
  });

  it('the key never reaches the settings store', async () => {
    const s = store({ consent: true });
    const m = createOnlineModels(io(), s);
    await m.startAdding();
    m.form.pickService('anthropic');
    m.form.key = 'sk-very-secret';
    m.form.name = 'Work account';
    await m.form.check();
    await m.add();
    expect(JSON.stringify(s.saved)).not.toContain('sk-very-secret');
    expect(s.online).toEqual([{ id: 'm1', name: 'Work account', service: 'anthropic', address: 'https://api.anthropic.com', model: 'claude-x', room: 128000, roomSet: false }]);
    expect(m.adding).toBe(false);
  });

  it('a refused key shows why, and adds nothing', async () => {
    const m = createOnlineModels(io({ checkKey: vi.fn(async () => ({ models: [], rooms: {}, problem: 'badKey', cause: 'the service answered 401' })) }), store({ consent: true }));
    await m.startAdding();
    m.form.pickService('openai');
    m.form.key = 'wrong';
    await m.form.check();
    expect(m.form.problem).toBe('badKey');
    expect(m.form.canAdd).toBe(false);
  });

  it('Remove deletes its key and, if it answered, the local model answers', async () => {
    const fake = io();
    const s = store({ consent: true, active: 'm1', online: [{ id: 'm1', name: 'A', service: 'openai', address: '', model: 'x', room: 1, roomSet: false }] });
    const m = createOnlineModels(fake, s);
    await m.remove('m1');
    expect(fake.remove).toHaveBeenCalledWith('m1');
    expect(s.online).toEqual([]);
    expect(s.active).toBe('local');
  });

  it('Withdraw clears the models and the consent', async () => {
    const fake = io();
    const s = store({ consent: true, active: 'm1', online: [{ id: 'm1', name: 'A', service: 'openai', address: '', model: 'x', room: 1, roomSet: false }] });
    const m = createOnlineModels(fake, s);
    await m.withdraw();
    expect(fake.withdraw).toHaveBeenCalled();
    expect(s.online).toEqual([]);
    expect(s.consent).toBe(false);
    expect(s.active).toBe('local');
  });

  it('room from the service where it says', async () => {
    const s = store({ consent: true });
    const m = createOnlineModels(io({ checkKey: vi.fn(async () => ({ models: ['a/b'], rooms: { 'a/b': 200000 }, problem: '', cause: '' })) }), s);
    await m.startAdding();
    m.form.pickService('openai');
    m.form.key = 'k';
    m.form.name = 'Router';
    await m.form.check();
    await m.add();
    expect(s.online[0].room).toBe(200000);
  });

  it('a key the safe kept stops Remove and Withdraw, and says why', async () => {
    const s = store({ consent: true, online: [{ id: 'm1', name: 'A', service: 'openai', address: '', model: 'x', room: 1, roomSet: false }] });
    const m = createOnlineModels(io({ remove: vi.fn(async () => 'safe: refused'), withdraw: vi.fn(async () => 'safe: refused') }), s);
    await m.remove('m1');
    expect(s.online).toHaveLength(1);
    expect(m.problem).toBe('safe: refused');
    await m.withdraw();
    expect(s.consent).toBe(true);
  });

  // Not "cannot get to the key", which the user has just typed.
  it('says a model was not added when the safe did not answer', async () => {
    const s = store({ consent: true });
    const m = createOnlineModels(io({ add: vi.fn(async () => ({ id: '', kept: false, problem: 'keysAway' })) }), s);
    await m.startAdding();
    m.form.pickService('openai');
    m.form.key = 'k';
    m.form.name = 'A';
    await m.form.check();
    await m.add();
    expect(m.problem).toBe('keysAwayAdding');
    expect(messages['ai.error.keysAwayAdding']).toContain('was not added');
    expect(m.adding).toBe(true);
    expect(s.online).toEqual([]);
  });

  it('a model not added takes back the agreement given for it', async () => {
    const s = store();
    const m = createOnlineModels(io({ add: vi.fn(async () => ({ id: '', kept: false, problem: 'safe: locked' })) }), s);
    await m.startAdding();
    m.form.pickService('openai');
    m.form.key = 'k';
    m.form.name = 'A';
    await m.form.check();
    m.form.agreed = true;
    await m.add();
    expect(s.consent).toBe(false);
  });
});

describe('editing an online model', () => {
  const work: OnlineModel = { id: 'm1', name: 'Work account', service: 'anthropic', address: 'https://api.anthropic.com', model: 'claude-x', room: 64000, roomSet: true };

  it('Edit fills the name and model, the service fixed', async () => {
    const m = createOnlineModels(io(), store({ online: [work], consent: true, active: 'm1' }));
    await m.startEditing('m1');
    expect(m.editing).toBe('m1');
    expect(m.adding).toBe(false);
    expect([m.form.service, m.form.address, m.form.name, m.form.model]).toEqual(['anthropic', 'https://api.anthropic.com', 'Work account', 'claude-x']);
  });

  it('Edit lists models with the saved key, never asking for it', async () => {
    const fake = io();
    const m = createOnlineModels(fake, store({ online: [work], consent: true }));
    await m.startEditing('m1');
    expect(fake.checkSavedKey).toHaveBeenCalledWith('m1');
    expect(fake.checkKey).not.toHaveBeenCalled();
    expect(m.form.key).toBe('');
    expect(m.form.models).toEqual(['claude-y', 'claude-x']);
    // The model it has stays chosen.
    expect(m.form.model).toBe('claude-x');
  });

  it('a model whose key is gone says so', async () => {
    const m = createOnlineModels(io({ checkSavedKey: vi.fn(async () => ({ models: [], rooms: {}, problem: 'noKey', cause: '' })) }), store({ online: [work], consent: true }));
    await m.startEditing('m1');
    expect(m.form.problem).toBe('noKey');
    expect(m.canSave).toBe(false);
  });

  it('Save keeps the id and the model answering, and adds nothing', async () => {
    const fake = io();
    const s = store({ online: [work], consent: true, active: 'm1' });
    const m = createOnlineModels(fake, s);
    await m.startEditing('m1');
    m.form.name = 'Team';
    m.form.model = 'claude-y';
    await m.save();
    expect(s.online).toEqual([{ id: 'm1', name: 'Team', service: 'anthropic', address: 'https://api.anthropic.com', model: 'claude-y', room: 200000, roomSet: false }]);
    expect(s.active).toBe('m1');
    expect(fake.add).not.toHaveBeenCalled();
    expect(m.editing).toBe('');
  });

  it('a name only keeps the room the user set', async () => {
    const s = store({ online: [work], consent: true });
    const m = createOnlineModels(io(), s);
    await m.startEditing('m1');
    m.form.name = 'Team';
    await m.save();
    expect(s.online[0]).toMatchObject({ name: 'Team', model: 'claude-x', room: 64000, roomSet: true });
  });

  it('Save needs a name and a model', async () => {
    const m = createOnlineModels(io(), store({ online: [work], consent: true }));
    await m.startEditing('m1');
    m.form.name = '  ';
    expect(m.canSave).toBe(false);
  });
});

