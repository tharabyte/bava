/**
 * Keeps the focus where a person moved it as a list closed (`Select`,
 * `Combobox`): called when the list closes, with the `control` the list opens
 * from, the `root` around it and the `list`, which is portalled elsewhere.
 *
 * Ark focuses the control a frame after the list closes, wherever the focus
 * is by then, and has no option for it. Until that frame has passed, the
 * control refuses focus given by code while another field has it.
 */
export function keepFocusMovedOn(control: HTMLElement | null, root: string, list: HTMLElement | null) {
  if (!control) return;
  control.focus = (options) => {
    if (!focusIsElsewhere(control, root, list)) HTMLElement.prototype.focus.call(control, options);
  };
  // Ark asks for its frame just after this one, so it is over by the next.
  requestAnimationFrame(() => requestAnimationFrame(() => Reflect.deleteProperty(control, 'focus')));
}

/** Whether something other than the control and its list has the focus. What holds the control, the page or a dialog, does not count. */
function focusIsElsewhere(control: HTMLElement, root: string, list: HTMLElement | null): boolean {
  const active = document.activeElement;
  if (!active || active.contains(control)) return false;
  return !control.closest(root)?.contains(active) && !list?.contains(active);
}
