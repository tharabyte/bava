<script lang="ts">
  /**
   * The insert panel: a search, then categories as rows or a category's items
   * as a grid of tiles. Keyboard first: the search keeps focus and the arrow
   * keys move the highlight, which the listbox announces.
   *
   * Presentational over the insert state it is handed; it reports outcomes
   * (choose a tool, close) and does nothing to the canvas itself.
   */
  import { onMount } from 'svelte';
  import { GRID_COLUMNS, type InsertOutcome, type InsertState } from '../shell/insert.svelte';
  import { ICON_TABS, type IconPickerOutcome, type IconPickerState, type IconTab } from '../shell/icon-picker.svelte';
  import ToolIcon from './ToolIcon.svelte';
  import IconGrid from './IconGrid.svelte';
  import Segments from './Segments.svelte';
  import ContextMenu from './ContextMenu.svelte';
  import { t } from '../i18n/t';
  import { composing } from '../shell/keys';

  /** What the Custom tab does to the library; each change answers an error message, '' when done. */
  type IconLibrary = {
    add: () => void;
    showFolder: () => void;
    rename: (from: string, to: string) => Promise<string>;
    remove: (name: string) => Promise<string>;
  };

  type Props = {
    insert: InsertState;
    /** The Icon category's picker; without it the category shows nothing. */
    icons?: IconPickerState;
    library?: IconLibrary;
    /** Whether the app is dark: a custom icon shows its dark copy. */
    dark?: boolean;
    onOutcome: (outcome: InsertOutcome) => void;
  };

  let { insert, icons, library, dark = false, onOutcome }: Props = $props();

  /** A custom icon's menu, where it was asked for; the icon being renamed; what went wrong last. */
  let iconMenu = $state<{ name: string; anchor: { x: number; y: number } } | null>(null);
  let renaming = $state<string | null>(null);
  /** Rename was chosen: the field opens once the menu has closed and let go of the keys. */
  let renameNext: string | null = null;
  let libraryProblem = $state('');

  const ICON_MENU = [
    { kind: 'item' as const, id: 'rename', label: t('insert.iconRename'), keys: '' },
    { kind: 'item' as const, id: 'delete', label: t('insert.iconDelete'), keys: '' },
  ];

  async function changed(change: Promise<string>) {
    libraryProblem = await change;
    icons?.refresh();
    search.focus();
  }

  const TAB_LABELS: Record<IconTab, string> = {
    general: t('insert.iconGeneral'),
    logos: t('insert.iconLogos'),
    custom: t('insert.iconCustom'),
  };

  /** Whether the picker has the keys and the search: the Icon category is open. */
  const picking = $derived(insert.icons && icons !== undefined);

  let search: HTMLInputElement;
  let panel: HTMLDivElement;
  const listId = 'bava-insert-list';
  const optionId = (index: number) => `bava-insert-option-${index}`;

  onMount(() => {
    search.focus();
    // A press anywhere else closes the panel, except on the control that
    // toggles it, which closes it itself.
    const onPointerDown = (event: PointerEvent) => {
      const target = event.target as Element | null;
      if (panel.contains(target) || target?.closest('[data-insert-trigger]')) return;
      onOutcome({ type: 'close' });
    };
    document.addEventListener('pointerdown', onPointerDown, true);
    return () => document.removeEventListener('pointerdown', onPointerDown, true);
  });

  function onKeydown(event: KeyboardEvent) {
    // Keys an input method is composing with are its own.
    if (composing(event)) return;
    if (picking && icons) {
      // A name being typed, or the icon's menu, keeps its own keys.
      if ((event.target as Element | null)?.closest?.('.rename, [data-scope="menu"]')) return;
      // Keys on the tabs move between the tabs, but Escape still goes up.
      if ((event.target as Element | null)?.closest?.('.tabs') && event.key !== 'Escape') return;
      const own = ['ArrowDown', 'ArrowUp', 'Enter', 'Escape'].includes(event.key) ||
        (icons.query === '' && (event.key === 'ArrowLeft' || event.key === 'ArrowRight' || event.key === 'Backspace'));
      if (!own) return;
      event.preventDefault();
      event.stopPropagation();
      reportIcon(icons.press(event.key));
      return;
    }
    const handled = ['ArrowDown', 'ArrowUp', 'Enter', 'Escape'].includes(event.key) ||
      (insert.grid && insert.query === '' && (event.key === 'ArrowLeft' || event.key === 'ArrowRight')) ||
      (event.key === 'Backspace' && insert.query === '' && insert.category !== null);
    if (!handled) return;
    event.preventDefault();
    // Keys typed here never reach the canvas.
    event.stopPropagation();
    report(insert.press(event.key));
  }

  function report(outcome: InsertOutcome) {
    if (outcome.type !== 'none') onOutcome(outcome);
  }

  function reportIcon(outcome: IconPickerOutcome) {
    if (outcome.type === 'up') insert.up();
    else if (outcome.type === 'icon') onOutcome(outcome);
  }

  function pickIcon(index: number) {
    if (!icons) return;
    icons.highlight(index);
    reportIcon(icons.choose(index));
    search.focus();
  }

  function pick(index: number) {
    insert.highlight(index);
    report(insert.choose(index));
    search.focus();
  }

  const highlightedName = $derived(
    picking ? (icons?.highlightedIcon?.title ?? '') : insert.highlightedEntry ? t(insert.highlightedEntry.labelKey) : '',
  );
