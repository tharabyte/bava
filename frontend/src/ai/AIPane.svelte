<script lang="ts">
  /**
   * The AI pane: a header with the chat's name, Chats, New chat and the AI
   * menu, over the chat and its message box, the Space's chats, the three
   * ways in when nothing is set up, or what the user's own agent is doing.
   *
   * Presentational: the caller supplies the pane's state, what is shown, the
   * agent's view and the Attach menu, and handles settings, links and Close.
   */
  import type { Snippet } from 'svelte';
  import ContextMenu from '../components/ContextMenu.svelte';
  import ToolIcon from '../components/ToolIcon.svelte';
  import Tooltip from '../components/Tooltip.svelte';
  import type { MenuNode } from '../canvas/context-menu';
  import { t } from '../i18n/t';
  import AISetup from './AISetup.svelte';
  import ChatComposer from './ChatComposer.svelte';
  import ChatError from './ChatError.svelte';
  import ChatList from './ChatList.svelte';
  import ChatMessage from './ChatMessage.svelte';
  import ChatNote from './ChatNote.svelte';
  import ChatContinue from './ChatContinue.svelte';
  import type { ChatPane } from './chat-pane.svelte';
  import StepLine from './StepLine.svelte';
  import SummaryCard from './SummaryCard.svelte';

  type Props = {
    pane: ChatPane;
    /** What the pane shows: set by whether a model or agents are set up. */
    mode: 'setup' | 'chat' | 'list' | 'agent';
    model: string;
    attachItems: MenuNode[];
    modelItems?: MenuNode[];
    onModel?: (id: string) => void;
    agent: Snippet;
    onAttach: (id: string) => void;
    onOpenSettings: () => void;
    onOpenLink: (url: string) => void;
    onClose: () => void;
    /** Delete a chat: the window asks first. */
    onDelete?: (id: string) => void;
    /** "model · service" for an error's card: the model it names, else the one answering. */
    answeredBy?: (model?: string) => string;
    /** Copy on an error's card. */
    onCopy?: (text: string) => void;
  };

  let { pane, mode, model, attachItems, modelItems = [], onModel = () => {}, agent, onAttach, onOpenSettings, onOpenLink, onClose, onDelete = () => {}, answeredBy = () => '', onCopy = () => {} }: Props = $props();

  let scroller: HTMLElement | undefined = $state();
  let composer: ChatComposer | undefined = $state();
  let menuOpen = $state(false);
  let menuAt = $state<{ x: number; y: number } | null>(null);
  let menuButton: HTMLElement | undefined = $state();

  const title = $derived.by(() => {
    if (mode === 'agent') return t('chat.menu.agent');
    if (mode === 'list') return t('chat.chats');
    if (mode === 'setup') return t('chat.pane');
    const first = pane.chat.items.find((i) => i.kind === 'user');
    return first?.kind === 'user' ? first.text.split('\n')[0] : t('chat.newTitle');
  });

  const menu: MenuNode[] = $derived([
    ...(mode === 'agent' ? [{ kind: 'item' as const, id: 'chat', label: t('chat.menu.chat'), keys: '' }] : []),
    ...(mode !== 'agent' ? [{ kind: 'item' as const, id: 'agent', label: t('chat.menu.agent'), keys: '' }] : []),
    { kind: 'separator' as const },
    { kind: 'item' as const, id: 'settings', label: t('chat.menu.settings'), keys: '' },
    // A chat with messages can be deleted, once it is not replying or holding pages.
    ...(mode === 'chat' && pane.chat.id && pane.chat.items.length > 0
      ? [
          { kind: 'separator' as const },
          {
            kind: 'item' as const,
            id: 'delete',
            label: t('chat.delete'),
            keys: '',
            disabled: pane.chat.answering || pane.chat.paused,
            ...(pane.chat.answering || pane.chat.paused ? { note: t('chat.delete.busy') } : {}),
          },
        ]
      : []),
  ]);

  // A reply arriving keeps the newest words in view.
  $effect(() => {
    void pane.chat.items;
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
  });

  function openMenu() {
    const rect = menuButton?.getBoundingClientRect();
    menuAt = rect ? { x: rect.left, y: rect.bottom } : null;
    menuOpen = true;
  }

  function chose(id: string) {
    menuOpen = false;
    if (id === 'settings') onOpenSettings();
    else if (id === 'delete') onDelete(pane.chat.id);
    else pane.view = id === 'agent' ? 'agent' : 'chat';
  }

  export function focus() {
    composer?.focus();
  }
</script>

