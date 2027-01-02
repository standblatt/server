<script lang="ts">
	import { pageOf, podium, points, rankingPage } from '#lib/format';
	import { t } from 'lingui-for-svelte/macro';
	import type { Snippet } from 'svelte';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import type { ClassificationRanking } from '#lib/api';
	import { ageCategoryShort } from '#lib/categories';
	import * as Table from '#lib/components/ui/table';
	import Pager from '#lib/Pager.svelte';
	import RemoteBadge from '#lib/RemoteBadge.svelte';

	let {
		ranking,
		cl,
		large = false,
		paged = true,
		filter = '',
		collapsible = false,
		own,
		page = $bindable(0),
		actions
	}: {
		ranking: ClassificationRanking;
		/** The class shown: all its matching lines, which the table pages itself, or the page of them that the server returned. */
		cl: ClassificationRanking['classes'][number];
		large?: boolean;
		/** Off to show every line on one page. */
		paged?: boolean;
		/** The search the lines match already; opens a collapsed ranking. */
		filter?: string;
		collapsible?: boolean;
		own?: number;
		page?: number;
		actions?: Snippet;
	} = $props();
	const all = $derived([...cl.lines, ...cl.unranked]);
	const lines = $derived(paged && all.length === cl.matches ? pageOf(all, page, rankingPage) : all);
	const years = $derived(all.some((l) => l.birthYear));
	let open = $state(false);
	const toggle = $derived(collapsible && !filter);
	const title = $derived(cl.name ? `${ranking.name} – ${cl.name}` : ranking.name);
	const shown = $derived(!toggle || open);
</script>

<section class="overflow-hidden rounded-lg border bg-card" aria-label={$t`Classification ${title}`}>
	<div class="relative flex flex-wrap items-center gap-x-3 gap-y-2 py-2.5 pl-4 {toggle ? 'pr-11' : 'pr-4'} {shown ? 'border-b' : ''}">
		<h2 class="font-semibold {large ? 'text-lg' : 'text-sm'}">
			{#if toggle}<button type="button" class="text-left after:absolute after:inset-0" aria-expanded={shown} onclick={() => (open = !open)}>{title}</button>{:else}{title}{/if}
		</h2>
		<span class="text-muted-foreground {large ? 'text-sm' : 'text-xs'}">{ranking.parts.map((p) => (p.count > 1 ? `${p.title} ×${p.count}` : p.title)).join(' + ')}{#if all.some((l) => l.remote)}<RemoteBadge legend />{/if}</span>
		{#if toggle}<ChevronDown class="absolute top-1/2 right-4 size-5 -translate-y-1/2 text-muted-foreground transition-transform {shown ? 'rotate-180' : ''}" />{/if}
		{#if actions}<div class="ml-auto">{@render actions()}</div>{/if}
	</div>
	{#if shown}
	<Table.Root class="tabular-nums {large ? 'text-sm [&_td]:py-1.5' : ''}">
		<Table.Header>
			<Table.Row>
				<Table.Head class="w-14">{$t`Rank`}</Table.Head>
				<Table.Head>{$t`Name`}</Table.Head>
				{#if years}<Table.Head class="hidden sm:table-cell">{$t`Year`}</Table.Head>{/if}
				<Table.Head class="hidden sm:table-cell">{$t`Cat.`}</Table.Head>
				<Table.Head class="hidden sm:table-cell">{$t`Club`}</Table.Head>
				{#each ranking.parts as p (p.programmeId)}<Table.Head class="hidden text-right sm:table-cell">{p.title}</Table.Head>{/each}
				<Table.Head class="text-right">{$t`Total`}</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each lines as l (l.shooterId)}
				<Table.Row class="{l.rank ? '' : 'text-muted-foreground'} {l.shooterId === own ? 'bg-amber-400/20' : ''}" aria-current={l.shooterId === own || undefined}>
					<Table.Cell>
						{#if l.rank}<span class="inline-flex {large ? 'size-6' : 'size-7'} items-center justify-center rounded-full font-semibold {podium[l.rank - 1] ?? 'text-muted-foreground'}">{l.rank}</span>
						{:else}<span title={$t`Not all counting results yet`}>–</span>{/if}
					</Table.Cell>
					<Table.Cell class="max-sm:whitespace-normal sm:whitespace-nowrap">
						<span class="font-semibold">{l.lastname}</span> {l.firstname}{#if l.remote}<RemoteBadge />{/if}
						<div class="text-xs text-muted-foreground sm:hidden">{[l.birthYear, ageCategoryShort[l.category], l.club].filter(Boolean).join(' · ')}</div>
					</Table.Cell>
					{#if years}<Table.Cell class="hidden sm:table-cell">{l.birthYear || '–'}</Table.Cell>{/if}
					<Table.Cell class="hidden sm:table-cell">{ageCategoryShort[l.category]}</Table.Cell>
					<Table.Cell class="hidden max-w-48 truncate sm:table-cell">{l.club}</Table.Cell>
					{#each l.parts as p, i (i)}
						<Table.Cell class="hidden text-right sm:table-cell {p.counted ? '' : 'text-muted-foreground line-through'}">{p.points !== undefined ? points(p.points) : '–'}</Table.Cell>
					{/each}
					<Table.Cell class="text-right font-semibold">{points(l.total)}</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row><Table.Cell colspan={6 + ranking.parts.length} class="py-8 text-center text-muted-foreground">{$t`No results yet.`}</Table.Cell></Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
	{#if paged}<Pager bind:page total={cl.matches} size={rankingPage} controls={!large} />{/if}
	{/if}
</section>
