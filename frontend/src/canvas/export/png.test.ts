// @vitest-environment jsdom
import { iconPictureAddress, setCustomIcons } from '../icons/sets';
import { describe, expect, it, vi } from 'vitest';
import { toPng } from './png';
import { CanvasStage } from '../stage';
import { exportArea } from './area';
import type { SceneData } from '../scene';

const read = (name: string) =>
  (({ '--color-shape-fill': 'ivory', '--color-shape-stroke': 'slategray', '--color-canvas-bg': 'white' }) as Record<
    string,
    string
  >)[name] ?? '';

const scene: SceneData = {
  elements: [{ id: 'r', type: 'rect', x: 0, y: 0, w: 100, h: 50, z: 1 } as never],
};

/** Stands in for the browser's PNG encoder, which jsdom does not have. */
function encoder() {
  const seen: { width: number; height: number }[] = [];
  const encode = vi.fn(async (canvas: HTMLCanvasElement) => {
    seen.push({ width: canvas.width, height: canvas.height });
    return new Blob([], { type: 'image/png' });
  });
  return { encode, seen };
}

describe('exporting to PNG', () => {
  it('draws the padded area, at the scale asked for', async () => {
    const { encode, seen } = encoder();
    const area = exportArea(scene, []);
    await toPng(area, { read, scale: 2, encode });
    // 100x50 plus 16 padding on each side, doubled.
    expect(seen).toEqual([{ width: area.box.w * 2, height: area.box.h * 2 }]);
  });

  it('is one to one at scale 1, and triple at 3', async () => {
    const one = encoder();
    await toPng(exportArea(scene, []), { read, scale: 1, encode: one.encode });
    expect(one.seen[0]).toEqual({ width: 132, height: 82 });

    const three = encoder();
    await toPng(exportArea(scene, []), { read, scale: 3, encode: three.encode });
    expect(three.seen[0]).toEqual({ width: 396, height: 246 });
  });

  it('returns a PNG blob', async () => {
    const { encode } = encoder();
    const blob = await toPng(exportArea(scene, []), { read, scale: 1, encode });
    expect(blob.type).toBe('image/png');
  });

  // The offscreen stage is a Konva stage and a DOM node: leaving one behind on
  // every export would leak a canvas per export.
  // The red mark on an arrow end whose shape is gone is for the editor.
  it('draws no marker on a loose arrow end', async () => {
    const loose: SceneData = {
      elements: [{ id: 'arrow', type: 'arrow', x: 0, y: 0, w: 100, h: 0, z: 1, points: [0, 0, 100, 0], endBinding: 'gone' } as never],
    };
    const render = CanvasStage.prototype.render;
    let markers = -1;
    const spy = vi.spyOn(CanvasStage.prototype, 'render').mockImplementation(function (this: CanvasStage, data) {
      render.call(this, data);
      markers = this.detachedMarkers().length;
    });
    try {
      await toPng(exportArea(loose, []), { read, scale: 1, encode: encoder().encode });
    } finally {
      spy.mockRestore();
    }
    expect(markers).toBe(0);
  });

  it('leaves nothing behind, even when the drawing throws', async () => {
    const before = document.body.childElementCount;
    await expect(
      toPng(exportArea(scene, []), {
        read,
        scale: 1,
        encode: () => Promise.reject(new Error('no encoder')),
      }),
    ).rejects.toThrow('no encoder');
    expect(document.body.childElementCount).toBe(before);
  });

  it('refuses an empty area rather than making a zero-sized image', async () => {
    const { encode } = encoder();
    await expect(toPng(exportArea({ elements: [] }, []), { read, scale: 1, encode })).rejects.toThrow(/nothing/i);
  });
});

// The theme swap has to wrap the drawing only: an await inside it would let
// the app paint in the wrong theme, and the reader would go stale after.
describe('exporting in the other theme', () => {
  it('draws inside the swap and puts the screen back before encoding', async () => {
    document.documentElement.setAttribute('data-theme', 'light');
    let themeWhileDrawing: string | null = null;
    const encode = async () => {
      themeWhileDrawing = themeWhileDrawing ?? document.documentElement.getAttribute('data-theme');
      return new Blob([], { type: 'image/png' });
    };
    await toPng(exportArea(scene, []), { scale: 1, theme: 'dark', encode, onDraw: () => {
      themeWhileDrawing = document.documentElement.getAttribute('data-theme');
    } });
    expect(themeWhileDrawing).toBe('dark');
    expect(document.documentElement.getAttribute('data-theme')).toBe('light');
    document.documentElement.removeAttribute('data-theme');
  });
});

describe('pictures in a PNG', () => {
  const withPicture: SceneData = {
    elements: [
      { id: 'p', type: 'image', file: 'a.png', x: 0, y: 0, w: 100, h: 50, z: 1 } as never,
      { id: 'q', type: 'image', file: 'gone.png', x: 0, y: 60, w: 100, h: 50, z: 2 } as never,
    ],
  };

  it('are loaded before the drawing, and a picture that cannot be shown drawn missing', async () => {
    const handed = vi.spyOn(CanvasStage.prototype, 'setPicture');
    const loaded = document.createElement('canvas');
    const loadImage = vi.fn(async () => loaded);
    await toPng(exportArea(withPicture, []), { read, scale: 1, encode: encoder().encode, pictures: { 'a.png': 'data:,a' }, loadImage });
    expect(loadImage).toHaveBeenCalledWith('data:,a');
    expect(handed).toHaveBeenCalledWith('a.png', loaded);
    expect(handed).toHaveBeenCalledWith('gone.png', null);
    handed.mockRestore();
  });
});

// A custom icon is a picture made from its SVG: made before the drawing, its dark copy too.
describe('custom icons in a PNG', () => {
  it('are made into pictures before the drawing', async () => {
    const own = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" width="10" height="10"/>';
    const dark = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" width="10" height="10"><g/></svg>';
    setCustomIcons([{ name: 'acme', svg: own, darkSvg: dark }]);
    const handed = vi.spyOn(CanvasStage.prototype, 'setIconPicture');
    const loaded = document.createElement('canvas');
    const loadImage = vi.fn(async () => loaded);
    const area = exportArea({ elements: [{ id: 'k', type: 'icon', icon: 'custom/acme', x: 0, y: 0, w: 48, h: 48, z: 1 }] } as never, []);
    await toPng(area, { read, scale: 1, encode: encoder().encode, loadImage });
    expect(loadImage).toHaveBeenCalledWith(iconPictureAddress(own));
    expect(loadImage).toHaveBeenCalledWith(iconPictureAddress(dark));
    expect(handed).toHaveBeenCalledWith(own, loaded);
    handed.mockRestore();
  });
});
