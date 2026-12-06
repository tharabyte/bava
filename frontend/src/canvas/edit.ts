/**
 * Editing operations over a scene: bounds, grouping, clipboard.
 *
 * Grouping does not move anything. A group is a labelled element that knows
 * its children and covers them; its children keep their own coordinates, so
 * ungrouping is removal of the wrapper rather than an inverse transform.
 */
import type { ElementId, GroupElement, Scene, SceneData, SceneElement } from './scene';
import { isKnown } from './scene';
import { carriedWith } from './containment';
import type { Box } from './selection';
import { angleOfElement, centreOf, normalise, rotatePoint, rotatedBounds } from './rotate';
import { iconBounds } from './icons/icon-look';
import { remapReferences } from './references';
import { tidy } from './resize';

/** How far a pasted copy lands from its original, so it is visibly a copy. */
export const PASTE_OFFSET = 16;

export function boundsOf(elements: SceneElement[]): Box {
  if (elements.length === 0) return { x: 0, y: 0, w: 0, h: 0 };

  const left = Math.min(...elements.map((e) => e.x));
  const top = Math.min(...elements.map((e) => e.y));
  const right = Math.max(...elements.map((e) => e.x + e.w));
  const bottom = Math.max(...elements.map((e) => e.y + e.h));

  return { x: left, y: top, w: right - left, h: bottom - top };
}

/** The box around elements as they are drawn, rotation and an icon's label included. */
export function drawnBoundsOf(elements: SceneElement[]): Box {
  return boundsOf(elements.map((e) => ({ ...e, ...drawnBox(e), angle: 0 }) as SceneElement));
}

/** One element's box as drawn: an icon's label turns with it, about its square's centre. */
function drawnBox(element: SceneElement): Box {
  if (element.type !== 'icon') return rotatedBounds(element);
  const box = iconBounds(element);
  const angle = angleOfElement(element);
  if (angle === 0) return box;
  const centre = centreOf(element);
  const corners = [
    { x: box.x, y: box.y },
    { x: box.x + box.w, y: box.y },
    { x: box.x + box.w, y: box.y + box.h },
    { x: box.x, y: box.y + box.h },
  ].map((corner) => rotatePoint(corner, centre, angle));
  const xs = corners.map((c) => c.x);
  const ys = corners.map((c) => c.y);
  const x = Math.min(...xs);
  const y = Math.min(...ys);
  return { x, y, w: Math.max(...xs) - x, h: Math.max(...ys) - y };
}

/** Wrap two or more elements in a group. Returns undefined for fewer. */
export function group(scene: Scene, ids: ElementId[]): GroupElement | undefined {
  const children = ids.map((id) => scene.get(id)).filter((e): e is SceneElement => Boolean(e));
  if (children.length < 2) return undefined;

  const box = boundsOf(children);
  return scene.add({
    type: 'group',
    ...box,
    children: children.map((c) => c.id),
  }) as GroupElement;
}

/**
 * Remove a group, leaving its children in place.
 *
 * The children were never moved, so there is nothing to undo, which is why
 * grouping is defined not to move them.
 */
export function ungroup(scene: Scene, id: ElementId): void {
  const element = scene.get(id);
  if (element?.type !== 'group') return;
  scene.remove(id);
}

/** Copy elements into the scene, offset so the copy is visible. */
export function paste(
  scene: Scene,
  elements: SceneElement[],
  offset: { dx: number; dy: number } = { dx: PASTE_OFFSET, dy: PASTE_OFFSET },
): SceneElement[] {
  const copies = new Map<ElementId, SceneElement>();
  const pasted = elements.map((element) => {
    const copy = { ...element, x: element.x + offset.dx, y: element.y + offset.dy };
    // add() assigns a fresh id and z; the ones carried over are ignored.
    const added = scene.add(copy);
    copies.set(element.id, added);
    return added;
  });
  pointAtCopies(scene, pasted, copies);
  return refreshed(scene, pasted);
}

