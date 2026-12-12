<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { Input } from '#lib/components/ui/input';
	import { Switch } from '#lib/components/ui/switch';
	import FormField from '#lib/FormField.svelte';
	import Section from '#lib/programme/Section.svelte';
	import type { ProgrammeProps } from '..';

	let { draft, locked }: ProgrammeProps = $props();
</script>

<Section title={$t`Multiplier`} hint={$t`Every shooter gets a whole-number factor, the same for all their attempts; the total is the points times the factor. It cannot change once shooters are registered.`}>
	<div class="grid items-end gap-4 sm:grid-cols-3">
		<label class="flex h-9 items-center gap-2 text-sm"><Switch bind:checked={draft.multiplied} disabled={locked} />{$t`Multiply the total`}</label>
		{#if draft.multiplied}
			<FormField label={$t`Lowest factor`}>
				<Input type="number" min="1" max="1000" bind:value={draft.multiplierMin} disabled={locked} />
			</FormField>
			<FormField label={$t`Highest factor`}>
				<Input type="number" min="1" max="1000" bind:value={draft.multiplierMax} disabled={locked} />
			</FormField>
		{/if}
	</div>
</Section>
