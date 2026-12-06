// @vitest-environment jsdom
import { onTeardown } from '../test/render';
import { describe, expect, it, vi } from 'vitest';
import { createHistory } from './history';
import { labelArea } from './label-box';
import { commitIconLabel, commitLabel, commitTable, commitText, tableText, editableAt, insertText, labelBox, LabelEditor } from './label-editor';
import { ICON_LABEL_GAP, ICON_LABEL_WIDTH } from './icons/icon-look';
import { tableLayout } from './table-layout';
import { editTarget } from '../shell/edit-target';
import type { SceneData } from './scene';

/** An editor taken down by the shared teardown, whatever the test does. */
function tracked<T extends { destroy(): void }>(editor: T): T {
  let destroyed = false;
  const destroy = editor.destroy.bind(editor);
  editor.destroy = () => {
    if (destroyed) return;
    destroyed = true;
    destroy();
  };
  onTeardown(() => editor.destroy());
  return editor;
}

const scene = (): SceneData => ({
  elements: [
    { id: 'r', type: 'rect', x: 0, y: 0, w: 100, h: 50, z: 1, label: 'Old' } as never,
    { id: 't', type: 'text', x: 200, y: 0, w: 40, h: 16, z: 2, text: 'hi', measuredWidth: 40, measuredHeight: 16 } as never,
  ],
});

describe('committing an edit', () => {
  it('sets a label in one history step', () => {
    const history = createHistory(scene());
    commitLabel(history, 'r', 'New label');
    expect(history.current.elements[0]).toMatchObject({ label: 'New label' });
    history.undo();
    expect(history.current.elements[0]).toMatchObject({ label: 'Old' });
  });

  it('grows the shape to hold a long label, in the same step', () => {
    const history = createHistory(scene());
    commitLabel(history, 'r', 'A label far longer than the shape', () => 120);
    expect(history.current.elements[0]).toMatchObject({ label: 'A label far longer than the shape', h: 120 });
    history.undo();
    expect(history.current.elements[0]).toMatchObject({ label: 'Old', h: 50 });
  });

  it('removes the label key when the label is emptied', () => {
    const history = createHistory(scene());
    commitLabel(history, 'r', '   ');
    expect('label' in history.current.elements[0]).toBe(false);
  });

  it("stores a text element's measurement with its text", () => {
    const history = createHistory(scene());
    commitText(history, 't', 'hello world', () => ({ width: 88, height: 18 }));
    expect(history.current.elements[1]).toMatchObject({ text: 'hello world', measuredWidth: 88, measuredHeight: 18, w: 88, h: 18 });
  });

  // An empty text element cannot be seen, selected or explained.
  it('deletes a text element left empty', () => {
    const history = createHistory(scene());
    commitText(history, 't', '', () => ({ width: 0, height: 0 }));
    expect(history.current.elements.map((e) => e.id)).toEqual(['r']);
  });

  it('records nothing when the text did not change', () => {
    const history = createHistory(scene());
    commitLabel(history, 'r', 'Old');
    expect(history.canUndo).toBe(false);
  });
});

describe('finding what to edit', () => {
  it('finds the topmost shape or text under a point', () => {
    expect(editableAt(scene(), { x: 10, y: 10 }, 4)?.id).toBe('r');
    expect(editableAt(scene(), { x: 210, y: 5 }, 4)?.id).toBe('t');
    expect(editableAt(scene(), { x: 500, y: 500 }, 4)).toBeUndefined();
  });

  // A locked element is inert: no edit reaches it, typing included
  // (`.ai/rules/canvas.md`, "Locked elements are skipped by everything that
  // selects"). Without this, a double-click still opened its label editor.
  it('passes through a locked element to what is beneath', () => {
    const locked: SceneData = {
      elements: [
        { id: 'under', type: 'rect', x: 0, y: 0, w: 100, h: 50, z: 1 } as never,
        { id: 'over', type: 'rect', x: 0, y: 0, w: 100, h: 50, z: 2, locked: true } as never,
      ],
    };
    expect(editableAt(locked, { x: 10, y: 10 }, 4)?.id).toBe('under');
  });

  // Placing text is one gesture and one undo step: nothing enters history
  // until there is text, so undo cannot leave an invisible empty element.
  it('inserts typed text with its measurement as one step, and nothing when empty', () => {
    const history = createHistory({ elements: [] });
    expect(insertText(history, { x: 30, y: 40 }, '', () => ({ width: 0, height: 0 }))).toBeNull();
    expect(history.canUndo).toBe(false);

    const id = insertText(history, { x: 30, y: 40 }, 'a\nb', () => ({ width: 12, height: 32 }));
    expect(history.current.elements[0]).toMatchObject({ id, type: 'text', x: 30, y: 40, w: 12, h: 32, text: 'a\nb', measuredHeight: 32 });
    history.undo();
    expect(history.current.elements).toHaveLength(0);
    expect(history.canUndo).toBe(false);
  });
});

