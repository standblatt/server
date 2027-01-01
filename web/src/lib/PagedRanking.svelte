<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { api, call } from './api';
	import { rankingPage } from './format';
	import RankingTable from './RankingTable.svelte';
	import { keys } from './tenant';

	let { tenantId, eventId, ranking, filter = '', actions }: { tenantId: number; eventId: number } & Pick<ComponentProps<typeof RankingTable>, 'ranking' | 'filter' | 'actions'> = $props();
	let page = $state(0);
	const programme = $derived(ranking.programmeId);
	/** The first page comes with the ranking; the others are loaded one by one. */
	const other = createQuery(() => ({
		queryKey: [...keys.rankings(tenantId, eventId), programme, filter, page],
		queryFn: () =>
			call(api.GET('/api/tenants/{tenantId}/events/{eventId}/rankings', { params: { path: { tenantId, eventId }, query: { programme, q: filter, limit: rankingPage, offset: page * rankingPage } } })),
		enabled: page > 0,
		placeholderData: keepPreviousData
	}));
</script>

<RankingTable ranking={(page > 0 && other.data?.[0]) || ranking} {filter} {actions} bind:page />
