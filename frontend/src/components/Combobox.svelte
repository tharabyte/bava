<script lang="ts" generics="T extends string">
  /**
   * A choice of one from a long list, found by typing: a field showing the
   * chosen option, which filters the list to the options containing what is
   * typed, in any case, the match marked. Wraps Ark's Combobox, which
   * supplies the combobox semantics and the keys: the arrows move, Enter
   * picks, Escape closes and the field shows the chosen option again. The
   * field has the focus back when the list closes, unless a person has already
   * moved it to another one.
   *
   * Presentational: it reports the value picked.
   */
  import { Combobox, Portal, createListCollection, useCombobox } from '@ark-ui/svelte';
  import { t } from '../i18n/t';
  import { keepFocusMovedOn } from './late-focus';
  import { portalRoot } from './portal-root';
  import ToolIcon from './ToolIcon.svelte';

  type Option = { value: T; label: string };
  type Props = {
    /** Its name, shown to screen readers. */
    label: string;
    value: T;
    options: Option[];
    onValueChange: (value: T) => void;
  };

  let { label, value, options, onValueChange }: Props = $props();

  // What is typed; empty shows every option and the field the chosen one.
  let query = $state('');
  // Focus selects the chosen option's words, so typing replaces them; the
  // click that gave focus must not put the caret back when it ends.
  let justFocused = false;

  let field = $state<HTMLElement | null>(null);
  let list = $state<HTMLElement | null>(null);

  const chosen = $derived(options.find((option) => option.value === value)?.label ?? '');
  const shown = $derived(query ? options.filter((option) => option.label.toLowerCase().includes(query.toLowerCase())) : options);
  const collection = $derived(createListCollection({ items: shown }));
  // The option the arrows or the pointer chose; typing forgets it.
  let moved = $state<string | null>(null);
  // While typing, the first match is highlighted so Enter picks it; the
  // filtering here runs after the list's own highlighting would.
  const highlighted = $derived(moved !== null && shown.some((o) => o.value === moved) ? moved : query ? (shown[0]?.value ?? null) : moved);

  // The field keeps its own words as they are typed: set from outside on
  // every keystroke, a fast one could be overwritten by the one before.
  const combobox = useCombobox(() => ({
    collection,
    value: [value],
    defaultInputValue: chosen,
    highlightedValue: highlighted,
    openOnClick: true,
    translations: { triggerLabel: t('combobox.toggle') },
    positioning: { placement: 'bottom-start' as const, sameWidth: true, fitViewport: true },
    onInputValueChange: (details: { inputValue: string; reason?: string }) => {
      moved = null;
      if (details.reason !== 'input-change') {
        query = '';
        return;
      }
      const search = typed(details.inputValue);
      // Typed after the chosen option's words: the field keeps only the new letters.
      if (search !== details.inputValue) combobox().setInputValue(search, 'input-change');
      query = search;
    },
    onHighlightChange: (details: { highlightedValue: string | null }) => {
      moved = details.highlightedValue;
    },
    onOpenChange: (details: { open: boolean }) => {
      if (details.open) return;
      keepFocusMovedOn(field, () => [field?.closest('.bava-combobox'), list]);
      // Closed without a pick: the field shows the chosen option again.
      if (query) combobox().setInputValue(chosen, 'script');
      query = '';
      moved = null;
    },
    onValueChange: (details: { value: string[] }) => {
      const next = details.value[0];
      query = '';
      if (next !== undefined && next !== value) onValueChange(next as T);
    },
  }));

  /**
   * What the user is searching for. Typed over the chosen option's words
   * they replace them; typed after them, with the caret left at their end,
   * only the new letters count.
   */
  function typed(input: string): string {
    if (!query && chosen && input.length > chosen.length && input.startsWith(chosen)) return input.slice(chosen.length);
    return input;
  }

  /** The label split around the first match of what is typed. */
  function parts(text: string): [string, string, string] {
    const at = query ? text.toLowerCase().indexOf(query.toLowerCase()) : -1;
    if (at < 0) return [text, '', ''];
    return [text.slice(0, at), text.slice(at, at + query.length), text.slice(at + query.length)];
  }