describe('LabelEditor', () => {
  it('opens a textarea over the element with its value, and canvas keys stand down', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({ value: 'Old', rect: { x: 10, y: 20, width: 100, height: 50 }, onCommit: vi.fn() });

    const field = host.querySelector('textarea')!;
    expect(field.value).toBe('Old');
    expect(document.activeElement).toBe(field);
    // Typing "r" in the editor must not switch to the rectangle tool.
    expect(editTarget(document.activeElement, { canvasVisible: true })).toBe('field');
    editor.destroy();
  });

  it('commits once on Escape and once on blur, then closes', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    const onCommit = vi.fn();
    editor.open({ value: '', rect: { x: 0, y: 0, width: 10, height: 10 }, onCommit });

    const field = host.querySelector('textarea')!;
    field.value = 'Typed';
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    field.dispatchEvent(new FocusEvent('blur'));

    expect(onCommit).toHaveBeenCalledTimes(1);
    expect(onCommit).toHaveBeenCalledWith('Typed');
    expect(host.querySelector('textarea')).toBeNull();
    editor.destroy();
  });
});

// Typing "hello text" into new text showed "xt": the field stayed at its
// minimum width while the text scrolled inside it.
describe('LabelEditor sizing', () => {
  it('grows the field to the measured size as you type', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({
      value: '',
      rect: { x: 0, y: 0, width: 0, height: 0 },
      measure: (value) => ({ width: value.length * 7, height: 18 }),
      onCommit: vi.fn(),
    });

    const field = host.querySelector('textarea')!;
    field.value = 'hello text';
    field.dispatchEvent(new Event('input', { bubbles: true }));

    expect(field.style.width).toBe('70px');
    expect(field.style.height).toBe('18px');
    editor.destroy();
  });

  it('wraps free text narrower than its lines, and keeps one line per line otherwise', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const open = (wraps?: boolean) => {
      const editor = tracked(new LabelEditor(host));
      editor.open({ value: 'a b', rect: { x: 0, y: 0, width: 10, height: 18 }, measure: () => ({ width: 10, height: 36 }), wraps, onCommit: vi.fn() });
      const whiteSpace = host.querySelector('textarea')!.style.whiteSpace;
      editor.destroy();
      return whiteSpace;
    };
    expect(open(true)).toBe('pre-wrap');
    expect(open()).toBe('pre');
  });

  it('keeps a shape label at its box when no measure is given', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({ value: '', rect: { x: 0, y: 0, width: 100, height: 50 }, onCommit: vi.fn() });

    const field = host.querySelector('textarea')!;
    field.value = 'a much longer label than the box';
    field.dispatchEvent(new Event('input', { bubbles: true }));

    expect(field.style.width).toBe('100px');
    editor.destroy();
  });
});

describe('LabelEditor lifecycle', () => {
  // Opening over an editor still in use must not lose what was typed.
  it('commits an open editor before opening another', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    const first = vi.fn();
    editor.open({ value: '', rect: { x: 0, y: 0, width: 10, height: 10 }, onCommit: first });
    host.querySelector('textarea')!.value = 'typed';
    editor.open({ value: 'other', rect: { x: 0, y: 0, width: 10, height: 10 }, onCommit: vi.fn() });
    expect(first).toHaveBeenCalledWith('typed');
    editor.destroy();
  });

  it('commits when told to, for a view change under it', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    const onCommit = vi.fn();
    editor.open({ value: 'x', rect: { x: 0, y: 0, width: 10, height: 10 }, onCommit });
    editor.commit();
    expect(onCommit).toHaveBeenCalledWith('x');
    expect(editor.isOpen).toBe(false);
  });

  it('aligns free text to the left and labels to the centre', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({ value: '', rect: { x: 0, y: 0, width: 10, height: 10 }, onCommit: vi.fn(), align: 'left' });
    expect(host.querySelector('textarea')!.style.textAlign).toBe('left');
    editor.destroy();
  });
});

