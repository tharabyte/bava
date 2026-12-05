<script lang="ts">
  /**
   * The chats of this Space, the most recently used first, in groups: today,
   * this week, older. Each is named from its first message and says which
   * page it began on and when.
   *
   * A row offers Delete when pointed at or focused; a chat replying, or
   * holding pages, cannot be deleted and says why.
   *
   * Presentational: the caller supplies the chats and handles opening and
   * deleting one.
   */
  import ToolIcon from '../components/ToolIcon.svelte';
  import { t } from '../i18n/t';
  import { groupChats, type ChatInfo } from './chat-list';

  type Props = { chats: ChatInfo[]; current?: string; now?: Date; onOpen: (id: string) => void; onDelete?: (id: string) => void };

  let { chats, current = '', now = new Date(), onOpen, onDelete = () => {} }: Props = $props();
  let query = $state('');

  const groups = $derived(groupChats(chats, query, now));
</script>

<div class="list" data-chat-list>
  <input class="search" type="search" placeholder={t('chat.list.search')} aria-label={t('chat.list.search')} bind:value={query} />
  {#if groups.length === 0}
    <p class="none">{t('chat.list.none')}</p>
  {/if}
  {#each groups as group (group.key)}
    <div class="group">{t(group.key)}</div>
    {#each group.chats as chat (chat.id)}
      <div class="row" data-current={chat.id === current || undefined}>
        <button type="button" class="open" onclick={() => onOpen(chat.id)}>
          <span class="name">{chat.name}</span>
          <span class="meta">{chat.meta}</span>
        </button>
        <button
          type="button"
          class="bava-icon-button delete"
          data-chat-delete
          aria-label={t('chat.delete.label').replace('{name}', chat.name)}
          title={chat.busy ? t('chat.delete.busy') : t('chat.delete')}
          aria-disabled={chat.busy ? 'true' : undefined}
          aria-describedby={chat.busy ? `chat-busy-${chat.id}` : undefined}
          onclick={() => !chat.busy && onDelete(chat.id)}><ToolIcon id="delete" size="sm" /></button>
        {#if chat.busy}<span class="why" id={`chat-busy-${chat.id}`}>{t('chat.delete.busy')}</span>{/if}
      </div>
    {/each}
  {/each}
</div>

<style>
  .list {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .search {
    height: var(--size-field);
    margin: var(--space-3);
    padding: 0 var(--space-2);
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    font: inherit;
    color: var(--color-text-primary);
  }

  .none {
    margin: 0 var(--space-3);
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  .group {
    padding: var(--space-3) var(--space-3) var(--space-1);
    font-family: var(--font-label);
    font-size: var(--text-label);
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--color-text-muted);
  }

  .row {
    position: relative;
    display: flex;
    align-items: center;
    border-bottom: var(--border-width) solid var(--color-border-hairline);
  }

  /* The whole row fills, Delete with it; the open button adds nothing of its own. */
  .row:hover,
  .row:focus-within,
  .row[data-current] {
    background: var(--color-control-hover);
  }

  .open:hover {
    background: transparent;
  }

  .open {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-half);
    min-width: 0;
    padding: var(--space-2) var(--space-3);
    border: 0;
    background: none;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }

  .open:active {
    background: var(--color-control-active);
  }

  .open:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: calc(var(--focus-halo-width) * -1);
  }

  /* Delete shows on the row pointed at or holding focus. */
  .delete {
    margin-right: var(--space-2);
    opacity: 0;
  }

  .row:hover .delete,
  .row:focus-within .delete {
    opacity: 1;
  }

  .row:hover .delete[aria-disabled='true'],
  .row:focus-within .delete[aria-disabled='true'] {
    opacity: var(--opacity-disabled);
  }

  /* Read out with the button, not shown: its title shows it to the pointer. */
  .why {
    position: absolute;
    width: var(--border-width);
    height: var(--border-width);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  .name {
    max-width: 100%;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--color-text-primary);
  }

  .meta {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-muted);
  }
</style>
