import { describe, expect, it } from 'vitest';
import type { Mark, Node } from 'prosemirror-model';
import { schema } from '../docs/schema';
import { blockProblem, written } from './document-rules';

const text = (words: string, marks: readonly Mark[] = []) => schema.text(words, marks);
const para = (...inline: Node[]) => schema.nodes.paragraph.create(null, inline);
const linked = (href: string) => para(text('See '), text('this', [schema.marks.link.create({ href })]));
const picture = (src: string) => schema.nodes.image.create({ src });
const card = (href: string) => schema.nodes.card.create({ href });

describe('what the AI may put into a page', () => {
  it('refuses a web link, card or picture it adds', () => {
    expect(blockProblem([linked('https://example.com')], [])).toBe('a web link is never added or changed; it may only be kept as it was or removed');
    expect(blockProblem([card('https://example.com')], [])).toBe('a web card is never added or changed; it may only be kept as it was or removed');
    expect(blockProblem([picture('logo.png')], [])).toMatch(/an image is never added or changed; it may only be kept as it was or removed$/);
  });

  it('lets a web link or picture stay as it was, or go', () => {
    expect(blockProblem([linked('https://example.com'), picture('logo.png')], [linked('https://example.com'), picture('logo.png')])).toBeNull();
    expect(blockProblem([para(text('Gone.'))], [linked('https://example.com'), picture('logo.png')])).toBeNull();
  });

  it('refuses a picture changed for another, or kept twice', () => {
    expect(blockProblem([picture('other.png')], [picture('logo.png')])).not.toBeNull();
    expect(blockProblem([picture('logo.png'), picture('logo.png')], [picture('logo.png')])).not.toBeNull();
  });

  it('lets a link to another page or a heading be added', () => {
    expect(blockProblem([linked('Marketing/Plan.md'), linked('#goals')], [])).toBeNull();
  });

  it('holds a table cell to one line', () => {
    const cell = (...lines: Node[]) => schema.nodes.table_cell.create(null, lines);
    expect(blockProblem([cell(para(text('one')))], [])).toBeNull();
    expect(blockProblem([cell(para(text('one')), para(text('two')))], [])).toBe('a table cell holds one line of text');
  });

  it("takes bava's swatches as colours, and nothing else", () => {
    const refused = "colours are bava's: gray, blue, green, yellow, orange, red, purple, pink";
    expect(blockProblem([para(text('red', [schema.marks.color.create({ name: 'red' })]))], [])).toBeNull();
    expect(blockProblem([para(text('red', [schema.marks.color.create({ name: '#ff0000' })]))], [])).toBe(refused);
    expect(blockProblem([para(text('lit', [schema.marks.highlight.create({ name: 'tomato' })]))], [])).toBe(refused);
    expect(blockProblem([schema.nodes.paragraph.create({ background: 'yellow' }, [text('ok')])], [])).toBeNull();
    expect(blockProblem([schema.nodes.paragraph.create({ background: '#ffff00' }, [text('no')])], [])).toBe(refused);
  });
});

describe('what bava writes for the AI', () => {
  it('makes a page: link into an address from this page', () => {
    expect(written('[Plan](page:Marketing/Launch%20plan.md)', 'Roadmap.md')).toEqual({ markdown: '[Plan](Marketing/Launch%20plan.md)' });
    expect(written('[Back](page:Roadmap.md)', 'Marketing/Launch plan.md')).toEqual({ markdown: '[Back](../Roadmap.md)' });
  });

  it('links a heading by its words, on another page or this one', () => {
    expect(written('[Next](page:Roadmap.md#Next%20steps)', 'Marketing/Launch plan.md')).toEqual({ markdown: '[Next](../Roadmap.md#next-steps)' });
    expect(written('[Next](page:Roadmap.md#Next%20steps)', 'Roadmap.md')).toEqual({ markdown: '[Next](#next-steps)' });
  });

  it('writes a date chip from its day, in its own words', () => {
    expect(written('Due <time datetime="2026-10-02">soon</time>.', 'Roadmap.md')).toEqual({ markdown: 'Due <time datetime="2026-10-02">2 Oct 2026</time>.' });
  });

  it('refuses a day that does not exist', () => {
    expect(written('<time datetime="2026-02-30">then</time>', 'Roadmap.md')).toEqual({ problem: '2026-02-30 is not a day' });
  });

  it('leaves the rest as it was', () => {
    expect(written('[Site](https://example.com) and [Plan](Plan.md)', 'Roadmap.md')).toEqual({ markdown: '[Site](https://example.com) and [Plan](Plan.md)' });
  });
});