// A rotated shape is typed into where it is drawn, and the field sits on it
// (.ai/rules/canvas.md, "Rotated elements are tested where drawn").
describe('editing a rotated element', () => {
  const rotated: SceneData = {
    elements: [{ id: 'r', type: 'rect', x: 0, y: 0, w: 100, h: 20, z: 1, angle: 90, label: 'Old' } as never],
  };

  it('is found where it is drawn, not where its box is', () => {
    // Turned a quarter, the bar runs from y -40 to 60 at x 40 to 60.
    expect(editableAt(rotated, { x: 50, y: 55 }, 4)?.id).toBe('r');
    expect(editableAt(rotated, { x: 5, y: 10 }, 4)).toBeUndefined();
  });

  it('turns the field with the element', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({ value: 'Old', rect: { x: 0, y: 0, width: 100, height: 20 }, angle: 90, onCommit: () => {} });
    const field = host.querySelector('textarea')!;
    expect(field.style.transform).toContain('rotate(90deg)');
    editor.destroy();
  });
});

// An arrow carries a label too, typed by double-clicking it.
describe('typing on an arrow', () => {
  const withArrow: SceneData = {
    elements: [
      { id: 'a', type: 'arrow', x: 0, y: 0, w: 100, h: 0, z: 1, points: [0, 0, 100, 0], label: 'sends to' } as never,
    ],
  };

  it('finds the arrow under a point on its line', () => {
    expect(editableAt(withArrow, { x: 50, y: 0 }, 4)?.id).toBe('a');
  });

  // The caller divides the on-screen tolerance by the zoom: zoomed out, a
  // point further off the line in scene units is still on it on screen.
  it('finds the arrow within the tolerance it is given', () => {
    expect(editableAt(withArrow, { x: 50, y: 6 }, 8)?.id).toBe('a');
    expect(editableAt(withArrow, { x: 50, y: 6 }, 4)).toBeUndefined();
  });

  it('commits a label on it like any other', () => {
    const history = createHistory(withArrow);
    commitLabel(history, 'a', 'depends on');
    expect(history.current.elements[0]).toMatchObject({ label: 'depends on' });
  });
});

// A code block is typed into like anything else that holds text: the app's
// double-click handler asks this, so a block missing here cannot be opened.
describe('finding a code block to edit', () => {
  const withCode: SceneData = {
    elements: [
      { id: 'c', type: 'code', x: 0, y: 0, w: 120, h: 40, z: 1, code: 'x', measuredWidth: 120, measuredHeight: 40 } as never,
    ],
  };

  it('is returned for a point inside it', () => {
    expect(editableAt(withCode, { x: 60, y: 20 }, 4)?.id).toBe('c');
  });

  it('is not returned for a point outside it', () => {
    expect(editableAt(withCode, { x: 300, y: 300 }, 4)).toBeUndefined();
  });
});