/**
 * Point a copy's references at the other copies rather than the originals.
 *
 * A copied arrow attaches to the copied shapes, a copied child joins the
 * copied frame, and a copied group holds the copied children. A reference to
 * something that was *not* copied is kept, since that element is still there
 * and the copy sits on it. The rewriting itself is `references.ts`, shared
 * with the insert path.
 */
function pointAtCopies(scene: Scene, copies: SceneElement[], byOriginal: Map<ElementId, SceneElement>): void {
  const renamed = new Map([...byOriginal].map(([original, copy]) => [original, copy.id]));
  const remapped = remapReferences(copies, renamed);
  for (let i = 0; i < copies.length; i += 1) {
    const loose = letGoOfOriginals(remapped[i], renamed, scene);
    if (loose === copies[i]) continue;
    // Replaced whole: `update` merges, and cannot take a key away.
    scene.replace(copies[i].id, loose);
  }
}

/**
 * A copied group lets go of members not copied with it. A copied arrow lets
 * go of any shape that was not copied with it (binding,
 * anchor and mode): kept, re-aiming would pull the copy
 * back onto the original's shapes. A target already gone stays named, so the
 * copy is detached as its original is.
 */
function letGoOfOriginals(element: SceneElement, renamed: Map<ElementId, ElementId>, scene: Scene): SceneElement {
  const copied = new Set(renamed.values());
  // A copied group holds only what was copied with it: a member left behind
  // (one of a type this version does not know) stays in its own group alone.
  if (element.type === 'group') {
    const children = element.children.filter((child) => copied.has(child));
    return children.length === element.children.length ? element : { ...element, children };
  }
  if (element.type !== 'arrow') return element;
  const loose = { ...element } as SceneElement & Record<string, unknown>;
  let changed = false;
  for (const [key, anchor, mode, row] of [
    ['startBinding', 'startAnchor', 'startMode', 'startRow'],
    ['endBinding', 'endAnchor', 'endMode', 'endRow'],
  ] as const) {
    const target = loose[key] as string | undefined;
    if (target === undefined || copied.has(target) || !scene.get(target)) continue;
    delete loose[key];
    delete loose[anchor];
    delete loose[mode];
    delete loose[row];
    changed = true;
  }
  return changed ? loose : element;
}

/** The scene's current version of each element, after an update replaced it. */
function refreshed(scene: Scene, elements: SceneElement[]): SceneElement[] {
  return elements.map((element) => scene.get(element.id) ?? element);
}

/**
 * The elements plus, for every group among them, its children (and theirs):
 * what a geometric edit of a group has to touch, since children keep their
 * own coordinates.
 */
export function withDescendants(scene: Scene, elements: SceneElement[]): SceneElement[] {
  const seen = new Map<ElementId, SceneElement>();
  // An element of a type this version does not know never comes along.
  const visit = (element: SceneElement | undefined) => {
    if (!element || !isKnown(element) || seen.has(element.id)) return;
    seen.set(element.id, element);
    if (element.type === 'group') element.children.forEach((id) => visit(scene.get(id)));
  };
  elements.forEach(visit);
  return [...seen.values()];
}

/**
 * The elements, their groups' children and their frames' contents, all the
 * way down: what goes wherever a frame or group goes. Every command that moves,
 * mirrors, copies or restacks uses this, so a frame never leaves what it holds
 * behind. `carriedWith` in `containment.ts` is the same walk over scene data.
 */
export function withContents(scene: Scene, elements: SceneElement[]): SceneElement[] {
  const all = scene.data().elements;
  const seen = new Map<ElementId, SceneElement>();
  // A queue, not one pass: a group in a frame in a group, as deep as it goes.
  // The map de-duplicates, so a frame that somehow records itself cannot loop.
  const queue = [...elements];
  while (queue.length > 0) {
    const element = queue.shift()!;
    // An element of a type this version does not know never comes along.
    if (!isKnown(element) || seen.has(element.id)) continue;
    seen.set(element.id, element);
    if (element.type === 'group') {
      for (const id of element.children) {
        const child = scene.get(id);
        if (child) queue.push(child);
      }
    }
    if (element.type === 'frame') queue.push(...all.filter((e) => (e as { frame?: string }).frame === element.id));
  }
  return [...seen.values()];
}

