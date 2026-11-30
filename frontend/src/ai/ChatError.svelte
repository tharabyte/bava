<script lang="ts">
  /**
   * A reply that could not be had, or a message that could not be sent: why,
   * and Retry when sending again can help.
   *
   * Presentational: the caller supplies the words and handles Retry and
   * opening AI settings.
   */
  import ToolIcon from '../components/ToolIcon.svelte';
  import { t } from '../i18n/t';

  type Props = { text: string; retry: boolean; onRetry?: () => void; onOpenSettings?: () => void };

  let { text, retry, onRetry = () => {}, onOpenSettings = () => {} }: Props = $props();
</script>

<div class="error" role="alert" data-chat-error>
  <div class="row">
    <span class="ic" aria-hidden="true"><ToolIcon id="close" size="sm" /></span>
    <div><strong>{retry ? t('chat.error.title') : t('chat.error.sendTitle')}</strong><br />{text}</div>
  </div>
  <div class="actions">
    <button type="button" class="bava-button ghost" onclick={onOpenSettings}>{t('chat.menu.settings')}</button>
    {#if retry}
      <button type="button" class="bava-button" onclick={onRetry}><ToolIcon id="refresh" size="sm" />{t('chat.retry')}</button>
    {/if}
  </div>
</div>

<style>
  .error {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-danger);
    border-radius: var(--radius-lg);
    background: var(--color-danger-subtle);
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-primary);
    overflow-wrap: anywhere;
  }

  .row {
    display: flex;
    gap: var(--space-2);
    align-items: flex-start;
  }

  .ic {
    display: inline-flex;
    color: var(--color-danger);
  }

  .actions {
    display: flex;
    gap: var(--space-2);
    justify-content: flex-end;
  }
</style>
