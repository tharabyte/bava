/**
 * Where an edit command goes.
 *
 * Undo, Redo, Select All and Delete come from the native menu as commands,
 * so the focused element, not the key event, decides who receives them.
 * The source editor keeps its own history; so does the editor that opens over
 * a code block, which is a different CodeMirror and must not receive the
 * source pane's undo; a text field keeps the browser's; the Files tree takes
 * back the AI's renames and moves; everything else is the canvas.
 */
export type EditTarget = 'source' | 'code' | 'document' | 'field' | 'files' | 'canvas' | 'none';

/**
 * `filesUndo` is Undo with an AI rename or move to take back.
 * `canvasVisible` guards the fallback: with the canvas hidden, Select All
 * then Delete must not empty a canvas the user cannot see. Focus inside a
 * dialog never reaches the canvas behind it either.
 */
export function editTarget(focused: Element | null, context: { canvasVisible: boolean; filesUndo?: boolean }): EditTarget {
  // Checked before `.cm-editor`, because a code block's editor is one too.
  if (focused?.closest('.bava-code-editor')) return 'code';
  if (focused?.closest('.cm-editor')) return 'source';
  // A field is a field even inside the page (a code block's caption), so
  // checked before the page.
  if (focused?.closest('input, textarea')) return 'field';
  // The page's editor keeps its own history and clipboard handling.
  if (focused?.closest('.bava-doc')) return 'document';
  if (focused?.closest('[contenteditable]')) return 'field';
  // The Files tree: Undo there takes back the AI's last rename or move;
  // with none, and for every other command, it goes where it did before.
  if (context.filesUndo && focused?.closest('.space-tree')) return 'files';
  if (focused?.closest('[role="dialog"], [role="alertdialog"]')) return 'none';
  return context.canvasVisible ? 'canvas' : 'none';
}

/** The selected text in a focused text field, for Copy and Cut. */
export function fieldSelection(focused: Element | null): string {
  if (focused instanceof HTMLInputElement || focused instanceof HTMLTextAreaElement) {
    const { selectionStart: start, selectionEnd: end, value } = focused;
    return start === null || end === null ? '' : value.slice(start, end);
  }
  return globalThis.getSelection?.()?.toString() ?? '';
}

const CONTROL = 'button, a[href], select, [role="button"], [role="menu"], [role="menuitem"], [role="radio"], [role="radiogroup"], [role="tab"], [role="toolbar"]';
const CONTROL_KEYS = new Set(['Enter', ' ', 'Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight']);

/**
 * Whether a canvas keyboard shortcut must leave this key alone. A focused
 * control owns its activation and navigation keys (Enter and Space press a
 * button, arrows move within a menu or radio group), and a key something else
 * already handled is not the canvas's. Nor is any key while a menu is open.
 */
export function canvasKeyStandsDown(target: Element | null, key: string, defaultPrevented: boolean, menuOpen = false): boolean {
  if (defaultPrevented) return true;
  // An open menu owns the keyboard, also in the moment before it takes focus.
  if (menuOpen) return true;
  return CONTROL_KEYS.has(key) && Boolean(target?.closest(CONTROL));
}
