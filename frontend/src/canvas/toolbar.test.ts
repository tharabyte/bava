import { describe, expect, it } from 'vitest';
import { splitForWidth, toolbarFor } from './toolbar';
import { controlOptions } from './property-options';
import type { SceneData } from './scene';

const scene: SceneData = {
  elements: [
    { id: 'r', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 1 },
    { id: 'l', type: 'line', x: 0, y: 0, w: 10, h: 10, z: 2, points: [0, 0, 10, 10] },
    { id: 't', type: 'text', x: 0, y: 0, w: 10, h: 10, z: 3, text: 'x', measuredWidth: 10, measuredHeight: 10 },
  ] as never,
};

describe('the selection toolbar', () => {
  it('is hidden with nothing selected', () => {
    expect(toolbarFor(scene, []).visible).toBe(false);
  });

  it('offers the colours the selection takes, the union for a mixed selection', () => {
    expect(toolbarFor(scene, ['r']).styles).toEqual(['fill', 'stroke', 'color']);
    expect(toolbarFor(scene, ['l']).styles).toEqual(['stroke']);
    expect(toolbarFor(scene, ['l', 't']).styles).toEqual(['stroke', 'color']);
  });

  it('adds align from two units and distribute from three', () => {
    expect(toolbarFor(scene, ['r'])).toMatchObject({ align: false, distribute: false });
    expect(toolbarFor(scene, ['r', 'l'])).toMatchObject({ align: true, distribute: false });
    expect(toolbarFor(scene, ['r', 'l', 't'])).toMatchObject({ align: true, distribute: true });
  });
});

describe('units in the toolbar', () => {
  it('counts a group selected with its children as one unit', () => {
    const grouped: SceneData = {
      elements: [
        { id: 'a', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 1 },
        { id: 'b', type: 'rect', x: 20, y: 0, w: 10, h: 10, z: 2 },
        { id: 'g', type: 'group', x: 0, y: 0, w: 30, h: 10, z: 3, children: ['a', 'b'] },
      ] as never,
    };
    expect(toolbarFor(grouped, ['a', 'b', 'g'])).toMatchObject({ align: false, distribute: false });
  });
});

// The row shows only what the selection takes, grouped, and moves what does
// not fit into More.
describe('the adaptive row', () => {
  const scene: SceneData = {
    elements: [
      { id: 'r', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 1 },
      { id: 'a', type: 'arrow', x: 0, y: 0, w: 10, h: 10, z: 2, points: [0, 0, 10, 10] },
      { id: 't', type: 'text', x: 0, y: 0, w: 10, h: 10, z: 3, text: 'x', measuredWidth: 10, measuredHeight: 10 },
    ] as never,
  };
  const ids = (model: ReturnType<typeof toolbarFor>) => model.controls.map((c) => c.id);

  it('gives a shape colours, stroke and label controls, in groups', () => {
    const model = toolbarFor(scene, ['r']);
    expect(ids(model)).toEqual([
      'fill', 'stroke', 'color',
      'strokeWidth', 'strokeStyle', 'edges', 'opacity',
      'fontSize', 'align', 'verticalAlign',
    ]);
    expect(model.controls.find((c) => c.id === 'strokeWidth')?.group).toBe('stroke');
  });

  // An arrow takes its label's size and its direction; no other label control.
  it('gives an arrow its own controls, its label size and direction', () => {
    expect(ids(toolbarFor(scene, ['a']))).toEqual([
      'stroke', 'strokeWidth', 'strokeStyle', 'opacity', 'fontSize', 'labelDirection', 'arrowType', 'startArrowhead', 'endArrowhead',
    ]);
  });

  it('gives text its colour, opacity, size and align', () => {
    expect(ids(toolbarFor(scene, ['t']))).toEqual(['color', 'opacity', 'fontSize', 'align']);
  });

  it('shows what every selected element takes, for a mixed selection', () => {
    const mixed = ids(toolbarFor(scene, ['r', 'a']));
    expect(mixed).toContain('strokeWidth');
    expect(mixed).toContain('arrowType');
    expect(mixed).toContain('fill');
  });
});

describe('overflowing into More', () => {
  const controls = Array.from({ length: 10 }, (_, i) => ({ id: `c${i}`, group: 'stroke' as const, kind: 'options' as const }));

  it('keeps what fits and moves the rest', () => {
    // Room for six controls: five stay, the sixth slot is More itself.
    const split = splitForWidth(controls, 6);
    expect(split.shown.map((c) => c.id)).toEqual(['c0', 'c1', 'c2', 'c3', 'c4']);
    expect(split.overflow.map((c) => c.id)).toEqual(['c5', 'c6', 'c7', 'c8', 'c9']);
  });

  it('moves nothing when everything fits', () => {
    expect(splitForWidth(controls, 20).overflow).toEqual([]);
  });

  it('keeps at least one control, however narrow', () => {
    expect(splitForWidth(controls, 0).shown).toHaveLength(1);
  });
});