// The field is where the text is typed, so it must look like the text: the
// element's font, size, colour, alignment and opacity, at the current zoom,
// with nothing around it, so typing never shifts the text it becomes.
describe('the editor looks like the text it edits', () => {
  const font = { family: 'Geist', size: 28, lineHeight: 1.2, align: 'right' as const, verticalAlign: 'middle' as const, colour: 'red' };

  function open(over: Record<string, unknown> = {}) {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({ value: 'Hi', rect: { x: 0, y: 0, width: 200, height: 100 }, font, zoom: 2, opacity: 0.5, onCommit: vi.fn(), ...over });
    return { editor, field: host.querySelector('textarea')! };
  }

  it('takes the element font size scaled by the zoom', () => {
    const { editor, field } = open();
    expect(field.style.fontSize).toBe('56px');
    expect(field.style.fontFamily).toBe('Geist');
    expect(field.style.lineHeight).toBe('1.2');
    editor.destroy();
  });

  it('takes the element colour, alignment and opacity', () => {
    const { editor, field } = open();
    expect(field.style.color).toBe('red');
    expect(field.style.textAlign).toBe('right');
    expect(field.style.opacity).toBe('0.5');
    editor.destroy();
  });

  it('pushes a middle-aligned label down by half the free height', () => {
    const { editor, field } = open({ textHeight: () => 40 });
    expect(field.style.paddingTop).toBe('30px');
    editor.destroy();
  });

  it('recomputes the push as lines are typed', () => {
    const { editor, field } = open({ textHeight: (value: string) => value.split('\n').length * 20 });
    expect(field.style.paddingTop).toBe('40px');
    field.value = 'a\nb\nc';
    field.dispatchEvent(new Event('input', { bubbles: true }));
    expect(field.style.paddingTop).toBe('20px');
    editor.destroy();
  });

  it('pushes a bottom-aligned label to the bottom, and never above the top', () => {
    const bottom = open({ font: { ...font, verticalAlign: 'bottom' }, textHeight: () => 40 });
    expect(bottom.field.style.paddingTop).toBe('60px');
    bottom.editor.destroy();
    const overflowing = open({ textHeight: () => 400 });
    expect(overflowing.field.style.paddingTop).toBe('0px');
    overflowing.editor.destroy();
  });

  // The shape grows to hold its label, so the field grows with the lines,
  // down from where it opened, as the shape will.
  it('grows down as lines come past its height, and back as they go', () => {
    const { editor, field } = open({ textHeight: (value: string) => value.split('\n').length * 40 });
    const top = field.style.top;
    field.value = 'a\nb\nc\nd';
    field.dispatchEvent(new Event('input', { bubbles: true }));
    expect(field.style.height).toBe('160px');
    expect(field.style.top).toBe(top);
    field.value = 'a';
    field.dispatchEvent(new Event('input', { bubbles: true }));
    expect(field.style.height).toBe('100px');
    editor.destroy();
  });

  it("breaks a label's word too wide for its line, as the stage draws it", () => {
    const { editor, field } = open({ textHeight: () => 20 });
    expect(field.style.overflowWrap).toBe('anywhere');
    editor.destroy();
  });

  it('does not commit on Cmd+Enter while a character is being composed', () => {
    const onCommit = vi.fn();
    const { editor, field } = open({ onCommit });
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', metaKey: true, isComposing: true, bubbles: true }));
    expect(onCommit).not.toHaveBeenCalled();
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', metaKey: true, bubbles: true }));
    expect(onCommit).toHaveBeenCalledWith('Hi');
    editor.destroy();
  });
});

// The box the field covers is the one the stage draws the label in, so the
// text wraps and sits where it will be drawn.
describe('labelBox', () => {
  const el = (type: string) => ({ id: 'e', type, x: 10, y: 20, w: 100, h: 50, z: 1 }) as never;

  it('insets a shape label on every side, as the stage places it', () => {
    expect(labelBox(el('rect'), 6)).toEqual({ x: 16, y: 26, w: 88, h: 38 });
  });

  it("takes the box inside an ellipse's curve", () => {
    const area = labelArea('ellipse', 100, 50, 6);
    expect(labelBox(el('ellipse'), 6)).toEqual({ x: 10 + area.x, y: 20 + area.y, w: area.w, h: area.h });
  });

  it('insets a frame label on every side', () => {
    expect(labelBox(el('frame'), 6)).toEqual({ x: 16, y: 26, w: 88, h: 38 });
  });

  it('gives free text its own box', () => {
    expect(labelBox(el('text'), 6)).toEqual({ x: 10, y: 20, w: 100, h: 50 });
  });
});

// An arrow label's field grows about its middle as lines
// are typed, so nothing typed is hidden.
describe('a field that grows about its middle', () => {
  it('grows taller, staying centred on where it opened', () => {
    const host = document.createElement('div');
    document.body.append(host);
    const editor = tracked(new LabelEditor(host));
    editor.open({
      value: '',
      rect: { x: 0, y: 100, width: 200, height: 20 },
      textHeight: (value) => value.split('\n').length * 20,
      growCentred: true,
      onCommit: vi.fn(),
    });
    const field = host.querySelector('textarea')!;
    field.value = 'one\ntwo\nthree';
    field.dispatchEvent(new Event('input'));
    expect(field.style.height).toBe('60px');
    expect(field.style.top).toBe('80px');
    host.remove();
  });
});

