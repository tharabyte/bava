/**
 * A D2 layout, converted into ordinary canvas elements.
 *
 * D2 lays the diagram out once and bava takes the geometry; from then on the
 * shapes *are* the diagram, and the source is not kept. Nothing marks an
 * element as generated, because
 * from the moment it lands it is not: it moves, restyles, connects and
 * deletes like anything drawn by hand.
 *
 * Pure: geometry in, elements out. No IPC, no Konva, no history, so the
 * mapping is testable against a fixture taken from the real pipeline.
 */
import { canvasShapeFor } from './shapes';
import { PROPERTY_OPTIONS } from '../property-options';
import { tableLayout } from '../table-layout';
import { tableRows } from '../table-rows';
import type {
  LayoutConnection as WireConnection,
  LayoutShape as WireShape,
} from '../../../bindings/github.com/tharabyte/bava/internal/render/models';
import type { ElementId, SceneElement } from '../scene';
import { d2IconName } from '../icons/d2-names';
import { t } from '../../i18n/t';

/**
 * The layout, as the converter needs it.
 *
 * The wire types are the generated ones: one definition of the contract, and
 * the ipc layer owns it. Wails types the lists as nullable, which the client
 * normalises away before anything here sees them, so these are the same types
 * with the lists present.
 */
export type LayoutShape = WireShape;
export type LayoutConnection = WireConnection;
export type Layout = { shapes: LayoutShape[]; connections: LayoutConnection[] };

export type ConvertOptions = {
  /** Where the diagram's centre should land, in scene coordinates. */
  at: { x: number; y: number };
  /** Called on each shape as it arrives, before its arrows: a shape grown to its label. */
  fit?: (element: SceneElement) => void;
  /**
   * The icon a D2 `icon:` names among bava's own, as an element stores it, or
   * null when there is none; never an address. Without it, icons are left out.
   */
  resolveIcon?: (value: string) => string | null;
  /** A text's size as the canvas draws it; without it, D2's box is kept. */
  measureText?: (element: SceneElement, text: string) => { width: number; height: number };
};

/** bava's text sizes, smallest first: a top heading takes the largest, the next the one below. */
const TEXT_STEPS = PROPERTY_OPTIONS.fontSize.options.map((option) => option.value as number);
const HEADING_SIZES: Record<number, number> = { 1: TEXT_STEPS[TEXT_STEPS.length - 1], 2: TEXT_STEPS[TEXT_STEPS.length - 2] };

/**
 * A D2 text shape's words, as plain text: a markdown label loses its marks
 * (headings, emphasis, code, links, list bullets), since the canvas draws
 * text as written. A label that is one heading takes that heading's size.
 */
