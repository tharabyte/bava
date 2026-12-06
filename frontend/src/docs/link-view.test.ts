import { describe, expect, it } from 'vitest';
import { EditorState } from 'prosemirror-state';
import type { Mark } from 'prosemirror-model';
import { schema } from './schema';
import { linkAt } from './link-view';

const link = (href: string) => schema.marks.link.create({ href });
const text = (words: string, marks: Mark[] = []) => schema.text(words, marks);

// "Read the plan now, site or docs." with "the plan" one link, "plan" also
// bold, and "site" and "docs" two links side by side with nothing between.
// Positions: "Read " 1-6, "the " 6-10, "plan" 10-14, " now, " 14-20,
// "site" 20-24, "docs" 24-28, "." 28-29.
const state = EditorState.create({
  doc: schema.nodes.doc.create(null, [
    schema.nodes.paragraph.create(null, [
      text('Read '),
      text('the ', [link('Plan.md')]),
      text('plan', [link('Plan.md'), schema.marks.strong.create()]),
      text(' now, '),
      text('site', [link('https://example.com')]),
      text('docs', [link('https://example.com/docs')]),
      text('.'),
    ]),
  ]),
});

const found = (pos: number) => {
  const at = linkAt(state, pos);
  return at && { from: at.from, to: at.to, href: at.href };
};

describe('the link under a click', () => {
  it('is the whole link, across runs of text styled differently', () => {
    expect(found(7)).toEqual({ from: 6, to: 14, href: 'Plan.md' });
    expect(found(12)).toEqual({ from: 6, to: 14, href: 'Plan.md' });
  });

  it('is found at its first character, and just after its last', () => {
    expect(found(6)).toEqual({ from: 6, to: 14, href: 'Plan.md' });
    expect(found(14)).toEqual({ from: 6, to: 14, href: 'Plan.md' });
  });

  it('stops where a link to somewhere else starts', () => {
    expect(found(21)).toEqual({ from: 20, to: 24, href: 'https://example.com' });
    expect(found(25)).toEqual({ from: 24, to: 28, href: 'https://example.com/docs' });
  });

  it('is none on plain words, or outside a line of text', () => {
    expect(found(3)).toBeNull();
    expect(found(16)).toBeNull();
    expect(found(0)).toBeNull();
  });
});