// A code block offers Language, opacity and size, and none of the shape
// controls, which would mean nothing on it.
describe('the toolbar for a code block', () => {
  it('offers language, opacity and size only', () => {
    const scene: SceneData = {
      elements: [
        { id: 'c', type: 'code', x: 0, y: 0, w: 10, h: 10, z: 1, code: '', measuredWidth: 10, measuredHeight: 10 },
      ] as never[],
    };
    expect(toolbarFor(scene, ['c']).controls.map((control) => control.id)).toEqual(['language', 'opacity', 'fontSize']);
  });
});

// The line actions the toolbar offers.
describe("the toolbar's line actions", () => {
  const lines: SceneData = {
    elements: [
      { id: 'l', type: 'line', x: 0, y: 0, w: 10, h: 10, z: 1, points: [0, 0, 10, 10] },
      { id: 'bent', type: 'line', x: 0, y: 0, w: 10, h: 10, z: 2, points: [0, 0, 10, 10, 20, 0] },
      { id: 'loop', type: 'line', x: 0, y: 0, w: 10, h: 10, z: 3, points: [0, 0, 10, 0, 10, 10, 0, 0], closed: true },
      { id: 'a', type: 'arrow', x: 0, y: 0, w: 10, h: 10, z: 4, points: [0, 0, 10, 10] },
      { id: 'e', type: 'arrow', arrowType: 'elbow', x: 0, y: 0, w: 10, h: 10, z: 5, points: [0, 0, 10, 0, 10, 10] },
    ] as never,
  };

  it('is Done alone while a line is drawn by clicks', () => {
    expect(toolbarFor(lines, [], { drawing: true })).toMatchObject({ visible: true, controls: [], lineActions: ['finishLine'] });
  });

  it('offers editing the points of one line or arrow, not an elbow, nor one being edited', () => {
    expect(toolbarFor(lines, ['l']).lineActions).toContain('editPoints');
    expect(toolbarFor(lines, ['a']).lineActions).toContain('editPoints');
    expect(toolbarFor(lines, ['e']).lineActions).not.toContain('editPoints');
    expect(toolbarFor(lines, ['l'], { editing: 'l' }).lineActions).not.toContain('editPoints');
    expect(toolbarFor(lines, ['l', 'a']).lineActions).toEqual([]);
  });

  it('offers closing a bent line, and opening a closed one', () => {
    expect(toolbarFor(lines, ['bent']).lineActions).toContain('closeLine');
    expect(toolbarFor(lines, ['loop']).lineActions).toContain('openLine');
    expect(toolbarFor(lines, ['l']).lineActions).not.toContain('closeLine');
    expect(toolbarFor(lines, ['a']).lineActions).not.toContain('closeLine');
  });
});

describe('the colours of a closed line', () => {
  it('include its fill', () => {
    const loop: SceneData = { elements: [{ id: 'loop', type: 'line', x: 0, y: 0, w: 10, h: 10, z: 1, points: [0, 0, 10, 0, 10, 10, 0, 0], closed: true }] as never };
    expect(toolbarFor(loop, ['loop']).styles).toEqual(['fill', 'stroke']);
  });
});

describe('the size control for code blocks', () => {
  it('offers the code sizes when only code blocks are selected', () => {
    const scene: SceneData = { elements: [{ id: 'c', type: 'code', x: 0, y: 0, w: 10, h: 10, z: 1, code: 'x' }, { id: 't', type: 'text', x: 0, y: 0, w: 10, h: 10, z: 2, text: 'x', measuredWidth: 10, measuredHeight: 10 }] as never };
    expect(toolbarFor(scene, ['c']).controls.find((c) => c.id === 'fontSize')).toMatchObject({ variant: 'code' });
    expect(toolbarFor(scene, ['c', 't']).controls.find((c) => c.id === 'fontSize')?.variant).toBeUndefined();
  });
});

describe('the options a control offers', () => {
  it('are the code sizes for the code variant of the size control', () => {
    expect(controlOptions({ id: 'fontSize', variant: 'code' }).options.map((o) => o.value)).toEqual([11, 13, 16, 20]);
    expect(controlOptions({ id: 'fontSize' }).options.map((o) => o.value)).toEqual([16, 20, 28, 36]);
  });
});

// A group takes no colour of its own, so its toolbar offered none.
describe('a selected group in the toolbar', () => {
  const grouped: SceneData = {
    elements: [
      { id: 'a', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 1 },
      { id: 'b', type: 'rect', x: 20, y: 0, w: 10, h: 10, z: 2 },
      { id: 'g', type: 'group', x: 0, y: 0, w: 30, h: 10, z: 3, children: ['a', 'b'] },
    ] as never,
  };

  it("offers its members' colours, as one unit", () => {
    const model = toolbarFor(grouped, ['g']);
    expect(model.styles).toEqual(expect.arrayContaining(['fill', 'stroke']));
    expect(model.align).toBe(false);
  });
});
