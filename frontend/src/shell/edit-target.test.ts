// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { canvasKeyStandsDown, editTarget as target, fieldSelection } from './edit-target';

const editTarget = (el: Element | null) => target(el, { canvasVisible: true });

function inside(html: string, selector: string): Element | null {
  document.body.innerHTML = html;
  return document.querySelector(selector);
}

// Undo, Redo, Select All and Delete arrive from the native menu, not as key
// presses, so nothing routes them by focus unless this does.
describe('editTarget', () => {
  it('routes to the source editor when CodeMirror has focus', () => {
    expect(editTarget(inside('<div class="cm-editor"><div class="cm-content" contenteditable></div></div>', '.cm-content'))).toBe('source');
  });

  // The page's editor is editable text too, but it keeps its own history and
  // clipboard handling: it is not a plain field.
  it('routes to the Document editor when the page has focus', () => {
    expect(editTarget(inside('<div class="ProseMirror bava-doc" contenteditable><p>x</p></div>', 'p'))).toBe('document');
  });

  // A code block's caption is an input inside the page: ⌘A then ⌘X there
  // selected and emptied the whole page.
  it('routes to a field inside the page, such as a caption', () => {
    expect(editTarget(inside('<div class="ProseMirror bava-doc" contenteditable><figure><input class="caption"></figure></div>', 'input'))).toBe('field');
    expect(editTarget(inside('<div class="ProseMirror bava-doc" contenteditable><textarea></textarea></div>', 'textarea'))).toBe('field');
  });

  // The Files tree takes back the AI's renames and moves; its rename field is
  // still a field.
  it('⌘Z routes to Files when the tree has focus', () => {
    expect(target(inside('<div class="space-tree"><div role="treeitem" tabindex="0">Notes</div></div>', '[role="treeitem"]'), { canvasVisible: true, filesUndo: true })).toBe('files');
    expect(editTarget(inside('<div class="space-tree"><input class="rename"></div>', 'input'))).toBe('field');
  });

  it('commands Files has no use for go where they went before', () => {
    const row = inside('<div class="space-tree"><div role="treeitem" tabindex="0">Notes</div></div>', '[role="treeitem"]');
    expect(target(row, { canvasVisible: true, filesUndo: false })).toBe('canvas');
    expect(target(row, { canvasVisible: true, filesUndo: true })).toBe('files');
  });

  it('routes to the field when a text input has focus', () => {
    expect(editTarget(inside('<input>', 'input'))).toBe('field');
    expect(editTarget(inside('<textarea></textarea>', 'textarea'))).toBe('field');
    expect(editTarget(inside('<div contenteditable></div>', 'div'))).toBe('field');
  });

  it('routes to the canvas otherwise', () => {
    expect(editTarget(inside('<button></button>', 'button'))).toBe('canvas');
    expect(editTarget(document.body)).toBe('canvas');
    expect(editTarget(null)).toBe('canvas');
  });

  it('never reaches a hidden canvas', () => {
    expect(target(document.body, { canvasVisible: false })).toBe('none');
    expect(target(null, { canvasVisible: false })).toBe('none');
  });

  it('never reaches the canvas from inside a dialog', () => {
    expect(editTarget(inside('<div role="dialog"><button></button></div>', 'button'))).toBe('none');
    expect(editTarget(inside('<div role="dialog"><input></div>', 'input'))).toBe('field');
  });

  it('reads the selection inside a text input', () => {
    const input = inside('<input value="hello world">', 'input') as HTMLInputElement;
    input.setSelectionRange(0, 5);
    expect(fieldSelection(input)).toBe('hello');
  });
});

describe('canvasKeyStandsDown', () => {
  // Enter and Space activate a focused button; arrows move within a menu or a
  // radio group. The canvas must leave those keys to the control, or buttons
  // stop working from the keyboard.
  it('leaves activation and navigation keys to a focused control', () => {
    const button = inside('<button></button>', 'button');
    for (const key of ['Enter', ' ', 'ArrowDown', 'ArrowLeft', 'Tab']) {
      expect(canvasKeyStandsDown(button, key, false), key).toBe(true);
    }
    const radio = inside('<div role="radiogroup"><div role="radio" tabindex="0"></div></div>', '[role=radio]');
    expect(canvasKeyStandsDown(radio, 'ArrowRight', false)).toBe(true);
  });

  // Tool letters and Delete still act on the canvas after clicking a rail
  // button, which keeps the focus.
  it('lets tool letters and Delete through from a focused control', () => {
    const button = inside('<button></button>', 'button');
    expect(canvasKeyStandsDown(button, 'r', false)).toBe(false);
    expect(canvasKeyStandsDown(button, 'Backspace', false)).toBe(false);
  });

  // A menu takes focus a moment after it opens; a key pressed in between
  // would otherwise move the selection under it.
  it('stands down for every key while a menu is open', () => {
    for (const key of ['ArrowDown', 'Enter', 'Backspace', 'r']) {
      expect(canvasKeyStandsDown(document.body, key, false, true), key).toBe(true);
    }
    expect(canvasKeyStandsDown(document.body, 'ArrowDown', false, false)).toBe(false);
  });

  it('stands down for a key something else already handled', () => {
    expect(canvasKeyStandsDown(document.body, 'Enter', true)).toBe(true);
    expect(canvasKeyStandsDown(document.body, 'Enter', false)).toBe(false);
  });
});

// Two CodeMirrors exist now: the D2 source pane, and the editor that opens
// over a code block. Undo in one must not reach the other.
describe('a code block editor', () => {
  it('is its own target, not the source pane', () => {
    document.body.innerHTML = `
      <div class="cm-editor" id="pane"><div class="cm-content" id="paneContent"></div></div>
      <div class="bava-code-editor"><div class="cm-editor"><div class="cm-content" id="codeContent"></div></div></div>
    `;
    expect(editTarget(document.getElementById('paneContent'))).toBe('source');
    expect(editTarget(document.getElementById('codeContent'))).toBe('code');
  });
});
