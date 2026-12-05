<script lang="ts">
  /**
   * A reply that could not be had, or a message that could not be sent: why,
   * the model and service it went to, Copy, and Retry when sending again can
   * help.
   *
   * Presentational: the caller supplies the words and handles Retry, Copy and
   * opening AI settings.
   */
  import ToolIcon from '../components/ToolIcon.svelte';
  import { t } from '../i18n/t';

  type Props = {
    text: string;
    retry: boolean;
    /** The model and service, "gemini-3.8-flash · Google"; '' when none is known. */
    answeredBy?: string;
    onRetry?: () => void;
    onOpenSettings?: () => void;
    /** Hands over what Copy copies: the title, the message and the model. */
    onCopy?: (text: string) => void;
  };

  let { text, retry, answeredBy = '', onRetry = () => {}, onOpenSettings = () => {}, onCopy = () => {} }: Props = $props();

  const title = $derived(retry ? t('chat.error.title') : t('chat.error.sendTitle'));
</script>

<div class="error" role="alert" data-chat-error>
  <div class="row">
    <span class="ic" aria-hidden="true"><ToolIcon id="close" size="sm" /></span>
    <div>
      <strong>{title}</strong><br />{text}
      {#if answeredBy}<br /><span class="by" data-answered-by>{answeredBy}</span>{/if}
    </div>
  </div>
  <div class="actions">
    <button
      type="button"
      class="bava-icon-button copy"
      aria-label={t('chat.error.copy')}
      title={t('chat.error.copy')}
      onclick={() => onCopy([title, text, answeredBy].filter(Boolean).join('\n'))}><ToolIcon id="copy" size="sm" /></button>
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

  .by {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-muted);
  }

  /* Copy sits apart, at the start; the actions that act stay at the end. */
  .copy {
    margin-right: auto;
  }

  .actions {
    display: flex;
    gap: var(--space-2);
    justify-content: flex-end;
  }
</style>
