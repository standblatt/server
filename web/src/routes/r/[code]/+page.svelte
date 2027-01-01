<script lang="ts">
	import { plural, t } from 'lingui-for-svelte/macro';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import ExternalLink from '@lucide/svelte/icons/external-link';
	import { api, ApiError, call } from '#lib/api';
	import { Badge } from '#lib/components/ui/badge';
	import { Button } from '#lib/components/ui/button';
	import { Input } from '#lib/components/ui/input';
	import { formatDays, matchesLine, podium, points } from '#lib/format';
	import { ageCategoryLabel } from '#lib/labels';
	import { setLocale } from '#lib/locale.svelte';
	import ClassificationTable from '#lib/modules/classifications/ClassificationTable.svelte';
	import PublicShell from '#lib/PublicShell.svelte';
	import RankingTable from '#lib/RankingTable.svelte';

	const code = $derived(page.params.code ?? '');
	let localized = false;
	const ranking = createQuery(() => ({
		queryKey: ['public-ranking', code],
		queryFn: async () => {
			const r = await call(api.GET('/api/public-ranking/{code}', { params: { path: { code } } }));
			if (!localized) await setLocale(r.locale, false);
			localized = true;
			return r;
		},
		refetchInterval: (q) => (q.state.data?.final ? false : 15_000)
	}));

	let search = $state('');
	const filter = $derived(search.trim());
	const own = $derived.by(() => {
		const r = ranking.data;
		if (!r) return [];
		return [
			...r.rankings.flatMap((p) =>
				p.lines.filter((l) => r.entryIds.includes(l.entryId)).map((l) => ({ key: `p${p.programmeId}`, title: p.title, rank: l.rank, of: p.lines.length, total: l.total }))
			),
			...r.classifications.flatMap((c) =>
				c.classes.flatMap((cl) =>
					cl.lines
						.filter((l) => l.shooterId === r.shooterId)
						.map((l) => ({ key: `c${c.id}-${cl.name}`, title: cl.name ? `${c.name} – ${cl.name}` : c.name, rank: l.rank, of: cl.lines.length, total: l.total }))
				)
			)
		];
	});
	/** The lines that match the search. */
	const matching = <T extends Parameters<typeof matchesLine>[0]>(lines: T[]) => (filter ? lines.filter((l) => matchesLine(l, filter)) : lines);
	const rankings = $derived(
		(ranking.data?.rankings ?? [])
			.map((r) => {
				const lines = matching(r.lines);
				return { ...r, lines, matches: lines.length };
			})
			.filter((r) => !filter || r.matches)
	);
	const classifications = $derived(
		(ranking.data?.classifications ?? []).flatMap((c) =>
			c.classes
				.map((cl) => {
					const lines = matching(cl.lines);
					const unranked = matching(cl.unranked);
					return { c, cl: { ...cl, lines, unranked, matches: lines.length + unranked.length } };
				})
				.filter(({ cl }) => !filter || cl.matches)
		)
	);
</script>

<svelte:head><title>{ranking.data ? $t`${ranking.data.event} – Rankings` : $t`Rankings`}</title></svelte:head>

<PublicShell wide>
	{#if ranking.data}
		{const r = $derived(ranking.data)}
		<header class="grid gap-1">
			<p class="text-sm text-muted-foreground">{r.organizer}</p>
			<h1 class="text-2xl font-semibold">{r.event}</h1>
			<p class="text-muted-foreground">{formatDays(r.days)}</p>
			<div class="mt-2 flex flex-wrap items-center gap-3">
				<Badge variant="outline" class="px-3 py-1 text-sm {r.final ? 'border-emerald-500/50 text-emerald-700 dark:text-emerald-400' : 'border-amber-500/60 text-amber-700 dark:text-amber-400'}" role="status">
					{r.final ? $t`Final ranking` : $t`Provisional ranking`}
				</Badge>
				{#if !r.final}<span class="text-sm text-muted-foreground">{$t`The event is still running, ranks can change.`}</span>{/if}
			</div>
			{#if r.url}
				<Button href={r.url} target="_blank" rel="noopener noreferrer" class="mt-3 h-auto max-w-full justify-self-start py-2 whitespace-normal"><ExternalLink />{$t`Official ranking on the club's website`}</Button>
			{/if}
		</header>

		{#if own.length}
			<section aria-labelledby="own-ranks" class="overflow-hidden rounded-xl border bg-card shadow-md sm:max-w-xl">
				<div class="bg-brand-900 px-5 py-4 text-white">
					<h2 id="own-ranks" class="text-sm font-semibold text-amber-400">{own.length === 1 ? $t`Your rank` : $t`Your ranks`}</h2>
					<p class="text-2xl font-bold break-words">{r.firstname} {r.lastname}</p>
					<p class="text-sm text-white/70">{[r.licenseNumber && $t`License ${r.licenseNumber}`, $t(ageCategoryLabel(r.ageCategory))].filter(Boolean).join(' · ')}</p>
				</div>
				<ul class="divide-y">
					{#each own as o (o.key)}
						<li class="flex items-center gap-4 px-5 py-4">
							<span class="flex size-12 shrink-0 items-center justify-center rounded-full text-xl font-semibold tabular-nums {podium[o.rank - 1] ?? 'bg-muted'}">{o.rank}</span>
							<div class="min-w-0">
								<p class="font-medium break-words">{o.title}</p>
								<p class="text-sm text-muted-foreground">{$plural(o.of, { one: 'of # shooter', other: 'of # shooters' })} · {$t`${points(o.total)} points`}</p>
							</div>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		<Input class="bg-card sm:max-w-sm" type="search" placeholder={$t`Name or club`} aria-label={$t`Filter rankings`} bind:value={search} />
		{#each rankings as p (p.programmeId)}<RankingTable ranking={p} {filter} own={r.entryIds} />{/each}
		{#each classifications as { c, cl } (`${c.id}|${cl.name}`)}<ClassificationTable ranking={c} {cl} {filter} own={r.shooterId} />{/each}
		{#if !rankings.length && !classifications.length}
			<p class="text-muted-foreground">{filter ? $t`No shooter found.` : $t`No results yet.`}</p>
		{/if}
	{:else if ranking.error}
		<p class="rounded-lg border border-dashed p-6 text-center text-muted-foreground" role="alert">
			{ranking.error instanceof ApiError && ranking.error.status === 404 ? $t`This ranking is not available (anymore). Ask the organizer.` : ranking.error.message}
		</p>
	{:else}
		<p class="text-muted-foreground">{$t`Loading …`}</p>
	{/if}
</PublicShell>