</script>

<!--
  The list is mounted only while open: a modal dialog marks everything
  outside it hidden from screen readers when it opens, and a list mounted
  before then would stay hidden inside one.
-->
<Combobox.RootProvider value={combobox} class="bava-combobox" data-name={label} data-value={value} lazyMount unmountOnExit>
  <Combobox.Label class="bava-select-label">{label}</Combobox.Label>
  <Combobox.Control class="bava-combobox-control">
    <span class="bava-combobox-icon" aria-hidden="true"><ToolIcon id="search" size="sm" /></span>
    <Combobox.Input
      bind:ref={field}
      class="bava-combobox-input"
      spellcheck={false}
      autocomplete="off"
      onfocus={(event: FocusEvent) => {
        justFocused = true;
        const field = event.currentTarget as HTMLInputElement;
        field.select();
        // Some webviews place the caret after focus: select again once they have.
        setTimeout(() => {
          if (document.activeElement === field && !query) field.select();
        });
      }}
      onmouseup={(event: MouseEvent) => {
        if (justFocused) event.preventDefault();
        justFocused = false;
      }}
    />
    <Combobox.Trigger class="bava-combobox-trigger"><ToolIcon id="chevronDown" size="sm" /></Combobox.Trigger>
  </Combobox.Control>
  <Portal container={portalRoot()}>
    <Combobox.Positioner>
      <Combobox.Content bind:ref={list} class="bava-menu bava-select-content bava-combobox-content">
        {#each shown as option (option.value)}
          {@const [before, match, after] = parts(option.label)}
          <Combobox.Item item={option} class="bava-menu-item bava-select-item">
            <Combobox.ItemText class="bava-menu-label bava-combobox-label">{before}{#if match}<strong>{match}</strong>{/if}{after}</Combobox.ItemText>
            <Combobox.ItemIndicator class="bava-select-check"><ToolIcon id="check" size="sm" /></Combobox.ItemIndicator>
          </Combobox.Item>
        {/each}
        {#if shown.length === 0}
          <p class="bava-combobox-note">{t('combobox.none')}</p>
        {:else if query}
          <p class="bava-combobox-note count">{t('combobox.count').replace('{n}', String(shown.length)).replace('{total}', String(options.length))}</p>
        {/if}
      </Combobox.Content>
    </Combobox.Positioner>
  </Portal>
</Combobox.RootProvider>

<style>
  /* Global: Ark renders these elements itself, so scoping cannot reach them. */
  :global(.bava-combobox-control) {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--size-field);
    padding: 0 var(--space-1) 0 var(--space-2);
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-md);
    background: var(--color-surface);
  }

  /* The frame rings while the words inside have focus. */
  :global(.bava-combobox-control:has(.bava-combobox-input:focus-visible)) {
    border-color: var(--color-focus-ring);
    box-shadow: 0 0 0 var(--focus-halo-width) var(--color-focus-halo);
  }

  :global(.bava-combobox-icon) {
    display: inline-flex;
    color: var(--color-text-muted);
  }

  :global(.bava-combobox-input) {
    flex: 1;
    min-width: 0;
    height: 100%;
    padding: 0;
    border: 0;
    outline: none;
    background: none;
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-primary);
  }

  :global(.bava-combobox-trigger) {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--size-row);
    height: var(--size-row);
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--color-text-muted);
    cursor: pointer;
  }

  :global(.bava-combobox-trigger:hover) {
    background: var(--color-control-hover);
  }

  :global(.bava-combobox-trigger:active) {
    background: var(--color-control-active);
  }

  :global(.bava-combobox-label) {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  :global(.bava-combobox-label strong) {
    font-weight: var(--weight-semibold);
    color: var(--color-text-primary);
  }

  :global(.bava-combobox-note.count) {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    font-variant-numeric: tabular-nums;
  }

  :global(.bava-combobox-note) {
    margin: 0;
    padding: var(--space-1) var(--space-2);
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }
</style>
