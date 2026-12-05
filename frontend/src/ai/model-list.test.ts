import { describe, expect, it } from 'vitest';
import { modelLabel, modelMenu } from './model-list';

const online = [
  { id: 'm1', name: 'Work account', service: 'anthropic', address: '', model: 'claude-x', room: 1, roomSet: false },
  { id: 'm2', name: 'Personal', service: 'openai', address: '', model: 'gpt-x', room: 1, roomSet: false },
];

describe('which model answers', () => {
  it('the list holds the local model then the online ones', () => {
    const menu = modelMenu({ local: 'qwen3:8b', localApp: 'Ollama', online, active: 'm1' });
    expect(menu.map((n) => (n.kind === 'separator' ? '---' : n.kind === 'heading' ? `[${n.label}]` : `${n.label}${n.kind === 'item' && n.checked ? '*' : ''}`))).toEqual([
      '[This computer]',
      'qwen3:8b',
      '[Online]',
      'Work account*',
      'Personal',
      '---',
      'AI settings',
    ]);
    const work = menu.find((n) => n.kind === 'item' && n.id === 'model:m1');
    expect(work?.kind === 'item' && work.hint).toBe('claude-x');
  });

  it('leaves out what is not set up', () => {
    const menu = modelMenu({ local: '', localApp: '', online, active: 'm2' });
    expect(menu.some((n) => n.kind === 'heading' && n.label === 'This computer')).toBe(false);
  });

  it('labels the answering model', () => {
    expect(modelLabel({ local: 'qwen3:8b', localApp: 'Ollama', online, active: 'local' })).toBe('qwen3:8b · this computer');
    expect(modelLabel({ local: 'qwen3:8b', localApp: 'Ollama', online, active: 'm1' })).toBe('claude-x · Work account');
  });

  // The picker stays reachable: an online model is there to pick even when
  // the one chosen is not set up.
  it('asks for a choice when the one chosen is not set up', () => {
    expect(modelLabel({ local: '', localApp: '', online, active: 'local' })).toBe('Choose a model');
    expect(modelLabel({ local: '', localApp: '', online: [], active: 'local' })).toBe('');
  });
});
