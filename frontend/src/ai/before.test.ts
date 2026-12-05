import { describe, expect, it } from 'vitest';
import { createBefore } from './before';

const scene = { version: 1, elements: [] };
const page = (source: string) => ({ source, scene });
const SPACE = '/w/Acme';
const OTHER = '/w/Other';

describe('pages as they were before the AI changed them', () => {
  it('keeps the first state only, until it is taken', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('two'));
    before.remember(SPACE, 'Notes.md', page('two'), page('three'));
    expect(before.take(SPACE, 'Notes.md', 'three')?.source).toBe('one');
    expect(before.take(SPACE, 'Notes.md', 'three')).toBeNull();
  });

  it('follows a page renamed or moved', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('two'));
    before.moved(SPACE, 'Notes.md', 'Archive/Notes.md');
    expect(before.take(SPACE, 'Notes.md', 'two')).toBeNull();
    expect(before.take(SPACE, 'Archive/Notes.md', 'two')?.source).toBe('one');
  });

  // A folder moved carried its pages away from their state.
  it('follows the pages inside a folder moved', () => {
    const before = createBefore();
    before.remember(SPACE, 'Plans/Q1.md', page('one'), page('two'));
    before.moved(SPACE, 'Plans', 'Archive/Plans');
    expect(before.take(SPACE, 'Archive/Plans/Q1.md', 'two')?.source).toBe('one');
  });

  it('a folder named like the page is not the page', () => {
    const before = createBefore();
    before.remember(SPACE, 'Plans 2/Q1.md', page('one'), page('two'));
    before.moved(SPACE, 'Plans', 'Archive/Plans');
    expect(before.take(SPACE, 'Plans 2/Q1.md', 'two')?.source).toBe('one');
  });

  // A page of the same name in another Space opened with this one's history.
  it('belongs to its Space', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('two'));
    expect(before.take(OTHER, 'Notes.md', 'two')).toBeNull();
    expect(before.take(SPACE, 'Notes.md', 'two')?.source).toBe('one');
  });

  it('follows its Space renamed', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('two'));
    before.renameSpace(SPACE, '/w/Acme 2');
    expect(before.take(SPACE, 'Notes.md', 'two')).toBeNull();
    expect(before.take('/w/Acme 2', 'Notes.md', 'two')?.source).toBe('one');
  });

  it('forgets a page trashed, and the pages of a folder trashed', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('two'));
    before.remember(SPACE, 'Plans/Q1.md', page('one'), page('two'));
    before.remember(SPACE, 'Plans 2/Q1.md', page('one'), page('two'));
    before.forgetWithin(SPACE, 'Notes.md');
    before.forgetWithin(SPACE, 'Plans');
    expect(before.take(SPACE, 'Notes.md', 'two')).toBeNull();
    expect(before.take(SPACE, 'Plans/Q1.md', 'two')).toBeNull();
    expect(before.take(SPACE, 'Plans 2/Q1.md', 'two')?.source).toBe('one');
  });

  // Go writes the page with the canvas block after one blank line, so the
  // prose reads back with its end evened out.
  it('a page reading back with other trailing newlines is still as the AI left it', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('Hello'));
    expect(before.take(SPACE, 'Notes.md', 'Hello\n')?.source).toBe('one');
    before.remember(SPACE, 'Notes.md', page('one'), page('Hello\n\n'));
    expect(before.take(SPACE, 'Notes.md', 'Hello\n')?.source).toBe('one');
  });

  // ⌘Z would have put back the page from before the AI over what was
  // written to it since, by hand or by another program.
  it('forgets a page that no longer reads as the AI left it', () => {
    const before = createBefore();
    before.remember(SPACE, 'Notes.md', page('one'), page('two'));
    expect(before.take(SPACE, 'Notes.md', 'two, then edited elsewhere')).toBeNull();
    expect(before.take(SPACE, 'Notes.md', 'two')).toBeNull();
  });
});
