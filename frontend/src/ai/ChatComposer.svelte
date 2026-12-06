<script lang="ts">
  /**
   * The message box at the foot of the AI pane: chips for what goes with the
   * message (the selection first), the words, then Attach, the model and
   * Send. Chips wrap to two rows; past that the last place reads "+N more",
   * which lists everything attached. The box grows with the words to eight
   * lines, then scrolls. Enter sends, Shift+Enter breaks a line; while a
   * reply arrives Send is Stop.
   *
   * Presentational: the caller supplies the composer's state, the model's
   * name and the Attach menu's entries, and handles sending, stopping and
   * attaching.
   */
  import { tick } from 'svelte';
  import ContextMenu from '../components/ContextMenu.svelte';
  import ToolIcon from '../components/ToolIcon.svelte';
  import Tooltip from '../components/Tooltip.svelte';
  import type { MenuNode } from '../canvas/context-menu';
  import { t } from '../i18n/t';
  import { foldChips, keyAction, type Composer } from './composer.svelte';

  type Props = {
    composer: Composer;
    answering: boolean;
    /** A reply waits at its step limit: Stop shows until something is typed, which sends as a new message. */
    paused?: boolean;
    model: string;
    attachItems: MenuNode[];
    /** Which model answers, from the model's name. */
    modelItems?: MenuNode[];
    onModel?: (id: string) => void;
    onSend: () => void;
    onStop: () => void;
    onAttach: (id: string) => void;
  };

  let { composer, answering, paused = false, model, attachItems, modelItems = [], onModel = () => {}, onSend, onStop, onAttach }: Props = $props();

  let modelButton: HTMLElement | undefined = $state();
  let modelsOpen = $state(false);
  let modelsAt = $state<{ x: number; y: number } | null>(null);

  function openModels() {
    // From the button's right edge, so the list lines up under the name.
    const rect = modelButton?.getBoundingClientRect();
    modelsAt = rect ? { x: rect.right, y: rect.top } : null;
    modelsOpen = true;
  }

  let box: HTMLTextAreaElement | undefined = $state();
  let chipRow: HTMLElement | undefined = $state();
  let attachButton: HTMLElement | undefined = $state();
  let attachOpen = $state(false);
  let attachAt = $state<{ x: number; y: number } | null>(null);
  let moreOpen = $state(false);
  let room = $state(Infinity);

  type Shown = { key: string; label: string; icon: 'shapes' | 'page' | 'folder' | 'image'; remove: () => void };

  const all = $derived.by((): Shown[] => {
    const list: Shown[] = [];
    const selection = composer.selection;
    if (selection) list.push({ key: 'selection', label: selection.label, icon: selection.kind === 'shapes' ? 'shapes' : 'page', remove: () => composer.dropSelection() });
    composer.chips.forEach((a, i) =>
      list.push({
        key: `${a.kind}-${a.path ?? a.name}`,
        label: a.name,
        icon: a.kind === 'folder' ? 'folder' : a.kind === 'picture' ? 'image' : 'page',
        remove: () => composer.remove(i),
      }),
    );
    return list;
  });

  const folded = $derived(foldChips(all, room));

  // Chips past the second row fold into "+N more": measured once drawn.
  $effect(() => {
    void all;
    room = Infinity;
    void tick().then(() => {
      if (!chipRow) return;
      const tops: number[] = [];
      const kids = [...chipRow.children] as HTMLElement[];
      for (let i = 0; i < kids.length; i++) {
        const top = kids[i].offsetTop;
        if (!tops.includes(top)) tops.push(top);
        if (tops.length > 2) {
          room = i;
          return;
        }
      }
      // Every chip fits: the row shows them all, and the list of them closes.
      moreOpen = false;
    });
  });

  // The box grows with its words up to eight lines, then scrolls inside.
  $effect(() => {
    void composer.text;
    if (!box) return;
    box.style.height = 'auto';
    box.style.height = `${box.scrollHeight}px`;
  });

  function keydown(event: KeyboardEvent) {
    if (keyAction(event) !== 'send') return;
    event.preventDefault();
    if (composer.canSend(answering)) onSend();
  }

  function openAttach() {
    const rect = attachButton?.getBoundingClientRect();
    attachAt = rect ? { x: rect.left, y: rect.top } : null;
    attachOpen = true;
  }

  export function focus() {
    box?.focus();
  }
</script>

