/**
 * Typing a shape's label or a text element's text.
 *
 * The commit policy is pure functions over history, one step per edit. The
 * editor itself is a textarea placed over the element: plain DOM, created and
 * removed imperatively like the stage, never a Svelte component per element.
 * While it has focus, canvas keys stand down, because `editTarget` treats a
 * textarea as a field.
 */
import { tableLayout } from './table-layout';
import { growToLabel, labelArea } from './label-box';
import type { History } from './history';
import type { ElementId, SceneData, SceneElement } from './scene';
import { isKnown, isLocked, isShapeType } from './scene';
import { angleOfElement, containsPoint, toLocal } from './rotate';
import { ICON_LABEL_GAP, ICON_LABEL_WIDTH, iconBounds } from './icons/icon-look';
import { nearElement } from './hit';
import type { TextPaint } from './paint';

import type { Point } from './viewport';
import { composing } from '../shell/keys';

/**
 * Set or clear a shape's label, as one undo step. `need`, when given, is the
 * height the shape needs for a label as it will be drawn: a shape too short
 * for its new label grows to it in the same step.
 */
export function commitLabel(history: History, id: ElementId, value: string, need?: (element: SceneElement) => number): void {
  const label = value.trim();
  history.mutate((draft) => {
    const element = draft.elements.find((e) => e.id === id) as (SceneElement & { label?: string }) | undefined;
    if (!element) return;
    if (label) {
      if (element.label !== label) element.label = label;
    } else if ('label' in element) {
      delete element.label;
    }
    if (need) growToLabel(element, need);
  });
}

/**
 * Set or clear an icon's label, as one undo step: the label and its measured
 * size are written, or removed, together. The same label records nothing.
 */
export function commitIconLabel(
  history: History,
  id: ElementId,
  value: string,
  measure: (label: string) => { width: number; height: number },
): void {
  const label = value.trim();
  const current = history.current.elements.find((e) => e.id === id) as (SceneElement & { label?: string }) | undefined;
  if (!current || (current.label ?? '') === label) return;
  history.mutate((draft) => {
    const element = draft.elements.find((e) => e.id === id) as
      | (SceneElement & { label?: string; measuredWidth?: number; measuredHeight?: number })
      | undefined;
    if (!element) return;
    if (!label) {
      delete element.label;
      delete element.measuredWidth;
      delete element.measuredHeight;
      return;
    }
    const size = measure(label);
    element.label = label;
    element.measuredWidth = size.width;
    element.measuredHeight = size.height;
  });
}

/**
 * Set a text element's text and its measured size, as one undo step. The size
 * is measured here and stored, never recomputed on open. An emptied text
 * element is deleted: nothing could see or select it.
 */
export function commitText(
  history: History,
  id: ElementId,
  value: string,
  measure: (text: string) => { width: number; height: number },
): void {
  history.mutate((draft) => {
    const index = draft.elements.findIndex((e) => e.id === id);
    if (index < 0) return;
    if (!value.trim()) {
      draft.elements.splice(index, 1);
      return;
    }
    const element = draft.elements[index] as SceneElement & { text: string; measuredWidth: number; measuredHeight: number };
    if (element.text === value) return;
    const size = measure(value);
    element.text = value;
    element.measuredWidth = size.width;
    element.measuredHeight = size.height;
    element.w = size.width;
    element.h = size.height;
  });
}

/** What the field shows for a table or class: its name, then its rows, a line each. */
export function tableText(element: { name?: string; rows?: string }): string {
  const name = element.name ?? '';
  return element.rows ? `${name}\n${element.rows}` : name;
}

/**
 * Set a table's or class's name (the first line) and rows (the rest, exactly
 * as typed) as one undo step; a change of rows makes its height theirs. The
 * field left as it opened records nothing, whatever the name holds. Emptied,
 * it is removed, as emptied text is.
 */
export function commitTable(history: History, id: ElementId, value: string): void {
  const element = history.current.elements.find((e) => e.id === id) as (SceneElement & { name: string; rows: string }) | undefined;
  if (!element || value === tableText(element)) return;
  const newline = value.indexOf('\n');
  const name = (newline < 0 ? value : value.slice(0, newline)).trim();
  const rows = newline < 0 ? '' : value.slice(newline + 1);
  history.mutate((draft) => {
    const index = draft.elements.findIndex((e) => e.id === id);
    if (index < 0) return;
    if (!value.trim()) {
      draft.elements.splice(index, 1);
      return;
    }
    const table = draft.elements[index] as SceneElement & { name: string; rows: string };
    const rowsChanged = rows !== table.rows;
    table.name = name;
    table.rows = rows;
    if (rowsChanged) table.h = tableLayout({ ...table, name, rows }).height;
  });
}

