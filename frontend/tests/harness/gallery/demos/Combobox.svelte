<script lang="ts">
  import Combobox from '../../../../src/components/Combobox.svelte';
  import Cell from '../Cell.svelte';

  const options = ['gemini-3.8-flash', 'gemini-3.6-flash', 'gemini-3.5-flash-lite', 'gemini-pro'].map((m) => ({ value: m, label: m }));

  const cells: { name: string; force?: 'hover' | 'focus' }[] = [
    { name: 'rest' },
    { name: 'its button hovered', force: 'hover' },
    { name: 'focused', force: 'focus' },
  ];
  const values = $state<string[]>(cells.map(() => 'gemini-3.8-flash'));
</script>

{#each cells as each, index (each.name)}
  <Cell name={each.name} width="20rem" force={each.force} target={each.force === 'hover' ? '.bava-combobox-trigger' : each.force ? '.bava-combobox-input' : undefined}>
    <Combobox label="Model" value={values[index]} {options} onValueChange={(next) => (values[index] = next)} />
  </Cell>
{/each}
