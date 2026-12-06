/**
 * Recolouring a selection.
 *
 * Pure policy over history: which element types take which colour, what a
 * selection currently shows, and applying a swatch as one undo step.
 */
import type { History } from './history';
import type { ElementId, SceneData, SceneElement } from './scene';
import { isKnown, isShapeType } from './scene';
import { anchorFor, BINDING_REACH_MIN, drawnPoints } from './binding';
import { angleOfElement } from './rotate';
import { tidy } from './resize';
import { CODE_FONT_SIZE, PROPERTY_DEFAULTS } from './style-defaults';
import { defaultAlign, defaultVerticalAlign } from './paint';
import { iconEntry, parseIconName } from './icons/sets';

export type StyleKey = 'fill' | 'stroke' | 'color';

/**
 * The elements a style or property choice is written to: each selected
 * element, a group as its members, nested groups too. A group draws nothing,
 * so its look is its members'.
 */
export function styleTargets(scene: SceneData, ids: ElementId[]): ElementId[] {
  const byId = new Map(scene.elements.map((element) => [element.id, element]));
  const out: ElementId[] = [];
  const seen = new Set<ElementId>();
  const visit = (id: ElementId) => {
    const element = byId.get(id);
    if (!element || !isKnown(element) || seen.has(id)) return;
    seen.add(id);
    if (element.type === 'group') element.children.forEach(visit);
    else out.push(id);
  };
  ids.forEach(visit);
  return out;
}

/** The colour keys an element type takes, per `docs/file-format.md`. */
export function styleKeysFor(type: string): StyleKey[] {
  if (isShapeType(type)) return ['fill', 'stroke', 'color'];
  switch (type) {
    case 'line':
    case 'arrow':
    case 'stroke':
      return ['stroke'];
    case 'frame':
      return ['stroke', 'color'];
    case 'text':
    case 'icon':
      return ['color'];
    case 'table':
    case 'class':
      return ['fill', 'stroke', 'color'];
    default:
      return [];
  }
}

/**
 * The colour keys an element takes: its type's, and a fill on a closed line
 * (`docs/file-format.md`, "Lines, arrows and strokes").
 */
export function styleKeysOf(element: SceneElement): StyleKey[] {
  // A custom icon keeps its own colours.
  if (element.type === 'icon' && parseIconName(element.icon)?.set === 'custom') return [];
  const keys = styleKeysFor(element.type);
  return element.type === 'line' && (element as { closed?: boolean }).closed === true ? ['fill', ...keys] : keys;
}

/**
 * Set `key` to a swatch on every selected element that takes it, or clear it
 * back to the theme default with `null`. One undo step.
 */
export function applyStyle(history: History, ids: ElementId[], key: StyleKey, swatch: string | null): void {
  const selected = new Set(ids);
  history.mutate((draft) => {
    for (const element of draft.elements) {
      if (!selected.has(element.id) || !styleKeysOf(element).includes(key)) continue;
      const styled = element as typeof element & Partial<Record<StyleKey, string>>;
      if (swatch === null) {
        if (key in styled) delete styled[key];
      } else if (styled[key] !== swatch) {
        styled[key] = swatch;
      }
    }
  });
}

/**
 * What the picker should show for `key`: the swatch every applicable element
 * shares, `null` when they all use the default, `mixed` when they differ, or
 * `unavailable` when nothing selected takes the key.
 */
export function currentStyle(scene: SceneData, ids: ElementId[], key: StyleKey): string | null | 'mixed' | 'unavailable' {
  const selected = new Set(ids);
  const values = scene.elements
    .filter((e) => selected.has(e.id) && styleKeysOf(e).includes(key))
    .map((e) => (e as typeof e & Partial<Record<StyleKey, string>>)[key] ?? null);
  if (values.length === 0) return 'unavailable';
  return values.every((value) => value === values[0]) ? values[0] : 'mixed';
}

/** The selected elements that take a colour (`color`). */
function coloured(scene: SceneData, ids: ElementId[]): SceneElement[] {
  const selected = new Set(ids);
  return scene.elements.filter((e) => selected.has(e.id) && styleKeysOf(e).includes('color'));
}

/**
 * The colour the Brand swatch shows: the first logo's own, when every
 * selected element that takes a colour is a logo; otherwise null, and no
 * Brand is offered.
 */
