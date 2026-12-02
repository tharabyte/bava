<script lang="ts">
  /**
   * A message in the chat: the user's, with what went with it, or a piece of
   * the reply drawn from its Markdown in bava's own style. A link opens in
   * the browser on click; a folder or file from an earlier run of bava shows
   * Pick again.
   *
   * Presentational: the caller supplies the item and handles links and
   * picking again.
   */
  import ToolIcon from '../components/ToolIcon.svelte';
  import { t } from '../i18n/t';
  import type { ChatItem, ShownAttachment } from './chat.svelte';
  import { colourCode, renderReply } from './reply';

  type Props = {
    item: Extract<ChatItem, { kind: 'user' | 'reply' }>;
    onOpenLink?: (url: string) => void;
    onPickAgain?: (attachment: ShownAttachment) => void;
  };

  let { item, onOpenLink = () => {}, onPickAgain = () => {} }: Props = $props();

  let body: HTMLElement | undefined = $state();
  const html = $derived(item.kind === 'reply' ? renderReply(item.text, item.streaming) : '');

  $effect(() => {
    void html;
    if (body && item.kind === 'reply' && !item.streaming) void colourCode(body);
  });

  const iconOf = (a: ShownAttachment) =>
    a.kind === 'folder' ? 'folder' : a.kind === 'picture' ? 'image' : a.kind === 'selection' ? 'shapes' : 'page';

  function open(event: Event) {
    const link = (event.target as HTMLElement | null)?.closest<HTMLElement>('a[data-href]');
    if (!link) return;
    event.preventDefault();
    onOpenLink(link.dataset.href ?? '');
  }

  // A link in a reply is reached with Tab and opened with Enter, as a click opens it.
  function keydown(event: KeyboardEvent) {
    if (event.key === 'Enter') open(event);
  }
</script>

{#if item.kind === 'user'}
  <div class="msg user" data-chat-user>
    <span class="who">{t('chat.you')}</span>
    <div class="text">{item.text}</div>
    {#if item.attach.length > 0}
      <div class="chips">
        {#each item.attach as a, i (`${a.kind}-${a.path ?? a.name}-${i}`)}
          <span class="chip" data-repick={a.needsPick || undefined} title={a.needsPick ? t('chat.pickAgain.hint') : a.name}>
            <ToolIcon id={iconOf(a)} size="sm" /><span class="label">{a.name}</span>
          </span>
          {#if a.needsPick}
            <button type="button" class="repick" onclick={() => onPickAgain(a)}>{t('chat.pickAgain')}</button>
          {/if}
        {/each}
      </div>
    {/if}
  </div>
{:else}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="msg reply" data-chat-reply data-streaming={item.streaming || undefined} bind:this={body} onclick={open} onkeydown={keydown}>
    <!-- Cleaned by renderReply: no raw HTML, picture or web load survives it. -->
    <!-- eslint-disable-next-line svelte/no-at-html-tags -->
    {@html html}
  </div>
{/if}

<style>
  .msg {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
  }

  .who {
    font-family: var(--font-label);
    font-size: var(--text-label);
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--color-text-muted);
  }

  .user .text {
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-lg);
    background: var(--color-surface-sunken);
    color: var(--color-text-primary);
    line-height: var(--leading-normal);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1);
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    max-width: var(--size-ai-chip-max);
    height: var(--size-row-sm);
    padding: 0 var(--space-2);
    box-sizing: border-box;
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-full);
    background: var(--color-surface);
    font-family: var(--font-data);
    font-size: var(--text-mono-chip);
    color: var(--color-text-secondary);
    white-space: nowrap;
  }

  .chip[data-repick] {
    border-style: dashed;
    color: var(--color-text-muted);
  }

  .label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .repick {
    padding: 0 var(--space-1);
    border: 0;
    background: none;
    font: inherit;
    font-size: var(--text-meta);
    color: var(--color-text-primary);
    text-decoration: underline;
    text-decoration-color: var(--color-border-strong);
    text-underline-offset: var(--space-half);
    cursor: pointer;
  }

  .repick:hover {
    text-decoration-color: var(--color-text-primary);
  }

  .repick:active {
    color: var(--color-text-secondary);
  }

  .repick:focus-visible,
  .reply :global(a:focus-visible) {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }

  .reply {
    display: block;
    color: var(--color-text-prose);
    font-size: var(--text-body);
    line-height: var(--leading-prose);
    overflow-wrap: anywhere;
  }

  .reply :global(p) {
    margin: 0 0 var(--space-2);
  }

  .reply :global(p:last-child) {
    margin-bottom: 0;
  }

  .reply :global(h1),
  .reply :global(h2),
  .reply :global(h3),
  .reply :global(h4),
  .reply :global(h5),
  .reply :global(h6) {
    margin: var(--space-2) 0 var(--space-1);
    font-size: var(--text-body);
    font-weight: var(--weight-semibold);
    color: var(--color-text-primary);
  }

  .reply :global(ul),
  .reply :global(ol) {
    margin: 0 0 var(--space-2);
    padding-left: var(--space-4);
  }

  .reply :global(blockquote) {
    margin: 0 0 var(--space-2);
    padding-left: var(--space-3);
    border-left: var(--border-width) solid var(--color-border-strong);
    color: var(--color-text-secondary);
  }

  .reply :global(a) {
    color: var(--color-text-primary);
    text-decoration: underline;
    text-decoration-color: var(--color-border-strong);
    text-underline-offset: var(--space-half);
    cursor: pointer;
  }

  .reply :global(.ai-alt) {
    color: var(--color-text-muted);
    font-style: italic;
  }

  .reply :global(code) {
    padding: 0 var(--size-keycap-gap);
    border-radius: var(--radius-sm);
    background: var(--color-code-surface);
    font-family: var(--font-mono);
    font-size: var(--text-code);
  }

  .reply :global(pre) {
    margin: 0 0 var(--space-2);
    padding: var(--space-2) var(--space-3);
    overflow-x: auto;
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-md);
    background: var(--color-code-surface);
    color: var(--syntax-plain);
    line-height: var(--leading-code);
  }

  .reply :global(pre code) {
    padding: 0;
    background: none;
    white-space: pre;
  }

  .reply :global(.s-k) { color: var(--syntax-keyword); }
  .reply :global(.s-s) { color: var(--syntax-string); }
  .reply :global(.s-u) { color: var(--syntax-number); }
  .reply :global(.s-c) { color: var(--syntax-comment); }
  .reply :global(.s-n) { color: var(--syntax-name); }
  .reply :global(.s-t) { color: var(--syntax-type); }
  .reply :global(.s-o) { color: var(--syntax-operator); }
  .reply :global(.s-p) { color: var(--syntax-punctuation); }

  .reply :global(table) {
    width: 100%;
    margin: 0 0 var(--space-2);
    border-collapse: collapse;
    font-size: var(--text-meta);
  }

  .reply :global(th),
  .reply :global(td) {
    padding: var(--size-keycap-gap) var(--space-2);
    border: var(--border-width) solid var(--color-border-subtle);
    text-align: left;
  }

  .reply :global(th) {
    background: var(--color-surface-sunken);
    font-weight: var(--weight-medium);
    color: var(--color-text-primary);
  }

  /* A streaming reply ends with a caret after its last words. */
  .reply[data-streaming] > :global(:last-child)::after,
  .reply[data-streaming]:empty::after {
    content: '';
    display: inline-block;
    width: var(--size-ai-caret-width);
    height: var(--size-ai-caret-height);
    margin-left: var(--space-half);
    vertical-align: calc(-1 * var(--space-half));
    background: var(--color-text-primary);
  }
</style>
