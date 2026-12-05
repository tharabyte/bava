import { describe, expect, it } from 'vitest';
import { answeredBy } from './answered-by';

const work = { id: 'm1', name: 'Work', service: 'google', address: '', model: 'gemini-3.8-flash', room: 1, roomSet: false };
const services = [{ id: 'google', name: 'Google', address: '', format: 'common' }];
const base = { online: [work], services, active: 'm1', local: 'qwen3:8b' };

describe('what an error card says answered', () => {
  it('the online model answering, with its service', () => {
    expect(answeredBy(base)).toBe('gemini-3.8-flash · Google');
    expect(answeredBy({ ...base, model: 'gemini-3.8-flash' })).toBe('gemini-3.8-flash · Google');
  });

  it('the model on this computer when it answers', () => {
    expect(answeredBy({ ...base, active: 'local' })).toBe('qwen3:8b · this computer');
    expect(answeredBy({ ...base, model: 'qwen3:8b' })).toBe('qwen3:8b · this computer');
  });

  // An older error after its model was edited or removed: the model alone, never a guessed service.
  it('a model no longer set up is named alone', () => {
    expect(answeredBy({ ...base, model: 'gemini-2.0-flash' })).toBe('gemini-2.0-flash');
    expect(answeredBy({ ...base, online: [], active: 'local', local: '', model: 'gemini-3.8-flash' })).toBe('gemini-3.8-flash');
  });

  it('nothing when no model is known', () => {
    expect(answeredBy({ ...base, online: [], active: 'local', local: '' })).toBe('');
  });
});