export function brandOf(scene: SceneData, ids: ElementId[]): string | null {
  const taking = coloured(scene, ids);
  if (taking.length === 0 || !taking.every((e) => e.type === 'icon' && parseIconName(e.icon)?.set === 'logo')) return null;
  const hex = iconEntry((taking[0] as SceneElement & { icon: string }).icon)?.hex;
  return hex ? `#${hex}` : null;
}

/** Whether every selected element that takes a colour is an icon, so its picker is named for icons. */
export function colourIsIcons(scene: SceneData, ids: ElementId[]): boolean {
  const taking = coloured(scene, ids);
  return taking.length > 0 && taking.every((e) => e.type === 'icon');
}

/** A copied style: each key the source takes, `null` where it used the default. */
export type CopiedStyle = Partial<Record<StyleKey | PropertyKey, string | number | null>> & {
  /** The scale a copied size is on: the source's. */
  sizeScale?: SizeScale;
};

/** Keys Copy Styles leaves behind: an arrow's kind and a code block's language are its own. */
const NOT_A_STYLE: PropertyKey[] = ['arrowType', 'language'];

/**
 * The style of one element, for Paste Styles: its colours, and the other
 * style keys it takes (width, line style, opacity, edges, text size and
 * alignment, an arrow's heads).
 */
export function copyStyle(element: SceneElement): CopiedStyle {
  const styled = element as unknown as Record<string, string | number | undefined>;
  const keys = [...styleKeysOf(element), ...propertyKeysFor(element.type).filter((key) => !NOT_A_STYLE.includes(key))];
  return { ...Object.fromEntries(keys.map((key) => [key, styled[key] ?? null])), sizeScale: scaleOf(element.type) };
}

/**
 * Apply a copied style to every selected element: each copied key it takes is
 * set, or cleared back to the default. One undo step.
 */
export function pasteStyle(
  history: History,
  ids: ElementId[],
  style: CopiedStyle,
  /** Called on each element pasted onto, in the same step (a code block refitted). */
  adjust?: (element: SceneElement) => void,
): void {
  const selected = new Set(ids);
  history.mutate((draft) => {
    for (const element of draft.elements) {
      if (!selected.has(element.id)) continue;
      const styled = element as unknown as Record<string, string | number | undefined>;
      const keys = [...styleKeysOf(element), ...propertyKeysFor(element.type).filter((key) => !NOT_A_STYLE.includes(key))];
      for (const key of keys) {
        if (!(key in style)) continue;
        const copied = style[key as keyof CopiedStyle];
        // A size in the element's own scale.
        const value = copied !== null && copied !== undefined && key === 'fontSize' ? fontSizeFor(element.type, copied, style.sizeScale) : copied;
        if (value === null || value === undefined || value === defaultFor(key as PropertyKey, element.type)) {
          if (key in styled) delete styled[key];
        } else if (styled[key] !== value) {
          styled[key] = value;
        }
      }
      adjust?.(element as SceneElement);
    }
  });
}

/** The style properties of `docs/file-format.md`, beyond the three colours. */
export type PropertyKey =
  | 'language'
  | 'strokeWidth'
  | 'strokeStyle'
  | 'edges'
  | 'opacity'
  | 'fontSize'
  | 'align'
  | 'verticalAlign'
  | 'arrowType'
  | 'startArrowhead'
  | 'endArrowhead'
  | 'labelDirection';

export type PropertyValue = string | number;

/** Shapes drawn as polygons: their corners can round. */
const ROUNDABLE = new Set(['rect', 'diamond', 'hexagon', 'parallelogram', 'line']);

const STROKE_KEYS: PropertyKey[] = ['strokeWidth', 'strokeStyle'];
const LABEL_KEYS: PropertyKey[] = ['fontSize', 'align', 'verticalAlign'];

/**
 * The property keys an element type takes, per `docs/file-format.md`. Every
 * element takes `opacity`; the rest follow what the element draws.
 */
