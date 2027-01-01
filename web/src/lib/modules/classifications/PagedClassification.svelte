<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { api, call } from '#lib/api';
	import { rankingPage } from '#lib/format';
	import { keys } from '#lib/tenant';
	import ClassificationTable from './ClassificationTable.svelte';

	let {
		tenantId,
		eventId,
		ranking,
		cl,
		filter = '',
		actions
	}: { tenantId: number; eventId: number } & Pick<ComponentProps<typeof ClassificationTable>, 'ranking' | 'cl' | 'filter' | 'actions'> = $props();
	let page = $state(0);
	/** The first page comes with the classification; the others are loaded one by one. */
	const other = createQuery(() => ({
		queryKey: [...keys.classificationRankings(tenantId, eventId), ranking.id, filter, page],
		queryFn: () =>
			call(
				api.GET('/api/tenants/{tenantId}/events/{eventId}/classification-rankings', {
					params: { path: { tenantId, eventId }, query: { classification: ranking.id, q: filter, limit: rankingPage, offset: page * rankingPage } }
				})
			),
		enabled: page > 0,
		placeholderData: keepPreviousData
	}));
	const shown = $derived((page > 0 && other.data?.[0]?.classes.find((x) => x.name === cl.name)) || cl);
</script>

<ClassificationTable {ranking} cl={shown} {filter} {actions} bind:page />
