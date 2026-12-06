/**
 * Whether a key press belongs to text an input method is still composing
 * (Japanese, Chinese, Korean and more): Enter there picks a candidate, so it
 * is the input method's, never a command. WebKit reports some such presses
 * only by key code 229.
 */
export function composing(event: { isComposing?: boolean; keyCode?: number }): boolean {
  return Boolean(event.isComposing) || event.keyCode === 229;
}