<section class="ai-pane" aria-label={t('chat.pane')} data-ai-pane data-mode={mode}>
  <header class="head">
    <span class="title">{title}</span>
    {#if mode === 'chat' || mode === 'list'}
      <Tooltip label={t('chat.chats')} class="bava-icon-button" aria-label={t('chat.chats')} onclick={() => (mode === 'list' ? (pane.view = 'chat') : void pane.showList())}>
        <ToolIcon id="history" size="sm" />
      </Tooltip>
      <Tooltip label={t('chat.new')} class="bava-icon-button" aria-label={t('chat.new')} onclick={() => void pane.newChat()}>
        <ToolIcon id="insert" size="sm" />
      </Tooltip>
    {/if}
    {#if mode !== 'setup'}
      <span bind:this={menuButton}>
        <Tooltip label={t('chat.menu')} class="bava-icon-button" aria-label={t('chat.menu')} onclick={openMenu}>
          <ToolIcon id="more" size="sm" />
        </Tooltip>
      </span>
    {/if}
    <Tooltip label={t('chat.close')} class="bava-icon-button" aria-label={t('chat.close')} onclick={onClose}>
      <ToolIcon id="close" size="sm" />
    </Tooltip>
  </header>

  {#if mode === 'agent'}
    <div class="body">{@render agent()}</div>
  {:else if mode === 'setup'}
    <div class="scroll"><AISetup {onOpenSettings} /></div>
  {:else if mode === 'list'}
    <div class="body list"><ChatList chats={pane.listed} current={pane.chat.id} onOpen={(id) => void pane.openChat(id)} {onDelete} /></div>
  {:else}
    <div class="scroll" bind:this={scroller} data-chat-scroll>
      {#if pane.chat.items.length === 0}
        <p class="empty">{t('chat.empty')}</p>
      {/if}
      {#each pane.chat.items as item, i (i)}
        {#if item.kind === 'user' || item.kind === 'reply'}
          <ChatMessage {item} {onOpenLink} onPickAgain={(a) => void pane.pickAgain(a)} />
        {:else if item.kind === 'steps'}
          <div class="steps" role="list">
            {#each item.lines as line, j (line.kind === 'step' ? line.step.id : `${line.tool}-${j}`)}
              <div role="listitem"><StepLine {line} /></div>
            {/each}
          </div>
        {:else if item.kind === 'note'}
          <ChatNote note={item.note} args={item.args} />
        {:else if item.kind === 'error'}
          <ChatError text={item.text} retry={item.retry} answeredBy={answeredBy(item.model)} onRetry={() => void pane.retry()} {onOpenSettings} {onCopy} />
        {:else if item.kind === 'continue'}
          <ChatContinue onContinue={() => void pane.continue()} />
        {:else if item.kind === 'summary'}
          <SummaryCard summary={item.summary} />
        {:else if item.kind === 'tokens'}
          <div class="tokens">
            {(item.model ? t('chat.tokens.model').replace('{model}', item.model) : t('chat.tokens'))
              .replace('{sent}', item.sent.toLocaleString())
              .replace('{received}', item.received.toLocaleString())}
          </div>
        {/if}
      {/each}
    </div>
    <ChatComposer
      bind:this={composer}
      composer={pane.composer}
      answering={pane.chat.answering}
      paused={pane.chat.paused}
      {model}
      {attachItems}
      {modelItems}
      {onModel}
      onSend={() => void pane.send()}
      onStop={() => void pane.stop()}
      {onAttach}
    />
  {/if}
</section>

<ContextMenu items={menu} open={menuOpen} anchor={menuAt} onSelect={chose} onOpenChange={(open) => (menuOpen = open)} />

<style>
  .ai-pane {
    display: flex;
    flex: 1;
    flex-direction: column;
    height: 100%;
    min-width: 0;
    min-height: 0;
    background: var(--color-surface);
  }

  .head {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-1);
    height: var(--size-toolbar);
    padding: 0 var(--space-2) 0 var(--space-3);
    border-bottom: var(--border-width) solid var(--color-border-subtle);
  }

  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-weight: var(--weight-medium);
    color: var(--color-text-primary);
  }

  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .list {
    overflow-y: auto;
  }

  /* A grid, so each item keeps its own height: an opened run pushes
     what follows down and this scrolls, nothing is squashed to fit. */
  .scroll {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-auto-rows: max-content;
    align-content: start;
    flex: 1;
    gap: var(--space-3);
    min-height: 0;
    overflow-y: auto;
    padding: var(--space-3);
  }

  .empty {
    margin: 0;
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-muted);
  }

  .steps {
    display: flex;
    flex-direction: column;
    gap: var(--border-width);
  }

  .tokens {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-faint);
  }
</style>