/**
 * Copy elements beside themselves. A group's children are copied with it and
 * the copy's children point at the copies. Returns the copies of the elements
 * asked for, not of their descendants.
 */
export function duplicate(
  scene: Scene,
  elements: SceneElement[],
  options: { dx?: number; dy?: number; name?: (original: ElementId) => ElementId } = {},
): SceneElement[] {
  const { dx = PASTE_OFFSET, dy = PASTE_OFFSET, name } = options;
  const all = withContents(scene, elements).sort((a, b) => a.z - b.z);
  const copies = new Map<ElementId, SceneElement>();
  // Non-groups first, so every group's children have their new ids.
  const ordered = [...all.filter((e) => e.type !== 'group'), ...all.filter((e) => e.type === 'group')];
  for (const element of ordered) {
    const moved = { ...element, x: tidy(element.x + dx), y: tidy(element.y + dy) };
    copies.set(element.id, scene.add(moved, name?.(element.id)));
  }
  // The copies refer to each other, never back to what they were copied from.
  pointAtCopies(scene, [...copies.values()], copies);
  return refreshed(
    scene,
    elements.map((e) => copies.get(e.id)).filter((e): e is SceneElement => Boolean(e)),
  );
}

/**
 * Mirror elements across the bounds of `selection`, in place. The axis is
 * where the elements are drawn, so a rotated one mirrors about what is on
 * screen, and its lean mirrors with it.
 */
export function flip(scene: Scene, selection: SceneElement[], axis: 'horizontal' | 'vertical'): void {
  // A selection of attached arrows only swaps their heads: mirroring would
  // only pull them off their shapes.
  const attachedArrows =
    selection.length > 0 &&
    selection.every((e) => {
      const bound = e as { startBinding?: string; endBinding?: string };
      return e.type === 'arrow' && (bound.startBinding !== undefined || bound.endBinding !== undefined);
    });
  if (attachedArrows) {
    for (const element of selection) {
      const heads = element as { startArrowhead?: string; endArrowhead?: string };
      // Absent means none at the start and an arrow at the end.
      const start = heads.endArrowhead ?? 'arrow';
      const end = heads.startArrowhead ?? 'none';
      // A default is written as nothing, as the toolbar writes it.
      const swapped = { ...element, startArrowhead: start, endArrowhead: end } as SceneElement & Record<string, unknown>;
      if (start === 'none') delete swapped.startArrowhead;
      if (end === 'arrow') delete swapped.endArrowhead;
      scene.replace(element.id, swapped);
    }
    return;
  }
  // About the elements as turned, an icon's label left out: words under it are not mirrored.
  const bounds = boundsOf(selection.map((e) => ({ ...e, ...rotatedBounds(e), angle: 0 }) as SceneElement));
  for (const element of withContents(scene, selection)) {
    // A mirrored element leans the other way; which axis it was mirrored
    // across is already carried by the box.
    const angle = angleOfElement(element);
    const turned: Partial<SceneElement> = angle === 0 ? {} : ({ angle: normalise(360 - angle) } as Partial<SceneElement>);
    if (axis === 'horizontal') {
      const x = 2 * bounds.x + bounds.w - element.x - element.w;
      const points = 'points' in element ? element.points.map((v, i) => (i % 2 === 0 ? element.w - v : v)) : undefined;
      scene.update(element.id, { ...turned, x, ...(points ? { points } : {}) } as Partial<SceneElement>);
    } else {
      const y = 2 * bounds.y + bounds.h - element.y - element.h;
      const points = 'points' in element ? element.points.map((v, i) => (i % 2 === 1 ? element.h - v : v)) : undefined;
      scene.update(element.id, { ...turned, y, ...(points ? { points } : {}) } as Partial<SceneElement>);
    }
  }
}

