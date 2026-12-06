import { describe, expect, it, vi } from 'vitest';
import { createLocalModel, type LocalSettings, type ModelIO } from './local-model.svelte';

function store(start: Partial<LocalSettings> = {}) {
  let local: LocalSettings = { localApp: '', localAddress: '', localModel: '', localRoom: 4096, localRoomSet: false, localSees: 'unknown', ...start };
  return {
    get local() {
      return local;
    },
    setLocal: vi.fn(async (changes: Partial<LocalSettings>) => {
      local = { ...local, ...changes };
      return '';
    }),
  };
}

function io(over: Partial<ModelIO> = {}): ModelIO {
  return {
    connect: vi.fn(async () => ({ models: ['qwen3:8b', 'llama3.2:3b'], problem: '' })),
    read: vi.fn(async () => ({ room: 32768, roomTold: true, sees: 'yes' })),
    ...over,
  };
}

describe('a model on this computer', () => {
  it('picking an app fills its usual address', async () => {
    const s = store();
    const m = createLocalModel(io(), s);
    await m.pickApp('ollama');
    expect(s.local.localAddress).toBe('http://localhost:11434');
    await m.pickApp('lmstudio');
    expect(s.local.localAddress).toBe('http://localhost:1234');
  });

  it('Other starts empty', async () => {
    const s = store({ localApp: 'ollama', localAddress: 'http://localhost:11434' });
    await createLocalModel(io(), s).pickApp('other');
    expect(s.local.localAddress).toBe('');
  });

  it('nothing is called until Connect', async () => {
    const fake = io();
    const s = store();
    const m = createLocalModel(fake, s);
    await m.pickApp('ollama');
    await m.setAddress('http://localhost:11500');
    expect(fake.connect).not.toHaveBeenCalled();
    expect(fake.read).not.toHaveBeenCalled();
    expect(m.state).toBe('notConnected');
    await m.connect();
    expect(fake.connect).toHaveBeenCalledWith('ollama', 'http://localhost:11500');
    expect(m.state).toBe('connected');
    expect(m.models).toEqual(['qwen3:8b', 'llama3.2:3b']);
  });

  it('connecting chooses the first model when none is chosen, and reads its room', async () => {
    const s = store({ localApp: 'ollama', localAddress: 'http://localhost:11434' });
    const m = createLocalModel(io(), s);
    await m.connect();
    expect(s.local.localModel).toBe('qwen3:8b');
    expect(s.local.localRoom).toBe(32768);
    expect(s.local.localSees).toBe('yes');
    expect(m.roomFrom).toBe('app');
  });

  it('Room says where it came from', async () => {
    const s = store({ localApp: 'other', localAddress: 'http://localhost:8080' });
    const m = createLocalModel(io({ read: vi.fn(async () => ({ room: 4096, roomTold: false, sees: 'unknown' })) }), s);
    await m.connect();
    expect(m.roomFrom).toBe('default');
    await m.setRoom(8192);
    expect(m.roomFrom).toBe('you');
  });

  it('a typed room is kept', async () => {
    const s = store({ localApp: 'ollama', localAddress: 'http://localhost:11434', localModel: 'qwen3:8b', localRoom: 16000, localRoomSet: true });
    const m = createLocalModel(io(), s);
    await m.connect();
    expect(s.local.localRoom).toBe(16000);
    expect(m.roomFrom).toBe('you');
  });

  it('says why nothing answered', async () => {
    const s = store({ localApp: 'ollama', localAddress: 'http://localhost:11434' });
    const m = createLocalModel(io({ connect: vi.fn(async () => ({ models: [], problem: 'nothing answered at http://localhost:11434' })) }), s);
    await m.connect();
    expect(m.state).toBe('failed');
    expect(m.problem).toContain('nothing answered');
  });

  // The call to Go failing outright left the button on Connecting... for good.
  it('a Connect that fails outright says why, and can be tried again', async () => {
    const s = store({ localApp: 'ollama', localAddress: 'http://localhost:11434' });
    const m = createLocalModel(io({ connect: vi.fn(async () => Promise.reject(new Error('the window lost Go'))) }), s);
    await m.connect();
    expect(m.state).toBe('failed');
    expect(m.problem).toBe('Connect did not finish. Try again.');
  });

  it('is set up once an address and a model are saved', () => {
    expect(createLocalModel(io(), store()).setUp).toBe(false);
    expect(createLocalModel(io(), store({ localApp: 'ollama', localAddress: 'http://localhost:11434', localModel: 'qwen3:8b' })).setUp).toBe(true);
  });

  it('drops a Connect answered after the app or address changed', async () => {
    let answer: (value: { models: string[]; problem: string }) => void = () => {};
    const s = store({ localApp: 'ollama', localAddress: 'http://localhost:11434' });
    const m = createLocalModel(io({ connect: vi.fn(() => new Promise<{ models: string[]; problem: string }>((resolve) => (answer = resolve))) }), s);
    const pending = m.connect();
    await m.pickApp('lmstudio');
    answer({ models: ['old-app-model'], problem: '' });
    await pending;
    expect(m.state).toBe('notConnected');
    expect(m.models).toEqual([]);
    expect(s.local.localModel).toBe('');
  });
});
