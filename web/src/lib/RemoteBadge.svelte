<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { Badge } from './components/ui/badge';

	/** `legend` writes the explanation next to the letter, for a table that shows the badge. */
	let { legend = false }: { legend?: boolean } = $props();
</script>

<span class="relative ml-1 inline-flex items-center gap-1 align-middle whitespace-nowrap">
	<Badge variant="secondary" class="size-5 rounded border-border px-0 font-semibold" title={$t`Remote = shot elsewhere`} aria-hidden="true">R</Badge>
	{#if legend}{$t`Remote = shot elsewhere`}{:else}<span class="sr-only">{$t`remote`}</span>{/if}
</span>
