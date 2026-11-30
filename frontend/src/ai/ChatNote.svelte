<script lang="ts">
  /**
   * A quiet line between hairlines for what happened to the chat itself:
   * stopped, the step limit, older messages summarised, a picture left out,
   * a diagram being checked. Nothing is dropped silently.
   *
   * Presentational: the caller supplies the note's code and its words.
   */
  import { messages, type MessageKey } from '../i18n/messages';
  import { t } from '../i18n/t';

  type Props = { note: string; args?: string[] };

  let { note, args = [] }: Props = $props();

  const text = $derived.by(() => {
    const key = `chat.note.${note}`;
    if (!Object.hasOwn(messages, key)) return note;
    const words = t(key as MessageKey);
    if (note === 'pictureLeftOut') return words.replace('{picture}', args[0] ?? '').replace('{model}', args[1] ?? '');
    if (note === 'diagramBroken') return words.replace('{error}', args[0] ?? '');
    return words;
  });
</script>

<div class="note" data-chat-note={note}>{text}</div>

<style>
  .note {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) 0;
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-muted);
    text-align: center;
  }

  .note::before,
  .note::after {
    content: '';
    flex: 1;
    min-width: var(--space-4);
    border-top: var(--border-width) solid var(--color-border-subtle);
  }
</style>
