import { describe, expect, it } from 'vitest';
import { addProblem, iconNames, setProblem } from './canvas-rules';

describe('what the AI may set on a canvas element', () => {
  it("takes what bava's own controls set, in bava's terms", () => {
    expect(setProblem('rect', { x: 10, y: 20, w: 100, h: 50, fill: 'blue', stroke: 'gray', strokeWidth: 2, strokeStyle: 'dashed', opacity: 70, label: 'API' })).toBeNull();
    expect(setProblem('arrow', { startBinding: 'a', endBinding: 'b', endMode: 'inside', labelPosition: 0.25 })).toBeNull();
    expect(setProblem('group', { label: 'Team', children: ['a', 'b'] })).toBeNull();
  });

  it("refuses a colour that is not one of bava's swatches", () => {
    expect(setProblem('rect', { fill: '#ff0000' })).toBe("fill must be one of bava's colours: gray, blue, green, yellow, orange, red, purple, pink");
  });

  it('lets an icon keep its own colours, and nothing else', () => {
    expect(setProblem('icon', { color: 'brand' })).toBeNull();
    expect(setProblem('rect', { color: 'brand' })).not.toBeNull();
  });

  it('holds opacity to steps of 10 from 0 to 100', () => {
    expect(setProblem('rect', { opacity: 0 })).toBeNull();
    expect(setProblem('rect', { opacity: 100 })).toBeNull();
    for (const opacity of [55, 110, -10, '50']) {
      expect(setProblem('rect', { opacity }), String(opacity)).toBe('opacity is 0 to 100 in steps of 10');
    }
  });

  it("holds a size to bava's steps, and a position to a number", () => {
    expect(setProblem('rect', { strokeWidth: 3 })).toBe('strokeWidth must be one of 1, 2, 4');
    expect(setProblem('rect', { x: '10' })).toBe('x must be a number');
    expect(setProblem('arrow', { labelPosition: Number.NaN })).toBe('labelPosition must be a number');
  });

  it('changes a shape only into another shape', () => {
    expect(setProblem('rect', { type: 'ellipse' })).toBeNull();
    expect(setProblem('rect', { type: 'image' })).toMatch(/^a shape changes only to another shape: rect, ellipse, diamond/);
  });

  it('names what an element takes when it is given a key it has not', () => {
    expect(setProblem('text', { points: [0, 0] })).toMatch(/^points is not something a text has; a text takes x, y, w, h, angle, /);
    expect(setProblem('icon', { rows: 'id' })).toMatch(/^rows is not something an icon has; an icon takes /);
  });

  it('never locks, and never changes a picture or a pen stroke beyond moving it', () => {
    expect(setProblem('rect', { locked: true })).toBe('the AI never locks or unlocks; ask the user');
    expect(setProblem('image', { file: 'other.png' })).toBe('a picture is never added or changed; remove it, or move it');
    expect(setProblem('image', { x: 5, w: 40 })).toBeNull();
    expect(setProblem('image', { opacity: 50 })).toBe('a picture can only be moved, resized or removed');
    expect(setProblem('stroke', { stroke: 'red', x: 1 })).toBeNull();
    expect(setProblem('stroke', { points: [0, 0, 1, 1] })).toBe('a pen stroke can only be moved, restyled or removed');
  });
});

describe('what the AI may add to a canvas', () => {
  it('adds a shape with what may be set on it', () => {
    expect(addProblem({ id: 'n1', type: 'rect', x: 0, y: 0, w: 80, h: 40, fill: 'green', label: 'Orders' })).toBeNull();
  });

  it('never draws a pen stroke or adds a picture', () => {
    expect(addProblem({ type: 'stroke', points: [0, 0, 5, 5] })).toBe('the AI never draws pen strokes');
    expect(addProblem({ type: 'image', file: 'logo.png' })).toBe('a picture is never added; ask the user to add it');
  });

  it('refuses a kind bava does not have, or none', () => {
    expect(addProblem({ type: 'hologram' })).toBe('hologram cannot be added');
    expect(addProblem({})).toBe('an element without a type cannot be added');
  });

  it('checks what comes with a new element as a change would be', () => {
    expect(addProblem({ type: 'rect', fill: 'teal' })).toMatch(/^fill must be one of bava's colours/);
  });
});

describe('the icons a change names', () => {
  it('is the icon an element sets, or none', () => {
    expect(iconNames({ type: 'icon', icon: 'logo/postgresql' })).toEqual(['logo/postgresql']);
    expect(iconNames({ type: 'rect' })).toEqual([]);
  });
});
