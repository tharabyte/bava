/**
 * The canvas's right-click menu, as a tree the component renders.
 *
 * Built from the menu spec, so every entry is a command the native menu also
 * has: same id, same label, same key, same handler. Only what works is listed.
 */
import menuSpec from '../../../internal/app/menu/spec.json';
import { currentPlatform, formatAccelerator, type MenuSpec, type Platform } from '../shell/shortcuts';
import { isSwatch, SWATCHES } from './palette';
import { controlOptions, PROPERTY_OPTIONS } from './property-options';
import { t } from '../i18n/t';
import { topmostAt } from './eraser';
import { containsPoint } from './rotate';
import { isLocked, type ElementId, type SceneData } from './scene';
import type { Point } from './viewport';
import type { ToolbarControl } from './toolbar';
import type { PropertyKey, PropertyValue, StyleKey } from './style';

export type MenuNode =
  /** `note`: words under the item, such as why it cannot be chosen now; they describe it. */
  | { kind: 'item'; id: string; label: string; keys: string; hint?: string; checked?: boolean; disabled?: boolean; note?: string }
  | { kind: 'heading'; id: string; label: string }
  | { kind: 'submenu'; id: string; label: string; items: MenuNode[] }
  | { kind: 'separator' };

export type SelectionInfo = {
  /** Selected units: an element, or a group standing for its children. */
  units: number;
  canGroup: boolean;
  canUngroup: boolean;
  /** Whether Paste has elements to paste, and Paste Styles a style. */
  canPaste: boolean;
  canPasteStyles: boolean;
  /** Whether anything in the scene is locked, for Unlock All. */
  hasLocked: boolean;
  /** Whether the selection is one frame, which the page can embed. */
  frame?: boolean;
};

type SpecEntry = { id?: string; label?: string; accelerator?: string; shortcut?: string; hint?: string; items?: SpecEntry[] };

function find(id: string): SpecEntry | undefined {
  const walk = (items: SpecEntry[] = []): SpecEntry | undefined => {
    for (const item of items) {
      if (item.id === id) return item;
      const inner = walk(item.items);
      if (inner) return inner;
    }
    return undefined;
  };
  for (const menu of (menuSpec as MenuSpec).menus) {
    const found = walk(menu.items as SpecEntry[]);
    if (found) return found;
  }
  return undefined;
}

/** Right-click a frame ▸ Embed in Document: the frame, put in the page at its caret. */
export const EMBED_IN_DOCUMENT = 'canvas.embedInDocument';

export function contextMenuFor(info: SelectionInfo, platform: Platform = currentPlatform()): MenuNode[] {
  const item = (id: string): MenuNode => {
    const entry = find(id);
    const combo = entry?.accelerator ?? entry?.shortcut;
    return {
      kind: 'item',
      id,
      label: entry?.label ?? id,
      keys: combo ? formatAccelerator(combo, platform) : (entry?.hint ?? ''),
    };
  };
  const submenu = (id: string, children: string[]): MenuNode => ({
    kind: 'submenu',
    id,
    label: find(id)?.label ?? id,
    items: children.map(item),
  });
  const separator: MenuNode = { kind: 'separator' };

  const paste = info.canPaste ? [item('edit.paste')] : [];
  const unlockAll = info.hasLocked ? [item('canvas.unlockAll')] : [];
  if (info.units === 0) return [...paste, item('edit.selectAll'), ...unlockAll];

  const groups: MenuNode[][] = [
    [item('edit.cut'), item('edit.copy'), ...paste],
    [
      submenu('canvas.copyAs', ['canvas.copyPng', 'canvas.copySvg']),
      item('canvas.exportSelection'),
      // The canvas's own: no menu bar entry, so its words are here.
      ...(info.frame ? [{ kind: 'item', id: EMBED_IN_DOCUMENT, label: t('canvas.embedInDocument'), keys: '' } satisfies MenuNode] : []),
    ],
    [item('canvas.copyStyles'), ...(info.canPasteStyles ? [item('canvas.pasteStyles')] : [])],
    [
      submenu('canvas.arrange', ['canvas.bringToFront', 'canvas.bringForward', 'canvas.sendBackward', 'canvas.sendToBack']),
      ...(info.units >= 2
        ? [
            submenu('canvas.align', [
              'canvas.alignLeft',
              'canvas.alignCenter',
              'canvas.alignRight',
              'canvas.alignTop',
              'canvas.alignMiddle',
              'canvas.alignBottom',
              ...(info.units >= 3 ? ['canvas.distributeHorizontal', 'canvas.distributeVertical'] : []),
            ]),
          ]
        : []),
      submenu('canvas.flip', ['canvas.flipHorizontal', 'canvas.flipVertical']),
    ],
    [...(info.canGroup ? [item('canvas.group')] : []), ...(info.canUngroup ? [item('canvas.ungroup')] : [])],
    [item('canvas.duplicate'), item('canvas.lock'), ...unlockAll],
    [item('edit.delete')],
  ];

  return groups.filter((group) => group.length > 0).flatMap((group, i) => (i === 0 ? group : [separator, ...group]));
}

