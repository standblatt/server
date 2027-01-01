<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { page } from '$app/state';
	import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { api, call } from '#lib/api';
	import FileSpreadsheet from '@lucide/svelte/icons/file-spreadsheet';
	import FileText from '@lucide/svelte/icons/file-text';
	import Search from '@lucide/svelte/icons/search';
	import { Button } from '#lib/components/ui/button';
	import { Input } from '#lib/components/ui/input';
	import { rankingPage } from '#lib/format';
	import PageHeader from '#lib/PageHeader.svelte';
	import { pdfClick } from '#lib/print';
	import ModuleSlot from '#lib/modules/ModuleSlot.svelte';
	import { enabled, has } from '#lib/modules';
	import PagedRanking from '#lib/PagedRanking.svelte';
	import CertificatesButton from '#lib/forms/CertificatesButton.svelte';
	import { can, membershipOf, meQuery } from '#lib/me';
	import { eventQuery, keys } from '#lib/tenant';

	const tenantId = $derived(Number(page.params.tenantId));
	const eventId = $derived(Number(page.params.eventId));
	let filter = $state('');
	let q = $state('');
	let timer: ReturnType<typeof setTimeout>;
	/** Debounces the search input. */
	function onInput() {
		clearTimeout(timer);
		timer = setTimeout(() => (q = filter.trim()), 250);
	}
	const rankings = createQuery(() => ({
		queryKey: [...keys.rankings(tenantId, eventId), q],
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/rankings', { params: { path: { tenantId, eventId }, query: { q, limit: rankingPage } } })),
		placeholderData: keepPreviousData
	}));
	const event = eventQuery(
		() => tenantId,
		() => eventId
	);
	const me = meQuery();
	const reports = $derived(can(membershipOf(me.data, tenantId), 'reports.view'));
	const shown = $derived((rankings.data ?? []).filter((r) => !q || r.matches));
</script>

<PageHeader help="user-guide/rankings-kiosk" title={$t`Rankings`} description={$t`Live rankings per programme, ranked by the SSV rules.`} />

{#if rankings.data}
	<div class="relative mb-4 w-full sm:max-w-sm">
		<Search class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
		<Input class="pl-8" type="search" placeholder={$t`Name or club`} aria-label={$t`Filter rankings`} bind:value={filter} oninput={onInput} onkeydown={(e: KeyboardEvent) => e.key === 'Escape' && (filter = q = '')} />
	</div>
	<div class="grid gap-4 *:min-w-0 2xl:grid-cols-2">
		{#each shown as r (`${r.programmeId}|${q}`)}
			<PagedRanking {tenantId} {eventId} ranking={r} filter={q}>
				{#snippet actions()}
					<div class="flex items-center gap-2">
						{#if has(event.data, 'kiosk') && !r.public}<span class="rounded-full border px-2 py-0.5 text-xs text-muted-foreground" title={$t`Not shown on kiosk displays`}>{$t`not on kiosk`}</span>{/if}
						{#if event.data}<CertificatesButton {tenantId} event={event.data} title={r.title} programmeId={r.programmeId} />{/if}
						<Button size="sm" variant="outline" href="/api/tenants/{tenantId}/programmes/{r.programmeId}/ranking" target="_blank" onclick={pdfClick}><FileText />PDF</Button>
						{#if reports}<Button size="sm" variant="outline" href="/api/tenants/{tenantId}/programmes/{r.programmeId}/ranking.csv"><FileSpreadsheet />CSV</Button>{/if}
					</div>
				{/snippet}
			</PagedRanking>
		{:else}
			<p class="text-sm text-muted-foreground">{q ? $t`No shooter found.` : $t`This event has no programmes yet.`}</p>
		{/each}
		{#if event.data}
			{#each enabled(event.data) as m (m.key)}
				{#if m.rankingsSections}<ModuleSlot load={m.rankingsSections} props={{ tenantId, event: event.data, filter: q }} />{/if}
			{/each}
		{/if}
	</div>
{:else if rankings.error}
	<p class="text-sm text-destructive">{rankings.error.message}</p>
{/if}