export function propertyKeysFor(type: string): PropertyKey[] {
  const keys: PropertyKey[] = [];
  if (isShapeType(type)) keys.push(...STROKE_KEYS, ...LABEL_KEYS);
  switch (type) {
    case 'line':
      // The kind picker turns a line into an arrow.
      keys.push(...STROKE_KEYS, 'arrowType');
      break;
    case 'stroke':
      keys.push(...STROKE_KEYS);
      break;
    case 'arrow':
      // A label's size too.
      keys.push(...STROKE_KEYS, 'arrowType', 'startArrowhead', 'endArrowhead', 'fontSize', 'labelDirection');
      break;
    case 'frame':
      keys.push(...STROKE_KEYS, ...LABEL_KEYS);
      break;
    case 'table':
    case 'class':
      // A box and its words; the rows are laid out by their own rules.
      keys.push(...STROKE_KEYS);
      break;
    case 'text':
      keys.push('fontSize', 'align');
      break;
    case 'icon':
      // Its label's size; the drawing is the icon's own.
      keys.push('fontSize');
      break;
    case 'code':
      // A code block's look comes from its language and the theme; the shape
      // controls would mean nothing on it.
      // Its size too, from the code sizes.
      keys.push('language', 'fontSize');
      break;
    default:
      break;
  }
  if (ROUNDABLE.has(type)) keys.push('edges');
  keys.push('opacity');
  return keys;
}

/**
 * Set a property on every selected element that takes it, or clear it back to
 * the default with `null`. One undo step.
 */
export function applyProperty(
  history: History,
  ids: ElementId[],
  key: PropertyKey,
  value: PropertyValue | null,
  /** Called on each element the choice changed, in the same step (a code block re-measured). */
  adjust?: (element: SceneElement) => void,
): void {
  const selected = new Set(ids);
  // A size was chosen from the code sizes only when every element taking one
  // is a code block, as the toolbar offers them (`toolbar.ts`).
  const from: SizeScale = history.current.elements
    .filter((e) => selected.has(e.id) && propertyKeysFor(e.type).includes('fontSize'))
    .every((e) => e.type === 'code')
    ? 'code'
    : 'text';
  history.mutate((draft) => {
    for (const element of draft.elements) {
      if (!selected.has(element.id) || !propertyKeysFor(element.type).includes(key)) continue;
      // The element's own types name each key; a generic setter writes through
      // a record view of the same object.
      const styled = element as unknown as Record<string, PropertyValue | undefined>;
      // A line and an arrow turn into each other through the kind picker,
      // points kept.
      if (key === 'arrowType' && (element.type === 'line' || element.type === 'arrow')) {
        const kind = value ?? 'straight';
        const record = element as unknown as Record<string, unknown>;
        if (element.type === 'arrow' && kind === 'line') {
          const curved = record.arrowType === 'arc';
          record.type = 'line';
          // A line has no ends that attach, no heads and no label: nothing of
          // them is left hidden in the file (undo brings them back).
          for (const gone of ['arrowType', 'startBinding', 'endBinding', 'startAnchor', 'endAnchor', 'startMode', 'endMode', 'startRow', 'endRow', 'startArrowhead', 'endArrowhead', 'fixedSegments', 'label', 'labelPosition', 'labelDirection', 'fontSize']) delete record[gone];
          if (curved) record.edges = 'round';
          continue;
        }
        if (element.type === 'line') {
          if (kind === 'line') continue;
          record.type = 'arrow';
          for (const gone of ['edges', 'closed', 'fill']) delete record[gone];
        }
      }
      // Switching kinds:
      // only the ends are kept, where they are drawn, and each attached end
      // is attached again there by the new kind's rule. Becoming an elbow, the
      // arrow loses its turn and `reroute` routes it; an elbow end is never
      // pinned inside (`docs/file-format.md`). Fixed segments belong to one
      // route, and go with it.
      const switching = key === 'arrowType' && element.type === 'arrow' && 'points' in element && (value === 'elbow') !== (styled.arrowType === 'elbow');
      if (switching) {
        const toElbow = value === 'elbow';
        const drawn = drawnPoints(element);
        const ends = [
          { x: drawn[0], y: drawn[1] },
          { x: drawn[drawn.length - 2], y: drawn[drawn.length - 1] },
        ];
        const record = element as unknown as Record<string, unknown>;
        if (toElbow) {
          delete record.angle;
          delete record.startMode;
          delete record.endMode;
        }
        // Without its turn, the ends are written where they were drawn.
        const turned = !toElbow && angleOfElement(element) !== 0;
        if (!turned) element.points = ends.flatMap((p) => [tidy(p.x - element.x), tidy(p.y - element.y)]);
        else {
          const points = element.points as number[];
          element.points = [points[0], points[1], points[points.length - 2], points[points.length - 1]];
        }
        delete record.fixedSegments;
        (['start', 'end'] as const).forEach((side, i) => {
          const id = record[`${side}Binding`];
          const shape = draft.elements.find((e) => e.id === id);
          if (!shape) return;
          const inside = !toElbow && record[`${side}Mode`] === 'inside';
          record[`${side}Anchor`] = anchorFor(shape, ends[i], BINDING_REACH_MIN, inside, toElbow, ends[1 - i]);
        });
      }
      // A size in the element's own scale; its own default is written as nothing.
      const scaled = value !== null && key === 'fontSize' ? fontSizeFor(element.type, value, from) : value;
      const own = scaled !== null && scaled === defaultFor(key, element.type) ? null : scaled;
      if (own === null) {
        if (key in styled) delete styled[key];
      } else if (styled[key] !== own) {
        styled[key] = own;
      }
      adjust?.(element);
    }
  });
}