</script>

<!-- Keys are handled here, so focus anywhere inside the panel still navigates. -->
<div class="panel" role="dialog" tabindex="-1" aria-label={t('insert.search')} bind:this={panel} onkeydown={onKeydown}>
  <div class="search">
    <ToolIcon id="search" size="sm" />
    <input
      bind:this={search}
      type="text"
      placeholder={picking ? t('insert.iconSearch') : t('insert.search')}
      value={picking ? icons?.query : insert.query}
      oninput={(event) => (picking ? icons?.setQuery(event.currentTarget.value) : insert.setQuery(event.currentTarget.value))}
      role="combobox"
      aria-expanded="true"
      aria-controls={listId}
      aria-activedescendant={picking
        ? icons && icons.results.length > 0
          ? optionId(icons.highlighted)
          : undefined
        : insert.entries.length > 0
          ? optionId(insert.highlighted)
          : undefined}
      autocomplete="off"
      spellcheck="false"
    />
  </div>

  <nav class="crumbs">
    {#if insert.category}
      <button
        type="button"
        class="crumb"
        onclick={() => {
          insert.press('Backspace');
          search.focus();
        }}>{t('insert.all')}</button
      >
      <span class="separator" aria-hidden="true">/</span>
      <span class="current">{t(insert.category.labelKey)}</span>
    {:else}
      <span class="current">{t('insert.all')}</span>
    {/if}
  </nav>

  {#if picking && icons}
    <div class="tabs">
      <Segments
        value={icons.tab}
        options={ICON_TABS.map((tab) => ({ value: tab, label: TAB_LABELS[tab] }))}
        label={t('insert.iconTabs')}
        onValueChange={(tab) => {
          icons?.setTab(tab);
          search.focus();
        }}
      />
    </div>
    {#if icons.tab === 'custom' && library}
      <div class="library">
        <button type="button" class="bava-button" onclick={() => library?.add()}>{t('insert.iconAdd')}</button>
        <button type="button" class="bava-button ghost" onclick={() => library?.showFolder()}>{t('insert.iconFolder')}</button>
      </div>
    {/if}
    <IconGrid
      {icons}
      {dark}
      {optionId}
      {listId}
      onPick={pickIcon}
      onMenu={library ? (index, anchor) => (iconMenu = { name: icons?.results[index]?.name ?? '', anchor }) : undefined}
      {renaming}
      onRename={(from, to) => {
        renaming = null;
        search.focus();
        if (to.trim() !== '' && to !== from && library) void changed(library.rename(from, to));
      }}
      onCancelRename={() => {
        renaming = null;
        search.focus();
      }}
    />
    <ContextMenu
      within
      items={ICON_MENU}
      open={iconMenu !== null}
      anchor={iconMenu?.anchor ?? null}
      onOpenChange={(open) => !open && (iconMenu = null)}
      onClosed={() => {
        // The keys go to the name about to be typed, which takes them as it opens, or back to the search.
        if (renameNext !== null) {
          renaming = renameNext;
          renameNext = null;
        } else search.focus();
      }}
      onSelect={(id) => {
        const name = iconMenu?.name ?? '';
        iconMenu = null;
        if (id === 'rename') renameNext = name;
        else if (id === 'delete' && library) void changed(library.remove(name));
      }}
    />
  {:else}
  <div
    id={listId}
    class="entries"
    class:grid={insert.grid}
    style:--columns={GRID_COLUMNS}
    role="listbox"
    aria-label={t('insert.search')}
  >
    {#each insert.entries as entry, index (entry.id)}
      {#if !insert.grid}
        <!-- A list reads as rows: a category, and an item that sits beside the categories. -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
          id={optionId(index)}
          class="row"
          role="option"
          aria-selected={index === insert.highlighted}
          tabindex="-1"
          onpointermove={() => insert.highlight(index)}
          onclick={() => pick(index)}
        >
          <span class="row-icon"><ToolIcon id={entry.icon} /></span>
          <span class="text">
            <span class="name">{t(entry.labelKey)}</span>
            {#if entry.kind === 'category'}
              <span class="description">{t(entry.descriptionKey)}</span>
            {/if}
          </span>
          {#if entry.kind === 'category'}
            <span class="chevron"><ToolIcon id="chevron" size="sm" /></span>
          {/if}
        </div>
      {:else}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
          id={optionId(index)}
          class="tile"
          role="option"
          aria-selected={index === insert.highlighted}
          tabindex="-1"
          onpointermove={() => insert.highlight(index)}
          onclick={() => pick(index)}
        >
          <span class="tile-icon"><ToolIcon id={entry.icon} /></span>
          <span class="tile-label">{t(entry.labelKey)}</span>
        </div>
      {/if}
    {:else}
      <p class="empty">{t('insert.empty')}</p>
    {/each}
  </div>
  {/if}

  <footer>
    <span class="highlighted">{highlightedName}</span>
    {#if picking && libraryProblem}
      <span class="hint problem" role="status">{libraryProblem}</span>
    {:else}
      <span class="hint">{t('insert.hint')}</span>
    {/if}
  </footer>
</div>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    width: var(--size-insert-panel);
    background: var(--color-surface-overlay);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-floating);
    color: var(--color-text-primary);
  }

  .search {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3);
    color: var(--color-text-muted);
  }

  .search input {
    flex: 1;
    min-width: 0;
    border: 0;
    background: transparent;
    font: inherit;
    font-size: var(--text-body);
    color: var(--color-text-primary);
    outline: none;
  }

  .tabs {
    padding: 0 var(--space-3) var(--space-2);
  }

  .library {
    display: flex;
    gap: var(--space-2);
    padding: 0 var(--space-3) var(--space-2);
  }

  .problem {
    color: var(--color-danger);
  }

  .crumbs {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-3) var(--space-2);
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  .crumb {
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    font: inherit;
    color: var(--color-text-muted);
  }

  .crumb:hover:not(:disabled) {
    background: var(--color-control-hover);
    color: var(--color-text-primary);
  }

  .crumb:active:not(:disabled) {
    background: var(--color-control-active);
  }

  .crumb:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
  }

  .current {
    color: var(--color-text-primary);
    font-weight: var(--weight-medium);
  }

  .entries {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: 0 var(--space-3) var(--space-3);
  }

  .entries.grid {
    display: grid;
    grid-template-columns: repeat(var(--columns), 1fr);
    gap: var(--space-2);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-md);
    cursor: default;
  }

  .row[aria-selected='true'],
  .tile[aria-selected='true'] .tile-icon {
    background: var(--color-accent-subtle);
    border-color: var(--color-accent);
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: calc(var(--focus-halo-width) * -1);
  }

  .row-icon {
    display: flex;
    color: var(--color-text-secondary);
  }

  .text {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .name {
    font-size: var(--text-control);
    font-weight: var(--weight-medium);
  }

  .description {
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  /* Clear of the text: the row's last column, with its own margin. */
  .chevron {
    display: flex;
    margin-inline-start: var(--space-3);
    color: var(--color-text-muted);
  }

  .tile {
    min-width: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-1);
    cursor: default;
  }

  .tile-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--size-insert-tile);
    height: var(--size-insert-tile);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-md);
    color: var(--color-text-secondary);
  }

  .tile-label {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  /* In a grid the message spans every column rather than wrapping in one. */
  .empty {
    grid-column: 1 / -1;
    margin: 0;
    padding: var(--space-3) 0;
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  footer {
    display: flex;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-2) var(--space-3);
    border-top: var(--border-width) solid var(--color-border-subtle);
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }
</style>
