<script lang="ts">
  /**
   * Under "Stopped at 20 steps": Continue, which allows as many steps
   * again, and what waiting means for the pages the reply holds.
   *
   * Presentational: the caller carries the reply on.
   */
  import { t } from '../i18n/t';

  type Props = { onContinue: () => void };

  let { onContinue }: Props = $props();
</script>

<div class="continue" data-chat-continue>
  <button type="button" class="bava-button" onclick={onContinue}>{t('chat.continue')}</button>
  <p class="hint">{t('chat.continue.hint')}</p>
</div>

<style>
  .continue {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
  }

  .hint {
    margin: 0;
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-muted);
    text-align: center;
  }
</style>