/**
 * The topmost shape, frame or text element under a point, which can be typed
 * into. `lineTolerance` is how near an arrow counts, in scene units: the caller
 * divides `--size-hit-tolerance` by the zoom, as the pointer handler does.
 */
export function editableAt(scene: SceneData, point: Point, lineTolerance: number): SceneElement | undefined {
  const hits = scene.elements.filter((e) => {
    if (isLocked(e) || !isKnown(e)) return false;
    // An arrow carries a label too, and is typed on where it is drawn: its
    // box is mostly empty space.
    if (e.type === 'arrow') return nearElement(e, point, lineTolerance);
    // An icon is typed on at its square or at its label under it.
    if (e.type === 'icon') {
      const local = toLocal(point, e);
      const box = angleOfElement(e) === 0 ? iconBounds(e) : { x: e.x, y: e.y, w: e.w, h: e.h };
      return local.x >= box.x && local.x <= box.x + box.w && local.y >= box.y && local.y <= box.y + box.h;
    }
    if (!(isShapeType(e.type) || e.type === 'text' || e.type === 'frame' || e.type === 'code' || e.type === 'table' || e.type === 'class')) return false;
    // Where the element is drawn, rotation included: the field opens on the
    // shape the user double-clicked, not on the box it is stored as.
    return containsPoint(e, point);
  });
  return hits[hits.length - 1];
}

/**
 * Place typed text at a point, measured, as one undo step. Nothing is recorded
 * for empty text, so placing text and changing your mind leaves no trace and
 * undo can never uncover an invisible element. Returns the new id, or null.
 */
export function insertText(
  history: History,
  point: Point,
  value: string,
  measure: (text: string) => { width: number; height: number },
): ElementId | null {
  if (!value.trim()) return null;
  const id = `t${history.current.elements.length + 1}-${Math.random().toString(36).slice(2, 8)}`;
  const size = measure(value);
  history.mutate((draft) => {
    draft.elements.push({
      id,
      type: 'text',
      x: point.x,
      y: point.y,
      w: size.width,
      h: size.height,
      // Above everything: count + 1 repeats a z once anything was deleted.
      z: draft.elements.reduce((max, e) => Math.max(max, e.z), 0) + 1,
      text: value,
      measuredWidth: size.width,
      measuredHeight: size.height,
    } as SceneElement);
  });
  return id;
}

export type EditorRequest = {
  value: string;
  /** Free text reads left to right; a shape's label is centred. */
  align?: 'left' | 'center';
  /** Where the element is on screen, relative to the host. */
  rect: { x: number; y: number; width: number; height: number };
  /** The element's angle, so the field sits on a rotated shape. */
  angle?: number;
  /**
   * The on-screen size of a value, for free text: the field grows to it as the
   * user types. Omitted for a label, which keeps its shape's box.
   */
  measure?: (value: string) => { width: number; height: number };
  /** Free text kept narrower than its lines, wrapped at its width as the stage draws it. */
  wraps?: boolean;
  /**
   * How the text is drawn (`paintFor(element).font`), so the field looks like
   * it. Omitted, the stylesheet's defaults apply.
   */
  font?: TextPaint;
  /** The element's opacity, 0 to 1. */
  opacity?: number;
  /** The view's zoom: the font is scaled by it, as the drawn text is. */
  zoom?: number;
  /**
   * Grow taller as lines are typed, about the middle of `rect`, rather than
   * padding the top (an arrow's label, which sits centred on its spot).
   */
  growCentred?: boolean;
  /**
   * The on-screen height of a value once wrapped, for a label placed by its
   * vertical alignment: the field is pushed down by the free space, as the
   * stage places the text.
   */
  textHeight?: (value: string) => number;
  onCommit: (value: string) => void;
};

/**
 * The box a label is drawn in, in scene units, as the stage lays it out: the
 * area inside its shape (`labelArea`). Free text has its own box. The field
 * covers this box, so its text wraps and sits where the stage will draw it.
 */
export function labelBox(element: SceneElement, inset: number): { x: number; y: number; w: number; h: number } {
  if (element.type === 'text' || element.type === 'arrow') return { x: element.x, y: element.y, w: element.w, h: element.h };
  // Under the icon, as wide as its label is broken.
  if (element.type === 'icon') {
    const w = Math.max(element.w, ICON_LABEL_WIDTH);
    return { x: element.x + element.w / 2 - w / 2, y: element.y + element.h + ICON_LABEL_GAP, w, h: element.measuredHeight ?? 0 };
  }
  const area = labelArea(element.type, element.w, element.h, inset);
  return { x: element.x + area.x, y: element.y + area.y, w: area.w, h: area.h };
}

