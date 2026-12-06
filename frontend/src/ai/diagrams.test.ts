import { describe, expect, it, vi } from 'vitest';
import layout from '../canvas/import/__fixtures__/containers.json';
import type { SceneElement } from '../canvas/scene';
import { expandDiagrams, type DiagramTools } from './diagrams';
import type { PageEdit } from './page-edits';
import { PLACE_GAP } from './place';

const tools = (): DiagramTools => ({
  fit: vi.fn(),
  resolveIcon: () => null,
  measureText: (_element, text) => ({ width: text.length * 8, height: 16 }),
});

const rect = (id: string, x: number, y: number) => ({ id, type: 'rect', x, y, w: 100, h: 50, z: 1 }) as SceneElement;
const left = (elements: SceneElement[]) => Math.min(...elements.map((e) => e.x));
const right = (elements: SceneElement[]) => Math.max(...elements.map((e) => e.x + e.w));
const top = (elements: SceneElement[]) => Math.min(...elements.map((e) => e.y));
const inserted = (edit: PageEdit, at: number) => {
  const op = edit.canvas![at];
  if (op.op !== 'insert') throw new Error(`op ${at} is ${op.op}, not an insert`);
  return op.elements;
};

describe('a diagram the AI drew', () => {
  it('leaves a change with no diagram as it was', () => {
    const edit: PageEdit = { version: 'v1', canvas: [{ op: 'remove', id: 'a' }] };
    expect(expandDiagrams(edit, [], tools())).toBe(edit);
  });

  it('becomes elements put in beside what the canvas holds, the other changes kept in order', () => {
    const existing = [rect('a', 0, 40), rect('b', 300, 200)];
    const edit: PageEdit = { version: 'v1', canvas: [{ op: 'remove', id: 'b' }, { op: 'diagram', layout }, { op: 'update', id: 'a', set: { fill: 'blue' } }] };
    const out = expandDiagrams(edit, existing, tools());
    expect(out.version).toBe('v1');
    expect(out.canvas![0]).toEqual({ op: 'remove', id: 'b' });
    expect(out.canvas![2]).toEqual({ op: 'update', id: 'a', set: { fill: 'blue' } });
    const placed = inserted(out, 1);
    expect(placed.filter((e) => e.type === 'arrow')).toHaveLength(layout.connections.length);
    expect(left(placed)).toBe(right(existing) + PLACE_GAP);
    expect(top(placed)).toBe(top(existing));
  });

  it('puts a second diagram beside the first', () => {
    const edit: PageEdit = { version: 'v1', canvas: [{ op: 'diagram', layout }, { op: 'diagram', layout }] };
    const out = expandDiagrams(edit, [rect('a', 0, 0)], tools());
    const first = inserted(out, 0);
    const second = inserted(out, 1);
    expect(left(second)).toBe(right(first) + PLACE_GAP);
  });

  it('has its shapes fitted as the canvas draws them', () => {
    const t = tools();
    expandDiagrams({ version: 'v1', canvas: [{ op: 'diagram', layout }] }, [], t);
    const fitted = vi.mocked(t.fit).mock.calls.map(([element]) => (element as { label?: string }).label);
    expect(fitted).toEqual(expect.arrayContaining(['Source Editor', 'Compile']));
  });
});
