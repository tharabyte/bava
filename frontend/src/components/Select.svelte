<script lang="ts" generics="T extends string">
  /**
   * A choice of one from a list, as a dropdown: a trigger showing the
   * chosen option (after a `prefix`, when given) and a list to pick from.
   * Wraps Ark's Select, which supplies the listbox semantics, typeahead and
   * the keys: Enter, Space or the arrows open it, the arrows move, Enter
   * picks, Escape closes and gives focus back to the trigger, unless a person
   * has already moved it to another field.
   *
   * Presentational: it reports the value picked.
   */
  import { Portal, Select, createListCollection } from '@ark-ui/svelte';
  import { portalRoot } from './portal-root';
  import ToolIcon from './ToolIcon.svelte';

  type Props = {
    /** Its name for a screen reader. */
    label: string;
    value: T;
    options: { value: T; label: string }[];
    /** Shown before the chosen option: "Sort:". */
    prefix?: string;
    onValueChange: (value: T) => void;
    /** Present but not to be changed now: while what it chooses for is still being worked out. */
    disabled?: boolean;
  };

  let { label, value, options, prefix, onValueChange, disabled = false }: Props = $props();

  const collection = $derived(createListCollection({ items: options }));
  const chosen = $derived(options.find((option) => option.value === value)?.label ?? '');

  let trigger = $state<HTMLElement | null>(null);
  let list = $state<HTMLElement | null>(null);

  /** Whether something other than this dropdown has the focus. What holds the dropdown, the page or a dialog, does not count. */
  function focusIsElsewhere(button: HTMLElement): boolean {
    const active = document.activeElement;
    if (!active || active.contains(button)) return false;
    return !button.closest('.bava-select')?.contains(active) && !list?.contains(active);
  }

  /**
   * Ark focuses the trigger a frame after the list closes, wherever the focus
   * is by then, and has no option for it. Until that frame has passed, the
   * trigger refuses focus given by code while another field has it.
   */
  function keepFocusMovedOn() {
    const button = trigger;
    if (!button) return;
    button.focus = (options) => {
      if (!focusIsElsewhere(button)) HTMLElement.prototype.focus.call(button, options);
    };
    // Ark asks for its frame just after this one, so it is over by the next.
    requestAnimationFrame(() => requestAnimationFrame(() => Reflect.deleteProperty(button, 'focus')));
  }
</script>

<!--
  The list is mounted only while open: a modal dialog marks everything
  outside it hidden from screen readers when it opens, and a list mounted
  before then would stay hidden inside one.
-->
<Select.Root
  class="bava-select"
  data-name={label}
  lazyMount
  unmountOnExit
  {collection}
  value={[value]}
  {disabled}
  positioning={{ placement: 'bottom-start', sameWidth: false, fitViewport: true }}
  onValueChange={(details) => {
    const next = details.value[0];
    if (next !== undefined && next !== value) onValueChange(next as T);
  }}
  onOpenChange={(details) => {
    if (!details.open) keepFocusMovedOn();
  }}
>
  <!-- Hidden from sight, it names the trigger, the list and the hidden select. -->
  <Select.Label class="bava-select-label">{label}</Select.Label>
  <Select.Control>
    <Select.Trigger bind:ref={trigger} class="bava-select-trigger">
      {#if prefix}<span class="bava-select-prefix">{prefix}</span>{/if}
      <span class="bava-select-value">{chosen}</span>
      <Select.Indicator class="bava-select-indicator"><ToolIcon id="chevronDown" size="sm" /></Select.Indicator>
    </Select.Trigger>
  </Select.Control>
  <Portal container={portalRoot()}>
    <Select.Positioner>
      <Select.Content bind:ref={list} class="bava-menu bava-select-content">
        {#each options as option (option.value)}
          <Select.Item item={option} class="bava-menu-item bava-select-item">
            <Select.ItemText class="bava-menu-label">{option.label}</Select.ItemText>
            <Select.ItemIndicator class="bava-select-check"><ToolIcon id="check" size="sm" /></Select.ItemIndicator>
          </Select.Item>
        {/each}
      </Select.Content>
    </Select.Positioner>
  </Portal>
  <Select.HiddenSelect />
</Select.Root>

<style>
  /* Global: Ark renders these elements itself, so scoping cannot reach them. */
  :global(.bava-select-trigger) {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    height: var(--size-row-lg);
    padding: 0 var(--space-2) 0 var(--space-3);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-md);
    background: var(--color-surface-raised);
    color: var(--color-text-primary);
    font: inherit;
    font-size: var(--text-control);
    white-space: nowrap;
    cursor: pointer;
  }

  :global(.bava-select-trigger:hover:not(:disabled)) {
    background: var(--color-control-hover);
  }

  :global(.bava-select-trigger:active:not(:disabled)),
  :global(.bava-select-trigger[data-state='open']) {
    background: var(--color-control-active);
  }

  /* As a disabled button looks. */
  :global(.bava-select-trigger:disabled) {
    opacity: var(--opacity-disabled);
  }

  :global(.bava-select-trigger:focus-visible) {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }

  :global(.bava-select-label) {
    position: absolute;
    width: var(--border-width);
    height: var(--border-width);
    margin: calc(var(--border-width) * -1);
    padding: 0;
    border: 0;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  :global(.bava-select-prefix) {
    color: var(--color-text-muted);
  }

  :global(.bava-select-indicator) {
    display: inline-flex;
    color: var(--color-text-muted);
  }

  /* A long list scrolls inside the room the window has below or above it. */
  :global(.bava-select-content) {
    max-height: min(var(--size-select-list-max), var(--available-height, var(--size-select-list-max)));
    overflow-y: auto;
  }

  :global(.bava-select-check) {
    display: inline-flex;
    margin-inline-start: auto;
    color: var(--color-accent);
  }
</style>