<div class="composer" data-chat-composer>
  <div class="box">
    {#if all.length > 0}
      <div class="chips" bind:this={chipRow}>
        {#each folded.shown as chip (chip.key)}
          <span class="chip" title={chip.label}>
            <ToolIcon id={chip.icon} size="sm" /><span class="label">{chip.label}</span>
            <button type="button" class="x" aria-label={t('chat.composer.remove').replace('{name}', chip.label)} onclick={chip.remove}><ToolIcon id="close" size="sm" /></button>
          </span>
        {/each}
        {#if folded.more > 0}
          <button type="button" class="chip more" aria-expanded={moreOpen} onclick={() => (moreOpen = !moreOpen)}>{t('chat.composer.more').replace('{count}', String(folded.more))}</button>
        {/if}
      </div>
      {#if moreOpen}
        <div class="attached" role="list">
          {#each all as chip (chip.key)}
            <div class="attached-row" role="listitem">
              <ToolIcon id={chip.icon} size="sm" /><span class="label">{chip.label}</span>
              <button type="button" class="x" aria-label={t('chat.composer.remove').replace('{name}', chip.label)} onclick={chip.remove}><ToolIcon id="close" size="sm" /></button>
            </div>
          {/each}
        </div>
      {/if}
    {/if}
    <textarea
      bind:this={box}
      bind:value={composer.text}
      class="typed"
      rows="1"
      placeholder={t('chat.composer.placeholder')}
      aria-label={t('chat.composer.placeholder')}
      onkeydown={keydown}
    ></textarea>
    <div class="row">
      <span bind:this={attachButton}>
        <Tooltip label={t('chat.composer.attach')} class="bava-icon-button" aria-label={t('chat.composer.attach')} onclick={openAttach}>
          <ToolIcon id="attach" size="sm" />
        </Tooltip>
      </span>
      <span class="grow"></span>
      {#if model}
        <button type="button" class="model" bind:this={modelButton} data-model-picker aria-label={t('chat.models.label')} aria-expanded={modelsOpen} title={model} onclick={openModels}>
          <span class="label">{model}</span><ToolIcon id="chevronDown" size="sm" />
        </button>
      {/if}
      {#if answering || (paused && !composer.canSend(false))}
        <button type="button" class="send" aria-label={t('chat.composer.stop')} title={t('chat.composer.stop')} onclick={onStop}><ToolIcon id="stop" size="sm" /></button>
      {:else}
        <button type="button" class="send" aria-label={t('chat.composer.send')} title={t('chat.composer.send')} disabled={!composer.canSend(answering)} onclick={onSend}><ToolIcon id="send" size="sm" /></button>
      {/if}
    </div>
  </div>
</div>

<ContextMenu
  items={attachItems}
  open={attachOpen}
  anchor={attachAt}
  onSelect={(id) => {
    attachOpen = false;
    onAttach(id);
  }}
  onOpenChange={(open) => (attachOpen = open)}
  onClosed={() => box?.focus()}
/>

<ContextMenu
  items={modelItems}
  open={modelsOpen}
  anchor={modelsAt}
  onSelect={(id) => {
    modelsOpen = false;
    onModel(id);
  }}
  onOpenChange={(open) => (modelsOpen = open)}
  onClosed={() => box?.focus()}
/>

<style>
  .composer {
    flex: none;
    padding: var(--space-2) var(--space-3) var(--space-3);
    border-top: var(--border-width) solid var(--color-border-subtle);
    background: var(--color-surface);
  }

  .box {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-2);
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-lg);
    background: var(--color-surface-raised);
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    max-width: var(--size-ai-chip-max);
    height: var(--size-row-sm);
    padding: 0 var(--space-1) 0 var(--space-2);
    box-sizing: border-box;
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-full);
    background: var(--color-surface);
    font-family: var(--font-data);
    font-size: var(--text-mono-chip);
    color: var(--color-text-secondary);
    white-space: nowrap;
  }

  .label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .x {
    display: inline-flex;
    flex: none;
    padding: 0;
    border: 0;
    background: none;
    color: var(--color-text-muted);
    cursor: pointer;
  }

  .more {
    padding: 0 var(--space-2);
    background: var(--color-surface-sunken);
    color: var(--color-text-primary);
    cursor: pointer;
  }

  .more[aria-expanded='true'] {
    background: var(--color-control-active);
  }

  .x:hover {
    color: var(--color-text-primary);
  }

  .x:active {
    color: var(--color-text-secondary);
  }

  .chip.more:hover {
    background: var(--color-control-hover);
  }

  .chip.more:active {
    background: var(--color-control-active);
  }

  .attached {
    position: absolute;
    right: 0;
    bottom: calc(100% + var(--space-1));
    z-index: var(--z-floating);
    display: flex;
    flex-direction: column;
    width: calc(var(--size-ai-chip-max) + var(--space-12) * 2);
    padding: var(--space-1);
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-lg);
    background: var(--color-surface-raised);
    box-shadow: var(--shadow-floating);
  }

  .attached-row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--size-row);
    padding: 0 var(--space-2);
    font-size: var(--text-meta);
    color: var(--color-text-primary);
  }

  .attached-row .label {
    flex: 1;
  }

  .typed {
    min-height: var(--space-9);
    max-height: calc(var(--size-ai-composer-lines) * var(--leading-normal) * 1em);
    padding: 0;
    overflow-y: auto;
    resize: none;
    border: 0;
    outline: none;
    background: none;
    font: inherit;
    line-height: var(--leading-normal);
    color: var(--color-text-primary);
  }

  .typed::placeholder {
    color: var(--color-placeholder);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }

  .grow {
    flex: 1;
  }

  .model {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    height: var(--size-row-sm);
    padding: 0 var(--space-1) 0 var(--space-2);
    border: 0;
    border-radius: var(--radius-md);
    background: none;
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-muted);
    white-space: nowrap;
    cursor: pointer;
  }

  .model .label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .model:hover,
  .model[aria-expanded='true'] {
    background: var(--color-control-hover);
    color: var(--color-text-primary);
  }

  .model:active {
    background: var(--color-control-active);
  }

  .model:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }

  .send {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--size-row-lg);
    height: var(--size-row-lg);
    border: 0;
    border-radius: var(--radius-md);
    background: var(--color-accent);
    color: var(--color-accent-contrast);
    cursor: pointer;
  }

  .send:disabled {
    background: var(--color-control-active);
    color: var(--color-text-faint);
    cursor: default;
  }

  .send:hover:not(:disabled) {
    background: var(--color-accent-hover);
  }

  .send:active:not(:disabled) {
    background: var(--color-accent-active);
  }

  .x:focus-visible,
  .chip.more:focus-visible,
  .send:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }

  /* The box shows the ring while its words have the keys. */
  .box:focus-within {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }
</style>