export class LabelEditor {
  #host: HTMLElement;
  #field: HTMLTextAreaElement | null = null;
  #commit: (() => void) | null = null;

  constructor(host: HTMLElement) {
    this.#host = host;
  }

  get isOpen(): boolean {
    return this.#field !== null;
  }

  /** Whether an event started inside the editor, which the canvas must ignore. */
  contains(target: EventTarget | null): boolean {
    return target instanceof Node && this.#field !== null && this.#field.contains(target);
  }

  open(request: EditorRequest): void {
    // Anything typed into an editor still open is kept, not dropped.
    this.commit();
    const field = document.createElement('textarea');
    field.className = 'bava-label-editor';
    const { font } = request;
    field.style.textAlign = font?.align ?? request.align ?? 'center';
    field.value = request.value;
    if (font) {
      // The drawn text's own style, scaled as the stage scales it, so typing
      // looks like the result.
      const zoom = request.zoom ?? 1;
      Object.assign(field.style, {
        fontFamily: font.family,
        fontSize: `${font.size * zoom}px`,
        lineHeight: String(font.lineHeight),
        color: font.colour,
      });
    }
    if (request.opacity !== undefined) field.style.opacity = String(request.opacity);
    // Free text grows to its lines, or wraps at its width when kept narrower;
    // a label wraps inside its box, as drawn, a word too wide for a line
    // broken across lines.
    field.style.whiteSpace = request.measure && !request.wraps ? 'pre' : 'pre-wrap';
    if (!request.measure) field.style.overflowWrap = 'anywhere';
    // Position and size are the element's, in screen units, set inline because
    // they change with every element; the minimum size is a token in the
    // stylesheet.
    Object.assign(field.style, {
      left: `${request.rect.x}px`,
      top: `${request.rect.y}px`,
      width: `${request.rect.width}px`,
      height: `${request.rect.height}px`,
      // The field turns with the element, about the same centre the stage
      // turns the shape about, so typing happens on the shape.
      transform: request.angle ? `rotate(${request.angle}deg)` : '',
    });

    let done = false;
    const commit = () => {
      if (done) return;
      done = true;
      const value = field.value;
      this.#field = null;
      this.#commit = null;
      field.remove();
      request.onCommit(value);
    };
    field.addEventListener('keydown', (event) => {
      // Escape, or Cmd/Ctrl+Enter, commits; plain Enter is a new line. Enter
      // that confirms a character being composed (an input method) is not.
      if (composing(event)) {
        event.stopPropagation();
        return;
      }
      if (event.key === 'Escape' || (event.key === 'Enter' && (event.metaKey || event.ctrlKey))) {
        event.preventDefault();
        commit();
      }
      // The canvas must not see keys typed here.
      event.stopPropagation();
    });
    field.addEventListener('blur', commit);
    const { textHeight } = request;
    if (textHeight) {
      // The stage places a label by its vertical alignment; the field does it
      // with the free space above the text, recomputed as lines come and go.
      const place = () => {
        if (request.growCentred) {
          // Taller as lines come, the middle kept where it opened.
          const height = Math.max(request.rect.height, textHeight(field.value));
          field.style.height = `${height}px`;
          field.style.top = `${request.rect.y - (height - request.rect.height) / 2}px`;
          return;
        }
        // Taller than its box, the field grows down with the lines, as the
        // shape will grow to hold them.
        const height = textHeight(field.value);
        field.style.height = `${Math.max(request.rect.height, height)}px`;
        const free = Math.max(0, request.rect.height - height);
        const align = font?.verticalAlign ?? 'middle';
        field.style.paddingTop = `${align === 'top' ? 0 : align === 'bottom' ? free : free / 2}px`;
      };
      place();
      field.addEventListener('input', place);
    }
    const { measure } = request;
    if (measure) {
      // The stylesheet's minimum size still applies below the measurement.
      field.addEventListener('input', () => {
        const size = measure(field.value);
        field.style.width = `${size.width}px`;
        field.style.height = `${size.height}px`;
      });
    }

    this.#host.append(field);
    this.#field = field;
    this.#commit = commit;
    field.focus();
    field.select();
  }

  /** Commit and close an open editor, if there is one. */
  commit(): void {
    this.#commit?.();
  }

  destroy(): void {
    this.commit();
  }
}
