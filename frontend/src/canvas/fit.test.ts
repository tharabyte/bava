import { describe, expect, it } from 'vitest';
import { createFitter } from './fit';
import type { SceneElement } from './scene';

const VARIABLES: Record<string, string> = {
  '--font-ui': 'Geist',
  '--font-mono': 'Geist Mono',
  '--leading-tight': '1.25',
  '--leading-code': '1.5',
  '--size-code-padding': '8',
  '--size-label-inset': '4',
};
const read = (name: string) => VARIABLES[name] ?? '';

/** Ten units a character, and the fonts asked for. */
function fitter() {
  const fonts: string[] = [];
  const lineWidth = (font: string) => {
    fonts.push(font);
    return (line: string) => line.length * 10;
  };
  return { fit: createFitter(read, lineWidth), fonts };
}

const element = (over: Record<string, unknown>) => ({ id: 'e1', x: 0, y: 0, w: 100, h: 40, z: 1, ...over }) as SceneElement;

describe('sizing what the canvas draws', () => {
  it('measures a text in the font it is drawn in', () => {
    const { fit, fonts } = fitter();
    expect(fit.measureText(element({ type: 'text', fontSize: 20 }), 'ab\nabcd')).toEqual({ width: 40, height: 2 * 20 * 1.25 });
    expect(fonts).toEqual(['20px Geist']);
  });

  it("takes a code block's line height from its size, 13 when it has none", () => {
    const { fit } = fitter();
    expect(fit.codeMetrics().lineHeight).toBe(13 * 1.5);
    expect(fit.codeMetrics(element({ type: 'code', fontSize: 20 })).lineHeight).toBe(20 * 1.5);
    expect(fit.codeMetrics().padding).toBe(8);
  });

  it('makes a new code block tall enough for every line of its code', () => {
    const { fit } = fitter();
    expect(fit.codeSize({ ...element({ type: 'code' }), code: 'a\nb\nc' }).height).toBe(3 * 13 * 1.5 + 2 * 8);
  });

  it('refits a code block to its code', () => {
    const { fit } = fitter();
    const code = element({ type: 'code', w: 400, h: 10, code: 'one\ntwo\nthree\nfour' }) as SceneElement & { measuredHeight: number };
    fit.refit(code);
    expect(code.h).toBe(4 * 13 * 1.5 + 2 * 8);
    expect(code.measuredHeight).toBe(code.h);
  });

  it('grows a shape to its label, and leaves a shape without one', () => {
    const { fit } = fitter();
    const labelled = element({ type: 'rect', w: 100, h: 10, label: 'a label long enough to break over several lines' });
    fit.refit(labelled);
    expect(labelled.h).toBeGreaterThan(10);
    expect(labelled.h).toBe(fit.shapeLabelHeight(labelled));
    const plain = element({ type: 'rect', w: 100, h: 10 });
    fit.refit(plain);
    expect(plain.h).toBe(10);
  });

  it("measures an icon's label", () => {
    const { fit } = fitter();
    const icon = element({ type: 'icon', w: 64, h: 64, icon: 'logo/postgresql', label: 'Orders DB' }) as SceneElement & { measuredWidth?: number; measuredHeight?: number };
    fit.refit(icon);
    expect(icon.measuredWidth).toBe(90);
    expect(icon.measuredHeight).toBeGreaterThan(0);
  });
});
