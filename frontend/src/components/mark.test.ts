// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { render } from '../test/render';
import Mark from './Mark.svelte';

function setup(props: { size: 'chrome' | 'brand' | 'hero' | 'start' | 'about'; label?: string }) {
  const { target } = render(Mark, props);
  return target;
}

describe('Mark', () => {
  // Inlined, never loaded by URL: an <img> cannot take its colour from a
  // token, and the mark's colour is the brand rule.
  it('renders one svg path and no img', () => {
    const target = setup({ size: 'brand' });
    expect(target.querySelectorAll('svg path')).toHaveLength(1);
    expect(target.querySelector('path')?.getAttribute('fill')).toBe('currentColor');
    expect(target.querySelector('path')?.getAttribute('fill-rule')).toBe('evenodd');
    expect(target.querySelector('img')).toBeNull();
  });

  it('is hidden from assistive tech without a label, named with one', () => {
    const decorative = setup({ size: 'brand' });
    expect(decorative.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');

    const named = setup({ size: 'chrome', label: 'bava' });
    const svg = named.querySelector('svg');
    expect(svg?.getAttribute('role')).toBe('img');
    expect(svg?.getAttribute('aria-label')).toBe('bava');
    expect(svg?.hasAttribute('aria-hidden')).toBe(false);
  });

  // The drawing is not square. Setting both dimensions would stretch it,
  // which the handover lists first among misuses.
  it('does not stretch: height is set, width is not', () => {
    const target = setup({ size: 'hero' });
    const svg = target.querySelector('svg')!;
    expect(svg.getAttribute('viewBox')).toBe('0 0 992.6 1009');
    expect(svg.hasAttribute('width')).toBe(false);
    expect(svg.getAttribute('preserveAspectRatio')).toBeNull();
    expect(target.querySelector('.mark')?.getAttribute('data-size')).toBe('hero');
    // Width follows from the drawing's own ratio. Without it a flex item's
    // SVG can take the 300px default width and the tile becomes a bar.
    expect(svg.style.aspectRatio.replace(/\s/g, '')).toBe('992.6/1009');
  });

  it('has a start-screen size', () => {
    const target = setup({ size: 'start' });
    expect(target.querySelector('.mark')?.getAttribute('data-size')).toBe('start');
  });
});
