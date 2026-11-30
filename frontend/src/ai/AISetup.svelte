<script lang="ts">
  /**
   * What the AI pane shows before anything is set up: the three ways in,
   * then Open AI settings.
   *
   * Presentational: the caller handles opening AI settings.
   */
  import ToolIcon from '../components/ToolIcon.svelte';
  import { t } from '../i18n/t';

  type Props = { onOpenSettings: () => void };

  let { onOpenSettings }: Props = $props();

  const ways = [
    { icon: 'plug', title: t('chat.setup.agent'), hint: t('chat.setup.agent.hint') },
    { icon: 'monitor', title: t('chat.setup.local'), hint: t('chat.setup.local.hint') },
    { icon: 'cloud', title: t('chat.setup.online'), hint: t('chat.setup.online.hint') },
  ] as const;
</script>

<div class="setup" data-ai-setup>
  <div class="lead">
    <span class="mark" aria-hidden="true"><ToolIcon id="ai" size="md" /></span>
    <div class="title">{t('chat.setup.title')}</div>
    <p class="hint">{t('chat.setup.lead')}</p>
  </div>
  {#each ways as way (way.title)}
    <div class="way">
      <span class="ic" aria-hidden="true"><ToolIcon id={way.icon} size="sm" /></span>
      <div>
        <div class="t">{way.title}</div>
        <div class="d">{way.hint}</div>
      </div>
    </div>
  {/each}
  <div class="actions">
    <button type="button" class="bava-button primary" onclick={onOpenSettings}><ToolIcon id="settings" size="sm" />{t('agent.pane.openSettings')}</button>
  </div>
</div>

<style>
  .setup {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }

  .lead {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-2);
    padding-top: var(--space-4);
    text-align: center;
  }

  .mark {
    display: inline-flex;
    color: var(--color-text-muted);
  }

  .title {
    font-size: var(--text-title);
    font-weight: var(--weight-medium);
    color: var(--color-text-primary);
  }

  .hint {
    margin: 0 0 var(--space-2);
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-muted);
  }

  .way {
    display: flex;
    gap: var(--space-3);
    padding: var(--space-3);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-lg);
    background: var(--color-surface);
  }

  .ic {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: var(--space-8);
    height: var(--space-8);
    border-radius: var(--radius-md);
    background: var(--color-surface-sunken);
    color: var(--color-text-primary);
  }

  .t {
    font-weight: var(--weight-medium);
    color: var(--color-text-primary);
  }

  .d {
    margin-top: var(--space-half);
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-muted);
  }

  .actions {
    display: flex;
    justify-content: center;
    padding-top: var(--space-2);
  }
</style>
