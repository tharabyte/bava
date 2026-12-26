/** Whether something other than a dropdown's parts has the focus. What holds the dropdown, the page or a dialog, does not count. */
function focusIsElsewhere(target: HTMLElement, parts: (Element | null | undefined)[]): boolean {
  const active = document.activeElement;
  if (!active || active.contains(target)) return false;
  return !parts.some((part) => part?.contains(active));
}

/**
 * Keeps a dropdown whose list is closing from taking the focus back from a
 * field reached since. Ark focuses the dropdown's button or field (`target`) a
 * frame after the list closes, wherever the focus is by then, and has no
 * option for it. Until that frame has passed, `target` refuses focus given by
 * code while something outside the dropdown (`inside` gives its parts) has it.
 */
export function keepFocusMovedOn(target: HTMLElement | null, inside: () => (Element | null | undefined)[]): void {
  if (!target) return;
  target.focus = (options) => {
    if (!focusIsElsewhere(target, inside())) HTMLElement.prototype.focus.call(target, options);
  };
  // Ark asks for its frame just after this one, so it is over by the next.
  requestAnimationFrame(() => requestAnimationFrame(() => Reflect.deleteProperty(target, 'focus')));
}
