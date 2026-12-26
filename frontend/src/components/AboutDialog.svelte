<script lang="ts">
  /** About bava: the mark, what it is, its version and its licence. */
  import Dialog from './Dialog.svelte';
  import Mark from './Mark.svelte';
  import { t } from '../i18n/t';

  type Props = {
    open: boolean;
    /** The release this is a build of; nothing is shown until it is known. */
    version: string;
    onOpenChange: (open: boolean) => void;
    /** Shows the licences of bava and of what it is built with. */
    onLicences: () => void;
  };

  let { open = $bindable(), version, onOpenChange, onLicences }: Props = $props();

  const note = $derived([version && t('about.version').replace('{version}', version), t('about.licence')].filter(Boolean).join(' · '));
</script>

<Dialog bind:open title={t('about.title')} variant="alert" align="center" size="about" {onOpenChange}>
  {#snippet leading()}
    <Mark size="about" />
  {/snippet}
  <div class="about">
    <p class="tagline">{t('about.tagline')}</p>
    <p class="note">{note}</p>
    <div class="buttons">
      <button type="button" class="bava-button ghost" onclick={onLicences}>{t('about.licences')}</button>
      <button type="button" class="bava-button" data-autofocus onclick={() => onOpenChange(false)}>{t('about.close')}</button>
    </div>
  </div>
</Dialog>

<style>
  .about {
    display: contents;
  }

  .tagline,
  .note {
    margin: 0;
    text-align: center;
  }

  .tagline {
    font-size: var(--text-body);
    color: var(--color-text-secondary);
  }

  .note {
    font-size: var(--text-note);
    color: var(--color-text-muted);
  }

  .buttons {
    display: flex;
    gap: var(--space-2);
    align-self: center;
    margin-top: var(--space-2);
  }
</style>
