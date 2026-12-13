<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { untrack } from 'svelte';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { toast } from 'svelte-sonner';
	import * as NativeSelect from '#lib/components/ui/native-select';
	import FormError from '#lib/FormError.svelte';
	import FormField from '#lib/FormField.svelte';
	import { Input } from '#lib/components/ui/input';
	import { formatAmounts, parseAmounts } from '#lib/format';
	import { clubsQuery, updateEvent } from '#lib/tenant';
	import type { EventProps } from '..';

	let { tenantId, event }: EventProps = $props();
	const queryClient = useQueryClient();
	const clubs = clubsQuery(() => tenantId);

	/** Saves the club that takes part out of competition (0 = none). */
	async function save(id: number) {
		await updateEvent(queryClient, tenantId, event, { settings: { ...event.settings, excludedClubId: id || undefined } });
		toast.success($t`Event saved`);
	}

	let prizes = $state(untrack(() => formatAmounts(event.settings.clubCompetitionPrizes)));
	let prizesError = $state('');

	/** Saves the prize money per rank of the club competition. */
	async function savePrizes() {
		const money = parseAmounts(prizes);
		prizesError = money ? '' : $t`Enter the amounts as numbers, e.g. 20 / 10 / 5.`;
		if (!money) return;
		await updateEvent(queryClient, tenantId, event, { settings: { ...event.settings, clubCompetitionPrizes: money.length ? money : undefined } });
		toast.success($t`Event saved`);
	}
</script>

<FormField label={$t`Club excluded from the club competition`}>
	<NativeSelect.Root class="w-full" value={event.settings.excludedClubId ?? 0} onchange={(e) => save(Number(e.currentTarget.value))}>
		<NativeSelect.Option value={0}>{$t`none`}</NativeSelect.Option>
		{#each clubs.data ?? [] as c (c.id)}<NativeSelect.Option value={c.id}>{c.name}</NativeSelect.Option>{/each}
	</NativeSelect.Root>
</FormField>

<FormField label={$t`Prize money per rank`} hint={$t`From rank 1 on, e.g. 40 / 30 / 20; empty for none.`}>
	<Input bind:value={prizes} placeholder="40 / 30 / 20" onchange={savePrizes} />
</FormField>
<FormError message={prizesError} />
