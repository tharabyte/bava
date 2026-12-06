/**
 * The scene: what is on the canvas, and where.
 *
 * Pure data and pure functions: no Konva, no DOM. The scene is the source of
 * truth for position: every element carries its own geometry and nothing
 * computes it. That is what makes the canvas free-placement rather than a
 * layout engine with a visual skin.
 *
 * This model is deliberately close to what is persisted, but it is **not**
 * the file format. The format is specified in `docs/file-format.md`.
 */

export type ElementId = string;

type Base = {
  id: ElementId;
  /** Paint order. Higher is nearer the viewer. */
  z: number;
  x: number;
  y: number;
  w: number;
  h: number;
};

/**
 * Colours are a swatch name (`"blue"`) or a literal `#rrggbb`, resolved per
 * theme by `palette.ts`. An absent key means the theme's default; an unknown
 * value draws as the default and is kept.
 */
type Styled = { label?: string; fill?: string; stroke?: string; color?: string };

/**
 * The style properties of `docs/file-format.md`. Every one is optional, and an
 * unknown value draws as the default and is written back unchanged, so these
 * are typed loosely on purpose: the file is the contract, not this union.
 */
export type StyleProps = {
  strokeWidth?: number;
  strokeStyle?: string;
  edges?: string;
  opacity?: number;
  fontSize?: number;
  align?: string;
  verticalAlign?: string;
  locked?: boolean;
  /** Degrees, clockwise about the element's centre. */
  angle?: number;
  /** The id of the frame that owns this element, if any. */
  frame?: string;
};

/**
 * An arrow's routing, its ends, and what those ends are attached to. A binding
 * is the target's id: ids survive a move, coordinates do not. A binding whose
 * target is gone is kept and the endpoint freezes (`docs/file-format.md`).
 */
export type ArrowProps = {
  arrowType?: string;
  startArrowhead?: string;
  endArrowhead?: string;
  startBinding?: string;
  endBinding?: string;
  /**
   * Where on the attached element each end aims through, as fractions of its
   * upright box; absent is the centre (`docs/file-format.md`).
   */
  startAnchor?: [number, number];
  endAnchor?: [number, number];
  /** `along`: the label lies along the arrow, turned to stay readable. */
  labelDirection?: 'upright' | 'along';
  /** `inside`: the end is pinned at its anchor, inside the element. */
  startMode?: 'inside';
  endMode?: 'inside';
  /** The label's place along the drawn path, 0 to 1; absent is the middle. */
  labelPosition?: number;
  /** The row of a bound table or class each end attaches beside, by its name. */
  startRow?: string;
  endRow?: string;
};

/** The closed shapes: rectangle and ellipse, and the seven with outlines. */
export const SHAPE_TYPES = [
  'rect',
  'ellipse',
  'diamond',
  'cylinder',
  'hexagon',
  'parallelogram',
  'document',
  'person',
  'cloud',
] as const;

export type ShapeType = (typeof SHAPE_TYPES)[number];

export function isShapeType(type: string): type is ShapeType {
  return (SHAPE_TYPES as readonly string[]).includes(type);
}

export type ShapeElement = Base & Styled & StyleProps & { type: ShapeType };
export type RectElement = ShapeElement & { type: 'rect' };
export type EllipseElement = ShapeElement & { type: 'ellipse' };
/** `points` are relative to the element's `x` and `y`. */
/** `closed`: a loop, its last point on its first; only then does `fill` draw. */
export type LineElement = Base & StyleProps & { type: 'line'; points: number[]; stroke?: string; fill?: string; closed?: boolean };
export type ArrowElement = Base & StyleProps & ArrowProps & { type: 'arrow'; points: number[]; stroke?: string };
export type FrameElement = Base & StyleProps & { type: 'frame'; label?: string; stroke?: string; color?: string };
export type GroupElement = Base & StyleProps & { type: 'group'; label?: string; children: ElementId[] };
export type StrokeElement = Base & StyleProps & { type: 'stroke'; points: number[]; stroke?: string };

export type TextElement = Base & StyleProps & {
  type: 'text';
  text: string;
  color?: string;
  /**
   * Measured in the frontend and stored, never recomputed on open.
   * WebKitGTK and WebView2 disagree on glyph advances, so re-measuring
   * elsewhere would reflow the scene.
   */
  measuredWidth: number;
  measuredHeight: number;
};

/**
 * A block of code, highlighted in the language it names.
 *
 * Its size comes from its code (`docs/file-format.md`), so `w`/`h` and the
 * measurement are recomputed on every edit rather than dragged. An unknown
 * `language` is kept and drawn as plain text: the file said it for a reason.
 */
export type CodeElement = Base & StyleProps & {
  type: 'code';
  code: string;
  language?: string;
  measuredWidth: number;
  measuredHeight: number;
};

/**
 * A picture: an attachment of the Space, named by `file` in
 * `.bava/attachments/` (never a path, so moving the page never breaks it).
 */
export type ImageElement = Base & StyleProps & { type: 'image'; file: string };

/**
 * An icon: a bundled or custom drawing named `<set>/<name>` (never the
 * drawing itself), with an optional label under its square whose measured
 * size is stored, as a text's is. `color` is a colour or `brand`.
 */