export function plainText(label: string): { text: string; fontSize?: number } {
  // A code fence's own lines go; the code between them stays, as written.
  const lines = label
    .replace(/\r\n?/g, '\n')
    .split('\n')
    .filter((line) => !/^\s*(```|~~~)/.test(line));
  const heading = lines.filter((line) => line.trim() !== '').length === 1 ? /^\s*(#{1,6})\s/.exec(lines.find((line) => line.trim() !== '')!) : null;
  const words = lines.map((line) =>
    line
      .replace(/^\s*#{1,6}\s+/, '')
      .replace(/^\s*>\s?/, '')
      .replace(/^(\s*)[-*+]\s+/, '$1• ')
      .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
      .replace(/`([^`]*)`/g, '$1')
      .replace(/(\*\*|__)(.+?)\1/g, '$2')
      .replace(/(^|[^\w*])\*(?!\s)([^*]+?)\*(?!\w)/g, '$1$2')
      .replace(/(^|\W)_(?!\s)([^_]+?)_(?!\w)/g, '$1$2')
      .replace(/~~(.+?)~~/g, '$1')
      .trimEnd(),
  );
  const text = words.join('\n').replace(/^\n+|\n+$/g, '');
  const fontSize = heading ? HEADING_SIZES[heading[1].length] : undefined;
  return fontSize ? { text, fontSize } : { text };
}

/** A container's icon: in its top-left corner, this size, this far in. */
export const ICON_IN_FRAME = 24;
export const ICON_IN_FRAME_INSET = 8;

/**
 * The names of the D2 icons none of bava's sets holds, once each, as the
 * dialog lists them; a picture carried as data, briefly. A table or class
 * takes no icon, so its icon is not looked for.
 */
export function iconsNotFound(layout: Layout, resolveIcon: (value: string) => string | null): string[] {
  const missing = layout.shapes
    .filter((shape) => shape.icon && !tableKind(shape.type) && !resolveIcon(shape.icon))
    .map((shape) => d2IconName(shape.icon!) || t('d2Diagram.embeddedIcon'));
  return [...new Set(missing)];
}

type Box = { x: number; y: number; w: number; h: number };
type Point = { x: number; y: number };

/**
 * Where a route's end meets an icon's square: D2 ends it at the box it drew
 * round the shape, which the icon sits inside. Along the end's last segment
 * where that reaches the square, otherwise the nearest point of its edge.
 */
function meetSquare(end: Point, before: Point, box: Box): Point {
  const dx = end.x - before.x;
  const dy = end.y - before.y;
  let enter = 0;
  let leave = Number.POSITIVE_INFINITY;
  for (const [origin, delta, low, high] of [
    [before.x, dx, box.x, box.x + box.w],
    [before.y, dy, box.y, box.y + box.h],
  ] as const) {
    if (delta === 0) {
      if (origin < low || origin > high) leave = -1;
      continue;
    }
    const a = (low - origin) / delta;
    const b = (high - origin) / delta;
    enter = Math.max(enter, Math.min(a, b));
    leave = Math.min(leave, Math.max(a, b));
  }
  if (enter <= leave && leave >= 0) return { x: before.x + dx * enter, y: before.y + dy * enter };
  const x = Math.min(Math.max(end.x, box.x), box.x + box.w);
  const y = Math.min(Math.max(end.y, box.y), box.y + box.h);
  // Inside the square: out to its nearest edge.
  if (x > box.x && x < box.x + box.w && y > box.y && y < box.y + box.h) {
    const sides = [x - box.x, box.x + box.w - x, y - box.y, box.y + box.h - y];
    const nearest = sides.indexOf(Math.min(...sides));
    return [{ x: box.x, y }, { x: box.x + box.w, y }, { x, y: box.y }, { x, y: box.y + box.h }][nearest];
  }
  return { x, y };
}

/**
 * Every arrowhead D2 v0.10.1 can produce, as bava's file format spells it.
 *
 * Taken from `d2target`'s own constants, not from memory: a name that does not
 * match is not an error anywhere, the head simply becomes the default. The
 * test beside this holds the list to the pinned version, so a bump fails
 * loudly rather than quietly dropping a head.
 *
 * Filled and unfilled are different drawings and stay different. The
 * crow's-foot heads have no bava drawing yet: "one" is a bar across the line
 * and "many" keeps the arrow, which is what those notations mean.
 */
export const D2_ARROWHEADS: Record<string, string> = {
  none: 'none',
  arrow: 'arrow',
  triangle: 'triangle',
  'unfilled-triangle': 'triangle-outline',
  diamond: 'diamond-outline',
  'filled-diamond': 'diamond',
  circle: 'circle-outline',
  'filled-circle': 'circle',
  cross: 'bar',
  box: 'diamond-outline',
  'filled-box': 'diamond',
  line: 'bar',
  'cf-one': 'bar',
  'cf-many': 'arrow',
  'cf-one-required': 'bar',
  'cf-many-required': 'arrow',
};

/** The bava head for a D2 one, or `fallback` for a name this build predates. */
export function arrowheadFor(name: string | undefined, fallback: string): string {
  return name === undefined ? fallback : (D2_ARROWHEADS[name] ?? fallback);
}

/**
 * How many connections name an endpoint that is not a shape.
 *
 * D2 features bava cannot place yet do this: a sequence diagram's lifelines
 * end at ids that never appear among the shapes. The caller says so rather
 * than the user finding stray half-attached lines in their canvas.
 */
export function unplaceable(layout: Layout): number {
  const shapes = new Set(layout.shapes.map((shape) => shape.id));
  return layout.connections.filter((connection) => !shapes.has(connection.src) || !shapes.has(connection.dst)).length;
}

/** A shape that holds others becomes a frame, which owns what it holds. */
function isContainer(shape: LayoutShape, layout: Layout): boolean {
  return layout.shapes.some((other) => other.parent === shape.id);
}

/**
 * The layout as elements, centred on `at`.
 *
 * Ids are bava's own: D2's are absolute paths into a source that is about to
 * be thrown away, and an element id has to be unique in the file rather than
 * in one diagram. Bindings and frame membership are rewritten to the new ids
 * as they are built.
 */
export function toElements(layout: Layout, options: ConvertOptions): SceneElement[] {
  if (layout.shapes.length === 0 && layout.connections.length === 0) return [];

  const offset = centringOffset(layout, options.at);
  const ids = new Map<string, ElementId>();
  let next = 0;
  const idFor = (d2Id: string): ElementId => {
    const existing = ids.get(d2Id);
    if (existing) return existing;
    next += 1;
    const id = `d${next}-${Math.random().toString(36).slice(2, 8)}`;
    ids.set(d2Id, id);
    return id;
  };

  // Containers first, so they paint behind what they hold.
  const ordered = [...layout.shapes].sort((a, b) => Number(isContainer(b, layout)) - Number(isContainer(a, layout)));
  let z = 0;
  const elements: SceneElement[] = ordered.flatMap((shape): SceneElement[] => {
    z += 1;
    const container = isContainer(shape, layout);
    const kind = tableKind(shape.type);
    const inFrame = shape.parent ? { frame: idFor(shape.parent) } : {};
    if (kind && !container) {
      // A table or class: its name and rows, as tall as its rows are drawn here.
      const element = { id: idFor(shape.id), type: kind, name: shape.label ?? '', rows: shape.rows ?? '', x: shape.x + offset.x, y: shape.y + offset.y, w: shape.w, z };
      return [{ ...element, h: tableLayout(element).height, ...inFrame } as SceneElement];
    }
    if (shape.type === 'text' && !container) {
      // Words, not a box: measured as drawn, centred where D2 put its box.
      const { text, fontSize } = shape.markdown ? plainText(shape.label ?? '') : { text: shape.label ?? '', fontSize: undefined };
      const element = { id: idFor(shape.id), type: 'text', text, ...(fontSize ? { fontSize } : {}), z, ...inFrame } as SceneElement & { text: string };
      const size = options.measureText ? options.measureText(element, text) : { width: shape.w, height: shape.h };
      Object.assign(element, {
        x: shape.x + offset.x + (shape.w - size.width) / 2,
        y: shape.y + offset.y + (shape.h - size.height) / 2,
        w: size.width,
        h: size.height,
        measuredWidth: size.width,
        measuredHeight: size.height,
      });
      return [element];
    }
    const icon = shape.icon && options.resolveIcon ? options.resolveIcon(shape.icon) : null;
    if (icon && !container) {
      // A shape with an icon is that icon, its label under it, centred where D2 put the box.
      const side = Math.min(shape.w, shape.h);
      return [
        {
          id: idFor(shape.id),
          type: 'icon',
          icon,
          x: shape.x + offset.x + (shape.w - side) / 2,
          y: shape.y + offset.y + (shape.h - side) / 2,
          w: side,
          h: side,
          z,
          ...(shape.label ? { label: shape.label } : {}),
          ...inFrame,
        } as SceneElement,
      ];
    }
    const element = {
      id: idFor(shape.id),
      type: container ? 'frame' : canvasShapeFor(shape.type),
      x: shape.x + offset.x,
      y: shape.y + offset.y,
      w: shape.w,
      h: shape.h,
      z,
      ...(shape.label ? { label: shape.label } : {}),
      ...inFrame,
    } as SceneElement;
    if (!icon) return [element];
    // A container keeps its box, for what it holds; its icon sits in the
    // corner its label leaves free, unlabelled.
    z += 1;
    const corner = {
      id: idFor(`${shape.id}\u0000icon`),
      type: 'icon',
      icon,
      x: element.x + element.w - ICON_IN_FRAME_INSET - ICON_IN_FRAME,
      y: element.y + ICON_IN_FRAME_INSET,
      w: ICON_IN_FRAME,
      h: ICON_IN_FRAME,
      z,
      frame: element.id,
    } as SceneElement;
    return [element, corner];
  });
  for (const element of elements) if (element.type !== 'frame' && element.type !== 'text' && element.type !== 'table' && element.type !== 'class') options.fit?.(element);
  // The boxes of shapes that became icons or words, by D2 id, for their arrows' ends.
  const drawnBoxes = new Map<string, Box>();
  for (const shape of layout.shapes) {
    const element = elements.find((e) => e.id === ids.get(shape.id));
    if (element?.type === 'icon' || element?.type === 'text') drawnBoxes.set(shape.id, { x: element.x, y: element.y, w: element.w, h: element.h });
  }
  const byId = new Map(layout.shapes.map((shape) => [shape.id, shape]));

  const shapeIds = new Set(layout.shapes.map((shape) => shape.id));
  for (const connection of layout.connections) {
    // Both ends have to be shapes. An arrow attached at one end only, running
    // off to a lifeline that was never placed, is not something the user drew
    // and not something they can explain.
    if (!shapeIds.has(connection.src) || !shapeIds.has(connection.dst)) continue;
    z += 1;
    // Wails types the route as nullable; a connection without one is not one
    // this canvas can draw.
    const points = (connection.route ?? []).map((point) => ({ x: point.x + offset.x, y: point.y + offset.y }));
    if (points.length < 2) continue;
    // An end at a shape that became its icon or its words meets them, not the box D2 drew round them.
    const startBox = drawnBoxes.get(connection.src);
    const endBox = drawnBoxes.get(connection.dst);
    if (startBox) points[0] = meetSquare(points[0], points[1], startBox);
    if (endBox) points[points.length - 1] = meetSquare(points[points.length - 1], points[points.length - 2], endBox);
    const xs = points.map((p) => p.x);
    const ys = points.map((p) => p.y);
    const x = Math.min(...xs);
    const y = Math.min(...ys);
    elements.push({
      id: idFor(connection.id),
      type: 'arrow',
      x,
      y,
      w: Math.max(...xs) - x,
      h: Math.max(...ys) - y,
      z,
      points: points.flatMap((point) => [point.x - x, point.y - y]),
      startArrowhead: arrowheadFor(connection.srcArrow, 'none'),
      endArrowhead: arrowheadFor(connection.dstArrow, 'arrow'),
      // Attached from the start, so the first move of a box takes its arrows
      // with it. This is what makes a generated diagram survive being edited.
      startBinding: idFor(connection.src),
      endBinding: idFor(connection.dst),
      ...rowAttached('startRow', byId.get(connection.src), connection.srcColumn),
      ...rowAttached('endRow', byId.get(connection.dst), connection.dstColumn),
      ...(connection.label ? { label: connection.label } : {}),
    } as SceneElement);
  }

  return elements;
}

/** bava's element for a D2 shape that is a table or a class; null for any other. */
function tableKind(type: string): 'table' | 'class' | null {
  return type === 'sql_table' ? 'table' : type === 'class' ? 'class' : null;
}

/** The row a link joins on a SQL table, by the column D2 says it joins; nothing for a whole shape. */
function rowAttached(key: 'startRow' | 'endRow', shape: LayoutShape | undefined, column: number | null | undefined): Record<string, string> {
  if (!shape || shape.type !== 'sql_table' || column === null || column === undefined) return {};
  const row = tableRows(shape.rows ?? '')[column];
  return row ? { [key]: row.name } : {};
}

/** How far to move the diagram so its centre lands on `at`. */
function centringOffset(layout: Layout, at: { x: number; y: number }): { x: number; y: number } {
  const xs: number[] = [];
  const ys: number[] = [];
  for (const shape of layout.shapes) {
    xs.push(shape.x, shape.x + shape.w);
    ys.push(shape.y, shape.y + shape.h);
  }
  for (const connection of layout.connections) {
    for (const point of connection.route ?? []) {
      xs.push(point.x);
      ys.push(point.y);
    }
  }
  if (xs.length === 0) return { x: 0, y: 0 };
  const centre = {
    x: (Math.min(...xs) + Math.max(...xs)) / 2,
    y: (Math.min(...ys) + Math.max(...ys)) / 2,
  };
  return { x: at.x - centre.x, y: at.y - centre.y };
}