// A table or class is typed as lines: its name, then a row a line.
describe('committing a table or class', () => {
  const start = () =>
    createHistory({ elements: [{ id: 't', type: 'table', name: 'users', rows: 'id int pk', x: 0, y: 0, w: 240, h: 70, z: 1 } as never] });

  it('writes the first line as its name, the rest as its rows exactly, and its height, in one step', () => {
    const history = start();
    commitTable(history, 't', 'users\nid int pk\n  email   text unique\nteam_id int fk');
    const table = history.current.elements[0] as unknown as { name: string; rows: string; h: number; w: number };
    expect(table.name).toBe('users');
    expect(table.rows).toBe('id int pk\n  email   text unique\nteam_id int fk');
    expect(table.h).toBe(tableLayout({ type: 'table', name: 'users', rows: table.rows, w: 240 }).height);
    expect(table.w).toBe(240);
    history.undo();
    expect(history.current.elements[0]).toMatchObject({ rows: 'id int pk', h: 70 });
  });

  it('removes it when emptied, as emptied text is', () => {
    const history = start();
    commitTable(history, 't', '  \n ');
    expect(history.current.elements).toEqual([]);
  });

  it('records nothing when nothing changed, whatever its name holds', () => {
    const history = start();
    commitTable(history, 't', 'users\nid int pk');
    expect(history.canUndo).toBe(false);
    const odd = createHistory({ elements: [{ id: 't', type: 'table', name: ' two\nlines ', rows: 'id int', x: 0, y: 0, w: 240, h: 70, z: 1 } as never] });
    commitTable(odd, 't', tableText(odd.current.elements[0] as never));
    expect(odd.canUndo).toBe(false);
  });

  it('keeps a height the user gave it when only the name changes', () => {
    const history = createHistory({ elements: [{ id: 't', type: 'table', name: 'users', rows: 'id int pk', x: 0, y: 0, w: 240, h: 300, z: 1 } as never] });
    commitTable(history, 't', 'accounts\nid int pk');
    expect(history.current.elements[0]).toMatchObject({ name: 'accounts', h: 300 });
  });
});

describe('double-clicking a table or class', () => {
  it('finds it to type into', () => {
    for (const type of ['table', 'class']) {
      const scene = { elements: [{ id: 't', type, name: 'users', rows: '', x: 0, y: 0, w: 200, h: 60, z: 1 }] } as unknown as SceneData;
      expect(editableAt(scene, { x: 100, y: 30 }, 4)?.id).toBe('t');
    }
  });
});


describe("an icon's label", () => {
  const withIcon = (over: Record<string, unknown> = {}): SceneData => ({
    elements: [{ id: 'i', type: 'icon', icon: 'line/database', x: 100, y: 100, w: 64, h: 64, z: 1, ...over } as never],
  });
  const measure = (label: string) => ({ width: label.length * 10, height: 18 });

  it('is edited by double-clicking the icon or the label under it', () => {
    const labelled = withIcon({ label: 'Orders DB', measuredWidth: 90, measuredHeight: 18 });
    expect(editableAt(labelled, { x: 130, y: 130 }, 4)?.id).toBe('i');
    expect(editableAt(labelled, { x: 130, y: 175 }, 4)?.id).toBe('i');
    expect(editableAt(labelled, { x: 130, y: 260 }, 4)).toBeUndefined();
  });

  it('stores what was typed with its measured size, in one step', () => {
    const history = createHistory(withIcon());
    commitIconLabel(history, 'i', '  Orders DB ', measure);
    expect(history.current.elements[0]).toMatchObject({ label: 'Orders DB', measuredWidth: 90, measuredHeight: 18 });
    expect(history.canUndo).toBe(true);
  });

  it('clears the label and its size together, and records nothing unchanged', () => {
    const history = createHistory(withIcon({ label: 'API', measuredWidth: 30, measuredHeight: 18 }));
    commitIconLabel(history, 'i', 'API', measure);
    expect(history.canUndo).toBe(false);
    commitIconLabel(history, 'i', '   ', measure);
    const icon = history.current.elements[0] as Record<string, unknown>;
    expect(['label', 'measuredWidth', 'measuredHeight'].filter((key) => key in icon)).toEqual([]);
  });

  it('opens its field under the icon, as wide as the label is drawn', () => {
    const box = labelBox(withIcon({ label: 'API', measuredWidth: 30, measuredHeight: 18 }).elements[0], 8);
    expect(box).toEqual({ x: 100 + 32 - ICON_LABEL_WIDTH / 2, y: 100 + 64 + ICON_LABEL_GAP, w: ICON_LABEL_WIDTH, h: 18 });
  });
});
