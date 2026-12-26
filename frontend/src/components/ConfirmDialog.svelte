<script lang="ts">
  /**
   * A question with a fixed set of answers, and optionally the files it is
   * about, and one switch that changes what the answer does (off until turned
   * on), with its warning.
   *
   * Presentational: it shows the options and reports the one chosen. What the
   * question means, and what happens next, belongs to the caller.
   */
  import Dialog from './Dialog.svelte';
  import Toggle from './Toggle.svelte';

  type Option = {
    value: string;
    label: string;
    /**
     * `primary`: the action a user should reach for, drawn with the accent;
     * `danger`: one that cannot be undone, drawn in the danger colour.
     */
    tone?: 'primary' | 'danger';
  };

  type Props = {
    open: boolean;
    title: string;
    body: string;
    options: Option[];
    /** The files the question is about, each by its whole path; `label` names the list. */
    files?: { label: string; paths: string[] };
    /** A switch shown under the question, off at first; `hint` says what turning it on costs. */
    check?: { label: string; hint?: string };
    /** The answer, with whether the switch was on. */
    onChoose: (value: string, checked: boolean) => void;
  };

  let { open = $bindable(), title, body, options, files, check, onChoose }: Props = $props();

  let checked = $state(false);
</script>

<Dialog
  bind:open
  {title}
  variant="alert"
  onOpenChange={(next) => {
    // Dismissing (escape, a backdrop click) is a cancel, never an accident.
    if (!next) onChoose('cancel', false);
  }}
>
  <p class="body">{body}</p>
  {#if files}
    <!-- It scrolls when long, so it takes the keys to be scrolled by them. -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div class="files" role="group" aria-label={files.label} tabindex="0">
      <ul>
        {#each files.paths as path (path)}
          <li>{path}</li>
        {/each}
      </ul>
    </div>
  {/if}
  {#if check}
    <div class="check">
      <Toggle label={check.label} {checked} onChange={(next) => (checked = next)} />
      {#if check.hint}<p class="hint">{check.hint}</p>{/if}
    </div>
  {/if}
  <div class="options">
    {#each options as option (option.value)}
      <button
        type="button"
        class="bava-button"
        class:primary={option.tone === 'primary'}
        class:danger={option.tone === 'danger'}
        onclick={() => onChoose(option.value, check !== undefined && checked)}
      >
        {option.label}
      </button>
    {/each}
  </div>
</Dialog>

<style>
  .check {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    max-width: 44ch;
  }

  .hint {
    margin: 0;
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  .body {
    margin: 0;
    max-width: 44ch;
    font-size: var(--text-body);
    color: var(--color-text-secondary);
  }

  /*
   * Each path whole, wrapped rather than cut: where a file is, is what is
   * asked about. As wide as the question, never widening the dialog.
   */
  .files {
    box-sizing: border-box;
    width: 0;
    min-width: 100%;
    padding: var(--size-field-padding) var(--space-3);
    overflow: auto;
    font-family: var(--font-data);
    font-size: var(--text-note);
    color: var(--color-text-primary);
    background: var(--color-surface-sunken);
    border-radius: var(--radius-md);
  }

  .files:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
  }

  .files ul {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
    overflow-wrap: anywhere;
  }

  .options {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
