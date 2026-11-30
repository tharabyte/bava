<script lang="ts">
  /**
   * The chats of this Space, the most recently used first, in groups: today,
   * this week, older. Each is named from its first message and says which
   * page it began on and when.
   *
   * Presentational: the caller supplies the chats and handles opening one.
   */
  import { t } from '../i18n/t';
  import { groupChats, type ChatInfo } from './chat-list';

  type Props = { chats: ChatInfo[]; current?: string; now?: Date; onOpen: (id: string) => void };

  let { chats, current = '', now = new Date(), onOpen }: Props = $props();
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
      <button type="button" class="row" data-current={chat.id === current || undefined} onclick={() => onOpen(chat.id)}>
        <span class="name">{chat.name}</span>
        <span class="meta">{chat.meta}</span>
      </button>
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
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-half);
    padding: var(--space-2) var(--space-3);
    border: 0;
    border-bottom: var(--border-width) solid var(--color-border-hairline);
    background: none;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }

  .row:hover,
  .row[data-current] {
    background: var(--color-control-hover);
  }

  .row:active {
    background: var(--color-control-active);
  }

  .row:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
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
