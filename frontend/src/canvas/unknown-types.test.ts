// @vitest-environment jsdom
/**
 * An element of a type this version does not know (a newer bava's) is kept in
 * the file as it was, and otherwise not there: never drawn, hit, selected,
 * erased, or carried along with its group or frame. `docs/file-format.md`.
 */
import { describe, expect, it, vi } from 'vitest';
import { createHistory } from './history';
import { createSelection } from './selection';
import { createTools } from './tools.svelte';
import { createPointerHandler } from './pointer';
import { createCanvasCommands } from './commands';
import { erasableAlong, eraseSet } from './eraser';
import { exportArea } from './export/area';
import { frameArea } from './export/frame-picture';
import { carriedWith } from './containment';
import { targetAt } from './binding';
import { findOnCanvas } from './find';
import { styleTargets } from './style';
import { snapReferences } from './snapping';
import { CanvasStage } from './stage';
import { onTeardown } from '../test/render';
import { isKnown, type SceneData } from './scene';

const hologram = { id: 'h', type: 'hologram', x: 0, y: 0, w: 100, h: 100, z: 1, spin: 42, frame: 'f' };

const scene = (): SceneData =>
  ({
    elements: [
      hologram,
      { id: 'a', type: 'rect', x: 200, y: 0, w: 10, h: 10, z: 2 },
      { id: 'g', type: 'group', x: 0, y: 0, w: 210, h: 100, z: 3, children: ['h', 'a'] },
      { id: 'f', type: 'frame', x: -10, y: -10, w: 400, h: 300, z: 4, label: 'Login' },
    ],
  }) as never;

describe('an element of an unknown type', () => {
  it('is told apart from the known ones', () => {
    expect(isKnown(hologram)).toBe(false);
    expect(isKnown({ type: 'rect' })).toBe(true);
  });

  it('is never drawn', () => {
    const stage = new CanvasStage();
    onTeardown(() => stage.destroy());
    const el = document.createElement('div');
    Object.defineProperty(el, 'clientWidth', { value: 800, configurable: true });
    Object.defineProperty(el, 'clientHeight', { value: 600, configurable: true });
    document.body.append(el);
    stage.mount(el);
    stage.render({ elements: [hologram, { id: 'a', type: 'rect', x: 200, y: 0, w: 10, h: 10, z: 2 }] } as never);
    expect(stage.nodeCount).toBe(1);
  });

  it('leaves the drawn elements in their order', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    onTeardown(() => warn.mockRestore());
    const stage = new CanvasStage();
    onTeardown(() => stage.destroy());
    const el = document.createElement('div');
    document.body.append(el);
    stage.mount(el);
    const a = { id: 'a', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 2 };
    const b = { id: 'b', type: 'rect', x: 0, y: 0, w: 10, h: 10, z: 3 };
    stage.render({ elements: [hologram, a, b] } as never);
    stage.render({ elements: [hologram, { ...b, z: 2 }, { ...a, z: 3 }] } as never);
    expect(warn).not.toHaveBeenCalled();
  });

  it('is not selected by Select All or a marquee', () => {
    const selection = createSelection();
    selection.selectAll(scene());
    expect(selection.ids).not.toContain('h');
    selection.marquee({ x: -5, y: -5, w: 50, h: 50 }, scene());
    expect(selection.ids).not.toContain('h');
  });

  it('is not hit by a click', () => {
    const history = createHistory({ elements: [hologram] as never });
    const selection = createSelection();
    const tools = createTools();
    const handler = createPointerHandler({ history, selection, tools });
    handler.down({ x: 50, y: 50 });
    handler.up({ x: 50, y: 50 });
    expect(selection.ids).toEqual([]);
  });

  it('is not touched by the eraser, even with its group', () => {
    expect(erasableAlong(scene(), { x: 50, y: 50 }, { x: 50, y: 50 })).toEqual([]);
    expect([...eraseSet(scene(), ['a'])]).not.toContain('h');
  });

  it('is not carried when its group or frame moves', () => {
    expect(carriedWith(scene(), ['g']).map((e) => e.id)).not.toContain('h');
    expect(carriedWith(scene(), ['f']).map((e) => e.id)).not.toContain('h');
  });

  it('stays as it is when its group is deleted, cut or locked', () => {
    for (const act of ['delete', 'cut', 'lock'] as const) {
      const history = createHistory(scene());
      const selection = createSelection();
      const commands = createCanvasCommands({ history, selection });
      selection.click('g');
      commands[act === 'delete' ? 'deleteSelection' : act]();
      expect(history.current.elements.find((e) => e.id === 'h')).toEqual(hologram);
    }
  });

  it('stays in its own group alone when the group is copied, duplicated or cut and pasted', () => {
    const groups = (history: ReturnType<typeof createHistory>) =>
      history.current.elements.filter((e) => e.type === 'group').map((e) => (e as { children: string[] }).children);
    for (const act of ['copy', 'duplicate', 'cut'] as const) {
      const history = createHistory(scene());
      const selection = createSelection();
      const commands = createCanvasCommands({ history, selection });
      selection.click('g');
      if (act === 'duplicate') commands.duplicate();
      else {
        if (act === 'copy') commands.copy();
        else commands.cut();
        commands.pasteElements(commands.copied);
      }
      const holding = groups(history).filter((children) => children.includes('h'));
      expect(holding, act).toHaveLength(act === 'cut' ? 0 : 1);
    }
  });

  it('is no arrow end\'s target, no Find match, and no style source', () => {
    expect(targetAt(scene(), { x: 50, y: 50 }, 'none')?.id).not.toBe('h');
    expect(findOnCanvas([{ ...hologram, label: 'secret' } as never], 'secret')).toEqual([]);
    expect(styleTargets(scene(), ['g'])).toEqual(['a']);
  });

  it('gives nothing to snap to', () => {
    const refs = snapReferences({ elements: [hologram] } as never, [], null);
    expect(refs.points).toEqual([]);
  });

  it('keeps its frame when the frame moves or is deleted', () => {
    const moved = createHistory(scene());
    moved.mutate((draft) => {
      draft.elements.find((e) => e.id === 'f')!.x += 500;
    });
    expect(moved.current.elements.find((e) => e.id === 'h')).toEqual(hologram);

    const history = createHistory(scene());
    const selection = createSelection();
    const commands = createCanvasCommands({ history, selection });
    selection.click('f');
    commands.deleteSelection();
    expect(history.current.elements.find((e) => e.id === 'h')).toEqual(hologram);
  });

  it('is left out of an export', () => {
    expect(exportArea(scene(), []).elements.map((e) => e.id)).not.toContain('h');
    expect(frameArea(scene(), 'f')?.elements.map((e) => e.id)).not.toContain('h');
    expect(exportArea(scene(), ['g'], { onlySelected: true }).elements.map((e) => e.id)).toEqual(['a']);
  });
});
