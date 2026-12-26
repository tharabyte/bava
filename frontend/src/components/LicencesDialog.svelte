<script lang="ts">
  /**
   * The licences of bava and of everything built into it, as one text to
   * scroll. Presentational: the caller reads the text.
   */
  import Dialog from './Dialog.svelte';
  import { t } from '../i18n/t';

  type Props = {
    open: boolean;
    text: string;
    onOpenChange: (open: boolean) => void;
  };

  let { open = $bindable(), text, onOpenChange }: Props = $props();
</script>

<Dialog bind:open title={t('licences.title')} subtitle={t('licences.subtitle')} size="shortcuts" flush closable unmountWhenClosed {onOpenChange}>
  <!-- Focusable, so the keys scroll it: there is nothing inside to focus. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="licences" role="region" aria-label={t('licences.title')} tabindex="0" data-licences><pre>{text}</pre></div>
</Dialog>

<style>
  .licences {
    box-sizing: border-box;
    height: 100%;
    padding: var(--space-5) var(--space-6);
    overflow-y: auto;
  }

  .licences:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: calc(-1 * var(--focus-ring-width));
  }

  pre {
    margin: 0;
    font-family: var(--font-mono);
    font-size: var(--text-note);
    line-height: var(--leading-code);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    color: var(--color-text-secondary);
    user-select: text;
  }
</style>