/**
 * What a picker shows as chosen for `key`: the value every applicable element
 * has in effect, its own or its default (of its own kind: a code block's size
 * is 13), so the default shows as chosen; `mixed` where they differ, or
 * `unavailable` when nothing selected takes the key.
 */
export function shownProperty(
  scene: SceneData,
  ids: ElementId[],
  key: PropertyKey,
): PropertyValue | null | 'mixed' | 'unavailable' {
  const selected = new Set(ids);
  const values = scene.elements
    .filter((e) => selected.has(e.id) && propertyKeysFor(e.type).includes(key))
    .map((e) =>
      key === 'arrowType' && e.type === 'line'
        ? 'line'
        : ((e as unknown as Record<string, PropertyValue | undefined>)[key] ?? shownDefault(key, e.type) ?? null),
    );
  if (values.length === 0) return 'unavailable';
  return values.every((value) => value === values[0]) ? values[0] : 'mixed';
}

export { PROPERTY_DEFAULTS } from './style-defaults';

/**
 * Apply a control's choice: the default clears the key, so an element the user
 * takes back to the default carries nothing, and a file stays as small as what
 * was actually chosen. One undo step.
 */
export function setProperty(
  history: History,
  ids: ElementId[],
  key: PropertyKey,
  value: PropertyValue,
  adjust?: (element: SceneElement) => void,
): void {
  applyProperty(history, ids, key, value, adjust);
}

/**
 * What an absent key shows as on an element of `type`: its default, and for
 * `align`, which is always written and so has none, where the drawing puts it.
 */
function shownDefault(key: PropertyKey, type: string): PropertyValue | undefined {
  if (key === 'align') return defaultAlign(type);
  return defaultFor(key, type);
}

/**
 * What an absent key means on an element of `type`: a code block's size is
 * 13, and a frame's label sits at the top.
 */
export function defaultFor(key: PropertyKey, type: string): PropertyValue | undefined {
  if (key === 'fontSize' && type === 'code') return CODE_FONT_SIZE;
  if (key === 'verticalAlign') return defaultVerticalAlign(type);
  return PROPERTY_DEFAULTS[key];
}

export { CODE_FONT_SIZE } from './style-defaults';

/** The sizes text and labels take, and the sizes code takes, small to extra large. */
const TEXT_SIZES = [16, 20, 28, 36];
const CODE_SIZES = [11, 13, 16, 20];

/** Which sizes a value was chosen from: the code sizes or the text sizes. */
export type SizeScale = 'code' | 'text';

/** The scale an element's sizes are on. */
export function scaleOf(type: string): SizeScale {
  return type === 'code' ? 'code' : 'text';
}

/**
 * A font size chosen on scale `from`, for an element of `type`: the same step
 * (small, medium, large, extra large) on the element's own scale, so a size
 * never crosses between text and code out of range or at the wrong step.
 */
export function fontSizeFor(type: string, value: PropertyValue, from: SizeScale = scaleOf(type)): PropertyValue {
  if (typeof value !== 'number') return value;
  const own = scaleOf(type) === 'code' ? CODE_SIZES : TEXT_SIZES;
  if (from === scaleOf(type)) return value;
  const step = (from === 'code' ? CODE_SIZES : TEXT_SIZES).indexOf(value);
  return step >= 0 ? own[step] : value;
}