export type IconElement = Base &
  StyleProps & {
    type: 'icon';
    icon: string;
    color?: string;
    label?: string;
    measuredWidth?: number;
    measuredHeight?: number;
  };

/**
 * A SQL table or a UML class: its name, and its rows as typed, one a line
 * (`table-rows.ts` reads them). Its height follows its rows.
 */
export type TableElement = Base & StyleProps & { type: 'table'; name: string; rows: string; fill?: string; stroke?: string; color?: string };
export type ClassElement = Base & StyleProps & { type: 'class'; name: string; rows: string; fill?: string; stroke?: string; color?: string };

export type SceneElement =
  | ShapeElement
  | ImageElement
  | IconElement
  | TableElement
  | ClassElement
  | LineElement
  | ArrowElement
  | FrameElement
  | GroupElement
  | StrokeElement
  | TextElement
  | CodeElement;

/**
 * Every element type, as a record so the compiler holds it to the union: a
 * type missing from it, or one the union does not have, fails to compile.
 */
const EVERY_TYPE: Record<SceneElement['type'], true> = {
  rect: true,
  ellipse: true,
  diamond: true,
  cylinder: true,
  hexagon: true,
  parallelogram: true,
  document: true,
  person: true,
  cloud: true,
  line: true,
  arrow: true,
  frame: true,
  group: true,
  stroke: true,
  text: true,
  code: true,
  image: true,
  icon: true,
  table: true,
  class: true,
};

/** Every element type a scene can hold, at run time. */
export const ELEMENT_TYPES = Object.keys(EVERY_TYPE) as SceneElement['type'][];

const KNOWN = new Set<string>(ELEMENT_TYPES);

/**
 * Whether this version knows the element's type. One it does not (a newer
 * bava's) is kept in the file as it was and is otherwise not there: never
 * drawn, hit, selected, erased, exported, or carried with its group or frame.
 */
export function isKnown(element: { type: string }): boolean {
  return KNOWN.has(element.type);
}

/**
 * Omit applied across a union rather than to the union as a whole.
 *
 * A plain `Omit<SceneElement, 'id' | 'z'>` collapses to the keys every member
 * shares, so it silently rejects `text`, `line`, `group` and every other
 * element with fields of its own.
 */
type DistributiveOmit<T, K extends PropertyKey> = T extends unknown ? Omit<T, K> : never;

export type NewElement = DistributiveOmit<SceneElement, 'id' | 'z'>;

/** Whether an element is locked: not selectable, not editable, still drawn. */
export function isLocked(element: { locked?: boolean }): boolean {
  return element.locked === true;
}

export type SceneData = {
  elements: SceneElement[];
};

let counter = 0;

/** Ids are unique within a session. */
function nextId(): ElementId {
  counter += 1;
  return `e${counter}`;
}

export function createScene(initial: SceneData = { elements: [] }) {
  const byId = new Map<ElementId, SceneElement>(initial.elements.map((e) => [e.id, e]));
  let nextZ = initial.elements.reduce((max, e) => Math.max(max, e.z), 0);

  function ordered(): SceneElement[] {
    return [...byId.values()].sort((a, b) => a.z - b.z);
  }

  return {
    /**
     * Add an element above everything. `requested` asks for a particular id, which a
     * drag uses to keep one per element across its previews; it is ignored if
     * the scene already holds it.
     */
    add(element: NewElement, requested?: ElementId): SceneElement {
      nextZ += 1;
      // Skip ids the scene already holds: an opened file has its own "e1".
      let id = requested !== undefined && !byId.has(requested) ? requested : nextId();
      while (byId.has(id)) id = nextId();
      const created = { ...element, id, z: nextZ } as SceneElement;
      byId.set(created.id, created);
      return created;
    },

    remove(id: ElementId): void {
      byId.delete(id);
    },

    get(id: ElementId): SceneElement | undefined {
      return byId.get(id);
    },

    /** Put `element` in place of the one with `id`, keeping its id and place in the stack. */
    replace(id: ElementId, element: SceneElement): void {
      const existing = byId.get(id);
      if (!existing) return;
      byId.set(id, { ...element, id, z: existing.z } as SceneElement);
    },

    update(id: ElementId, changes: Partial<SceneElement>): void {
      const existing = byId.get(id);
      if (!existing) return;
      byId.set(id, { ...existing, ...changes, id: existing.id } as SceneElement);
    },

    ordered,

    bringToFront(id: ElementId): void {
      const element = byId.get(id);
      if (!element) return;
      nextZ += 1;
      byId.set(id, { ...element, z: nextZ });
    },

    sendToBack(id: ElementId): void {
      const element = byId.get(id);
      if (!element) return;
      const lowest = Math.min(...[...byId.values()].map((e) => e.z));
      byId.set(id, { ...element, z: lowest - 1 });
    },

    /** Paint order, not insertion order, so the result is stable. */
    data(): SceneData {
      return { elements: ordered() };
    },

    serialise(): string {
      return JSON.stringify(this.data());
    },
  };
}

export type Scene = ReturnType<typeof createScene>;
