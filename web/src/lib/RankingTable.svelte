<script lang="ts">
	import { pageOf, podium, points, rankingPage } from '#lib/format';
	import { plural, t } from 'lingui-for-svelte/macro';
	import type { Snippet } from 'svelte';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import type { ProgrammeRanking } from './api';
	import { ageCategoryShort } from './categories';
	import * as Table from './components/ui/table';
	import Pager from './Pager.svelte';
	import RemoteBadge from './RemoteBadge.svelte';

	let {
		ranking,
		large = false,
		paged = true,
		filter = '',
		collapsible = false,
		own = [],
		page = $bindable(0),
		actions
	}: {
		/** All matching lines, which the table pages itself, or the page of them that the server returned. */
		ranking: ProgrammeRanking;
		large?: boolean;
		/** Off to show every line on one page. */
		paged?: boolean;
		/** The search the lines match already; opens a collapsed ranking. */
		filter?: string;
		collapsible?: boolean;
		own?: number[];
		page?: number;
		actions?: Snippet;
	} = $props();
	const lines = $derived(paged && ranking.lines.length === ranking.matches ? pageOf(ranking.lines, page, rankingPage) : ranking.lines);
	const years = $derived(ranking.lines.some((l) => l.birthYear));
	let open = $state(false);
	const toggle = $derived(collapsible && !filter);
	const shown = $derived(!toggle || open);

</script>

<section class="overflow-hidden rounded-lg border bg-card" aria-label={$t`Ranking ${ranking.title}`}>
	<div class="relative flex flex-wrap items-center gap-x-3 gap-y-2 py-2.5 pl-4 {toggle ? 'pr-11' : 'pr-4'} {shown ? 'border-b' : ''}">
		<h2 class="font-semibold {large ? 'text-lg' : 'text-sm'}">
			{#if toggle}<button type="button" class="text-left after:absolute after:inset-0" aria-expanded={shown} onclick={() => (open = !open)}>{ranking.title}</button>{:else}{ranking.title}{/if}
		</h2>
		<span class="text-muted-foreground {large ? 'text-sm' : 'text-xs'}">{$t`${ranking.shots} shots`} · {$plural(Number(ranking.count), { one: '# shooter', other: '# shooters' })}{#if ranking.lines.some((l) => l.remote)}<RemoteBadge legend />{/if}</span>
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
				{#each Array(ranking.seriesCount) as _, i (i)}<Table.Head class="hidden sm:table-cell text-right">{$t`S${i + 1}`}</Table.Head>{/each}
				{#if ranking.multiplier}<Table.Head class="text-right" title={$t`Multiplier`}>×</Table.Head>{/if}
				<Table.Head class="text-right">{$t`Total`}</Table.Head>
				{#if ranking.repeatable}<Table.Head class="text-right" title={$t`Counting attempt of the shooter's attempts`}>{$t`Attempt`}</Table.Head>{/if}
				{#if ranking.tracksMouches}<Table.Head class="text-right">{$t({ message: "M", comment: "Column header: mouches" })}</Table.Head>{/if}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each lines as l (l.entryId)}
				<Table.Row class={own.includes(l.entryId) ? 'bg-amber-400/20' : ''} aria-current={own.includes(l.entryId) || undefined}>
					<Table.Cell>
						<span class="inline-flex {large ? 'size-6' : 'size-7'} items-center justify-center rounded-full font-semibold {podium[l.rank - 1] ?? 'text-muted-foreground'}">{l.rank}</span>
					</Table.Cell>
					<Table.Cell class="max-sm:whitespace-normal sm:whitespace-nowrap">
						<span class="font-semibold">{l.lastname}</span> {l.firstname}{#if l.remote}<RemoteBadge />{/if}
						<div class="text-xs text-muted-foreground sm:hidden">{[l.birthYear, ageCategoryShort[l.category], l.club].filter(Boolean).join(' · ')}</div>
					</Table.Cell>
					{#if years}<Table.Cell class="hidden sm:table-cell">{l.birthYear || '–'}</Table.Cell>{/if}
					<Table.Cell class="hidden sm:table-cell">{ageCategoryShort[l.category]}</Table.Cell>
					<Table.Cell class="hidden sm:table-cell max-w-48 truncate">{l.club}</Table.Cell>
					{#each Array(ranking.seriesCount) as _, i (i)}<Table.Cell class="hidden sm:table-cell text-right text-muted-foreground">{l.series[i] !== undefined ? points(l.series[i]) : '–'}</Table.Cell>{/each}
					{#if ranking.multiplier}<Table.Cell class="text-right text-muted-foreground">{l.multiplier ?? '–'}</Table.Cell>{/if}
					<Table.Cell class="text-right font-semibold">{points(l.total)}</Table.Cell>
					{#if ranking.repeatable}<Table.Cell class="text-right text-muted-foreground" data-testid="attempt">{l.attempt}/{l.attempts}</Table.Cell>{/if}
					{#if ranking.tracksMouches}<Table.Cell class="text-right">{l.mouches}</Table.Cell>{/if}
				</Table.Row>
			{:else}
				<Table.Row><Table.Cell colspan={7 + ranking.seriesCount} class="py-8 text-center text-muted-foreground">{$t`No results yet.`}</Table.Cell></Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
	{#if paged}<Pager bind:page total={ranking.matches} size={rankingPage} controls={!large} />{/if}
	{/if}
</section>