/**
 * Move each selected element one step up (or down) the paint order, past its
 * nearest unselected neighbour. A run of selected elements moves together and
 * keeps its order. Returns the new order.
 */
export function stepOrder(ordered: SceneElement[], selected: Set<ElementId>, direction: 1 | -1): SceneElement[] {
  const list = [...ordered];
  const indices = list.map((_, i) => i);
  if (direction === 1) indices.reverse();
  for (const i of indices) {
    const j = i + direction;
    if (!selected.has(list[i].id) || j < 0 || j >= list.length || selected.has(list[j].id)) continue;
    [list[i], list[j]] = [list[j], list[i]];
  }
  return list;
}

/**
 * The selected units: selected elements that are not inside another selected
 * element's group. Select All picks a group and its children together; each
 * must still act once.
 */
export function topLevel(scene: Scene, elements: SceneElement[]): SceneElement[] {
  const selected = new Set(elements.map((e) => e.id));
  const parentOf = new Map<ElementId, ElementId>();
  for (const element of scene.ordered()) {
    if (element.type === 'group') element.children.forEach((child) => parentOf.set(child, element.id));
  }
  const hasSelectedAncestor = (id: ElementId): boolean => {
    let parent = parentOf.get(id);
    while (parent) {
      if (selected.has(parent)) return true;
      parent = parentOf.get(parent);
    }
    return false;
  };
  return elements.filter((e) => !hasSelectedAncestor(e.id));
}

/**
 * Paint order after stepping the selection one place, as the full element
 * list. Groups draw nothing, so they are never the neighbour stepped past; a
 * selected group moves as its children. Each group is placed just above its
 * last child, so clicking its area still finds the group first.
 */
export function steppedOrder(scene: Scene, selectedIds: ElementId[], direction: 1 | -1): SceneElement[] {
  const all = scene.ordered();
  const byId = new Map(all.map((e) => [e.id, e]));
  const selected = new Set(
    withContents(scene, selectedIds.map((id) => byId.get(id)).filter((e): e is SceneElement => Boolean(e)))
      .filter((e) => e.type !== 'group')
      .map((e) => e.id),
  );
  const visible = stepOrder(all.filter((e) => e.type !== 'group'), selected, direction);

  const groups = all.filter((e): e is Extract<SceneElement, { type: 'group' }> => e.type === 'group');
  const placed = new Set<ElementId>();
  const result: SceneElement[] = [];
  const allPlaced = (group: Extract<SceneElement, { type: 'group' }>): boolean =>
    group.children.every((child) => placed.has(child) || !byId.has(child));
  const placeReadyGroups = () => {
    let added = true;
    while (added) {
      added = false;
      for (const group of groups) {
        if (!placed.has(group.id) && allPlaced(group)) {
          placed.add(group.id);
          result.push(group);
          added = true;
        }
      }
    }
  };
  for (const element of visible) {
    placed.add(element.id);
    result.push(element);
    placeReadyGroups();
  }
  placeReadyGroups();
  return result;
}

/**
 * What arrow keys move of `ids`: an attached arrow whose shape is not moving
 * with it stays where it is, rather than being pulled off its shape.
 */
export function nudged(scene: SceneData, ids: ElementId[]): ElementId[] {
  // What really moves: frames with their contents, groups with their children.
  const moving = new Set(carriedWith(scene, ids).map((e) => e.id));
  return ids.filter((id) => {
    const element = scene.elements.find((e) => e.id === id);
    if (element?.type !== 'arrow') return true;
    const { startBinding, endBinding } = element as { startBinding?: ElementId; endBinding?: ElementId };
    return (startBinding === undefined || moving.has(startBinding)) && (endBinding === undefined || moving.has(endBinding));
  });
}