/** The colour keys an overflow entry may name, as `StyleKey` lists them. */
const COLOUR_KEYS: StyleKey[] = ['fill', 'stroke', 'color'];

/** The opacity steps More offers, where the row would show a slider. */
const OPACITY_STEPS = [100, 75, 50, 25];

/**
 * The controls that did not fit the toolbar row, as submenus of choices, after
 * a separator. Selecting one reports `property:<key>:<value>` for a style
 * property, or `style:<key>:<swatch>` for a colour, with an empty swatch
 * meaning the theme default. Empty when everything fits.
 */
export function overflowMenu(controls: ToolbarControl[]): MenuNode[] {
  if (controls.length === 0) return [];
  const nodes = controls.map((control): MenuNode => {
    if (control.kind === 'colour') {
      return {
        kind: 'submenu',
        id: `style:${control.id}`,
        label: t(`style.${control.id}` as Parameters<typeof t>[0]),
        items: ['', ...SWATCHES].map((swatch) => ({
          kind: 'item',
          id: `style:${control.id}:${swatch}`,
          label: t(swatch ? (`swatch.${swatch}` as Parameters<typeof t>[0]) : 'swatch.default'),
          keys: '',
        })),
      };
    }
    const property = controlOptions(control);
    const options =
      control.kind === 'slider'
        ? OPACITY_STEPS.map((step) => ({ value: step, label: `${step}%` }))
        : // A proper noun (a language) carries its own name; everything else
          // is a message key.
          property.options.map((option) => ({
            value: option.value,
            label: option.labelKey ? t(option.labelKey) : (option.label ?? ''),
          }));
    return {
      kind: 'submenu',
      id: `property:${control.id}`,
      label: t(property.labelKey),
      items: options.map((option) => ({
        kind: 'item',
        id: `property:${control.id}:${option.value}`,
        label: option.label,
        keys: '',
      })),
    };
  });
  return [{ kind: 'separator' }, ...nodes];
}

/** What an overflow menu entry asks for, once its id is read back. */
export type OverflowChoice =
  | { kind: 'property'; key: PropertyKey; value: PropertyValue }
  | { kind: 'style'; key: StyleKey; swatch: string | null };

/**
 * Read an overflow entry's id back into the change it asks for, or null when
 * the id is an ordinary command (which dispatches as it always did) or names a
 * value this build does not offer.
 */
export function parseOverflowId(id: string): OverflowChoice | null {
  const [prefix, key, ...rest] = id.split(':');
  if (rest.length !== 1) return null;
  const raw = rest[0];
  if (prefix === 'style') {
    if (!COLOUR_KEYS.includes(key as StyleKey)) return null;
    if (raw !== '' && !isSwatch(raw)) return null;
    return { kind: 'style', key: key as StyleKey, swatch: raw === '' ? null : raw };
  }
  if (prefix !== 'property') return null;
  const control = PROPERTY_OPTIONS[key as PropertyKey];
  if (!control) return null;
  if (key === 'opacity') {
    const value = Number(raw);
    return OPACITY_STEPS.includes(value) ? { kind: 'property', key, value } : null;
  }
  // A size may be a code block's.
  const choices = key === 'fontSize' ? [...control.options, ...controlOptions({ id: key, variant: 'code' }).options] : control.options;
  const option = choices.find((candidate) => String(candidate.value) === raw);
  return option ? { kind: 'property', key: key as PropertyKey, value: option.value } : null;
}

/**
 * Positioning for a menu opened at a point, for Ark's `positioning`. The point
 * is read when Ark places the menu, so a menu mounted once and opened at a new
 * point each time lands there; passed as `anchorPoint` it was read at mount.
 */
export function atPoint(read: () => { x: number; y: number } | null) {
  return {
    placement: 'bottom-start' as const,
    getAnchorRect: () => {
      const point = read();
      return point ? { x: point.x, y: point.y, width: 0, height: 0 } : null;
    },
  };
}

/**
 * What a right-click lands on: the topmost element drawn there, else the
 * innermost frame it is inside, which a left click there also takes.
 */
export function rightClickHit(scene: SceneData, point: Point): ElementId | undefined {
  const drawn = topmostAt(scene, point);
  if (drawn !== undefined) return drawn;
  const frames = scene.elements.filter((element) => element.type === 'frame' && !isLocked(element) && containsPoint(element, point));
  return frames.sort((a, b) => b.z - a.z)[0]?.id;
}

/**
 * The selection a right-click acts on. Empty canvas: nothing. A hit already
 * selected, or inside a selected group: the selection as it is. Otherwise the
 * hit's outermost group, or the hit itself, as a left click would select.
 */
export function contextSelection(
  scene: { elements: { id: string; type: string; children?: string[] }[] },
  selected: string[],
  hit: string | undefined,
): string[] {
  if (hit === undefined) return [];
  const parentOf = new Map<string, string>();
  for (const element of scene.elements) {
    if (element.type === 'group') element.children?.forEach((child) => parentOf.set(child, element.id));
  }
  let outermost = hit;
  const chain = [hit];
  while (parentOf.has(outermost)) {
    outermost = parentOf.get(outermost)!;
    chain.push(outermost);
  }
  return chain.some((id) => selected.includes(id)) ? selected : [outermost];
}

