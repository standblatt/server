<script lang="ts">
	import { pdfClick } from '#lib/print';
	import { plural, t } from 'lingui-for-svelte/macro';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { api, call } from '#lib/api';
	import FileSpreadsheet from '@lucide/svelte/icons/file-spreadsheet';
	import Download from '@lucide/svelte/icons/download';
	import FileText from '@lucide/svelte/icons/file-text';
	import { ageCategoryLabel } from '#lib/labels';
	import { chf, formatDate, programmeTitle } from '#lib/format';
	import { Button } from '#lib/components/ui/button';
	import * as Table from '#lib/components/ui/table';
	import PageHeader from '#lib/PageHeader.svelte';
	import PanelHead from '#lib/PanelHead.svelte';
	import DayColumns from '#lib/DayColumns.svelte';
	import ShareBar from '#lib/ShareBar.svelte';
	import CurveChart from '#lib/CurveChart.svelte';
	import HoursChart from '#lib/HoursChart.svelte';
	import Ring from '#lib/Ring.svelte';
	import * as NativeSelect from '#lib/components/ui/native-select';
	import ModuleSlot from '#lib/modules/ModuleSlot.svelte';
	import { enabled, has } from '#lib/modules';
	import { can, membershipOf, meQuery } from '#lib/me';
	import { eventQuery, keys, programmesQuery } from '#lib/tenant';

	const tenantId = $derived(Number(page.params.tenantId));
	const eventId = $derived(Number(page.params.eventId));
	const me = meQuery();
	const path = $derived({ params: { path: { tenantId, eventId } } });
	const stats = createQuery(() => ({
		queryKey: [...keys.reports(tenantId, eventId), 'statistics'],
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/statistics', path))
	}));
	const event = eventQuery(
		() => tenantId,
		() => eventId
	);
	const programmes = programmesQuery(
		() => tenantId,
		() => eventId
	);

	const reports = $derived([
		{ id: 'financial', label: $t`Financial report` },
		{ id: 'revenue', label: $t`Revenue by programme and age category` },
		{ id: 'club_participants', label: $t`Club participants` },
		...enabled(event.data).flatMap((m) => (m.reports ?? []).map((r) => ({ id: r.id, label: $t(r.label) })))
	]);
	/** Download URL of a report in the given format. */
	const reportUrl = (id: string, format: string) => `/api/tenants/${tenantId}/events/${eventId}/reports/${id}?format=${format}`;
	/** Key figures as [value, label] pairs. */
	const figures = (s: NonNullable<typeof stats.data>) => [
		[String(s.shooters), $t`shooters`],
		[String(s.registered + s.shooting + s.completed), $t`registrations`],
		[`${s.completionRate}%`, $t`completed`],
		[String(s.entries), $t`programmes sold`],
		[chf(s.revenue), $t`Revenue`],
		...(has(event.data, 'awards')
			? [
					[String(s.awards.reduce((n, a) => n + a.count, 0)), $t`awards`],
					[chf(s.awardsValue), $t`award value`]
				]
			: [])
	];

	/** Shooters and clubs in words, with the shooters left without the club excluded from the club competition. */
	function clubsHint(s: NonNullable<typeof stats.data>): string {
		const shooters = $plural(s.shooters, { one: '# shooter', other: '# shooters' });
		const clubs = $plural(s.clubs.filter((c) => c.clubId).length, { one: '# club', other: '# clubs' });
		const host = s.clubs.find((c) => c.excluded);
		return host ? $t`${shooters} from ${clubs}, ${s.shooters - host.shooters} without ${host.name}` : $t`${shooters} from ${clubs}`;
	}

	let chosenDay = $state('');
	let chosenProgramme = $state(0);
	const busyDays = $derived((stats.data?.days ?? []).filter((d) => d.hours.some((n) => n > 0)));
	const day = $derived(busyDays.find((d) => d.date === chosenDay) ?? busyDays.at(-1));
	const scored = $derived((stats.data?.programmes ?? []).filter((p) => new Set(p.totals).size > 1));
	const programme = $derived(scored.find((p) => p.programmeId === chosenProgramme) ?? scored.toSorted((a, b) => b.totals.length - a.totals.length)[0]);

	/** How many results fall into each range of points, with the average and the lowest wreath limit of the Elite. */
	const distribution = $derived.by(() => {
		if (!programme) return undefined;
		const totals = programme.totals;
		const spread = totals[totals.length - 1] - totals[0];
		const most = Math.min(16, Math.max(4, 2 * Math.sqrt(totals.length)));
		const width = [1, 2, 5, 10, 20, 50, 100].find((w) => spread / w <= most) ?? 200;
		const from = Math.max(0, Math.floor(totals[0] / width) - 1);
		const bins = Array<number>(Math.floor(totals[totals.length - 1] / width) - from + 2).fill(0);
		for (const v of totals) bins[Math.floor(v / width) - from]++;
		/** Position of a total on the axis; a range is drawn at its middle. */
		const at = (v: number) => v / width - from - (width > 1 ? 0.5 : 0);
		const average = totals.reduce((n, v) => n + v, 0) / totals.length;
		const marks = [{ at: at(average), label: $t`Average ${average.toFixed(1)}` }];
		const definition = programmes.data?.find((p) => p.id === programme.programmeId);
		const limits = (definition?.awards ?? [])
			.filter((a) => a.kind === 'card')
			.flatMap((a) => a.limits.filter((l) => l.ageCategory === 'elite').map((l) => l.points));
		const limit = Math.min(...limits);
		if (at(limit) >= 0 && at(limit) <= bins.length - 1) marks.push({ at: at(limit), label: $t`Wreath limit Elite ${limit}` });
		return {
			bins,
			marks,
			names: bins.map((_, i) => (width > 1 ? `${(from + i) * width}–${(from + i + 1) * width - 1}` : `${from + i}`)),
			ticks: bins.map((_, i) => `${(from + i) * width}`),
			tickShift: width > 1 ? -0.5 : 0
		};
	});

	/** Revenue per programme, the largest first; from the sixth on they are put together. */
	const revenue = $derived.by(() => {
		const paid = (stats.data?.programmes ?? []).filter((p) => p.revenue > 0).toSorted((a, b) => b.revenue - a.revenue);
		const shown = paid.length > 6 ? paid.slice(0, 5) : paid;
		const rest = paid.slice(shown.length).reduce((n, p) => n + p.revenue, 0);
		return [...shown.map((p) => ({ name: p.title, value: p.revenue })), ...(rest ? [{ name: $t`Other programmes`, value: rest }] : [])].map((p) => ({ ...p, text: chf(p.value) }));
	});
</script>

<PageHeader help="user-guide/statistics-reports" title={$t`Statistics`} description={$t`Key figures, club competition and exports of this event.`}>
	{#snippet actions()}
		{#if can(membershipOf(me.data, tenantId), 'shooters.view')}
			<Button variant="outline" href="/api/tenants/{tenantId}/events/{eventId}/export"><Download />{$t`Download everything`}</Button>
		{/if}
	{/snippet}
</PageHeader>

<div class="space-y-4">
	{#if stats.data}
		{const s = $derived(stats.data)}
		<section class="grid grid-cols-2 divide-x divide-y overflow-hidden rounded-lg border bg-card sm:grid-cols-4 sm:divide-y-0 xl:grid-cols-7" aria-label={$t`Key figures`}>
			{#each figures(s) as [value, label] (label)}
				<div class="px-4 py-3"><div class="text-xl font-semibold tabular-nums">{value}</div><div class="text-xs text-muted-foreground first-letter:uppercase">{label}</div>{#if label === $t`completed`}<ShareBar value={s.completionRate} max={100} class="mt-2" />{/if}</div>
			{/each}
		</section>
	{/if}

	<div class="grid gap-4 *:min-w-0 xl:grid-cols-2">
		{#if stats.data}
			{const s = $derived(stats.data)}
			{#if s.days.length > 1}
				<section class="overflow-hidden rounded-lg border bg-card">
					<PanelHead title={$t`Shooters per day`} hint={$t`Shooters on the day they finish shooting.`} />
					<div class="p-4"><DayColumns days={s.days.map((d) => ({ date: d.date, value: d.shooters }))} label={$t`Shooters per day`} /></div>
				</section>
			{/if}

			{#if day}
				<section class="overflow-hidden rounded-lg border bg-card">
					<PanelHead title={$t`Registrations by time of day`} hint={busyDays.length > 1 ? $t`The chosen day in front, the other days behind it.` : undefined} />
					<div class="space-y-3 p-4">
						{#if busyDays.length > 1}
							<NativeSelect.Root size="sm" aria-label={$t`Day`} value={day.date} onchange={(e) => (chosenDay = e.currentTarget.value)}>
								{#each busyDays as d (d.date)}<NativeSelect.Option value={d.date}>{formatDate(d.date)}</NativeSelect.Option>{/each}
							</NativeSelect.Root>
						{/if}
						<HoursChart hours={day.hours} others={busyDays.filter((d) => d !== day).map((d) => d.hours)} label={$t`Registrations by time of day`} />
					</div>
				</section>
			{/if}

			{#if programme && distribution}
				<section class="overflow-hidden rounded-lg border bg-card">
					<PanelHead title={$t`Distribution of the results`} hint={$t`How many results reached which total.`} />
					<div class="space-y-3 p-4">
						{#if scored.length > 1}
							<NativeSelect.Root size="sm" aria-label={$t`Programme`} value={String(programme.programmeId)} onchange={(e) => (chosenProgramme = Number(e.currentTarget.value))}>
								{#each scored as p (p.programmeId)}<NativeSelect.Option value={String(p.programmeId)}>{p.title}</NativeSelect.Option>{/each}
							</NativeSelect.Root>
						{/if}
						<CurveChart values={distribution.bins} names={distribution.names} ticks={distribution.ticks} tickShift={distribution.tickShift} marks={distribution.marks} unit={(n) => $plural(Number(n), { one: '# result', other: '# results' })} label={$t`Distribution of the results`} />
					</div>
				</section>
			{/if}

			{#if revenue.length > 1}
				<section class="overflow-hidden rounded-lg border bg-card">
					<PanelHead title={$t`Revenue by programme`} />
					<div class="p-4"><Ring parts={revenue} total={chf(s.revenue)} caption={$t`Revenue`} label={$t`Revenue by programme`} /></div>
				</section>
			{/if}

			<section class="overflow-hidden rounded-lg border bg-card">
				<PanelHead title={$t`Programmes`} />
				<Table.Root>
					<Table.Header><Table.Row><Table.Head>{$t`Programme`}</Table.Head><Table.Head class="text-right">{$t({ message: "Entries", comment: "Number of programmes shot" })}</Table.Head><Table.Head class="hidden sm:table-cell text-right">{$t`Completed`}</Table.Head><Table.Head class="text-right">{$t`Revenue`}</Table.Head></Table.Row></Table.Header>
					<Table.Body>
						{#each s.programmes as p (p.programmeId)}
							<Table.Row><Table.Cell class="w-1/2 font-medium whitespace-normal">{p.title}<ShareBar value={p.entries} max={Math.max(...s.programmes.map((x) => x.entries))} class="mt-1.5" /></Table.Cell><Table.Cell class="text-right tabular-nums">{p.entries}</Table.Cell><Table.Cell class="hidden sm:table-cell text-right tabular-nums">{p.completed}</Table.Cell><Table.Cell class="text-right tabular-nums">{chf(p.revenue)}</Table.Cell></Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</section>

			<section class="overflow-hidden rounded-lg border bg-card">
				<PanelHead title={$t`Age categories`} />
				<Table.Root>
					<Table.Body>
						{#each s.categories as c (c.category)}
							<Table.Row><Table.Cell>{$t(ageCategoryLabel(c.category))}</Table.Cell><Table.Cell class="w-1/2"><ShareBar value={c.count} max={Math.max(...s.categories.map((x) => x.count))} /></Table.Cell><Table.Cell class="w-12 text-right tabular-nums">{c.count}</Table.Cell></Table.Row>
						{:else}
							<Table.Row><Table.Cell colspan={3} class="py-6 text-center text-muted-foreground">{$t`No registrations yet.`}</Table.Cell></Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</section>

			{#if s.clubs.length}
				<section class="overflow-hidden rounded-lg border bg-card" aria-label={$t`Shooters by club`}>
					<PanelHead title={$t`Shooters by club`} hint={clubsHint(s)} />
					<Table.Root>
						<Table.Body>
							{#each s.clubs as c (c.clubId ?? 0)}
								<Table.Row><Table.Cell class="whitespace-normal">{c.clubId ? c.name : $t`No club`}</Table.Cell><Table.Cell class="w-1/3"><ShareBar value={c.shooters} max={Math.max(...s.clubs.map((x) => x.shooters))} /></Table.Cell><Table.Cell class="w-12 text-right tabular-nums">{c.shooters}</Table.Cell></Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</section>
			{/if}

			{#if s.days.length > 1}
				<section class="overflow-hidden rounded-lg border bg-card">
					<PanelHead title={$t`Shooting days`} hint={$t`Registrations and revenue count on the day of registration, shooters on the day they finish shooting.`} />
					<Table.Root>
						<Table.Header>
							<Table.Row><Table.Head>{$t`Day`}</Table.Head><Table.Head class="hidden sm:table-cell text-right">{$t`Registrations`}</Table.Head><Table.Head class="text-right">{$t`Shooters`}</Table.Head><Table.Head class="text-right">{$t`Revenue`}</Table.Head></Table.Row>
						</Table.Header>
						<Table.Body>
							{#each s.days as d (d.date)}
								<Table.Row><Table.Cell class="whitespace-normal">{formatDate(d.date)}<div class="text-xs text-muted-foreground sm:hidden">{$plural(d.registrations, { one: '# registration', other: '# registrations' })}</div></Table.Cell><Table.Cell class="hidden sm:table-cell text-right tabular-nums">{d.registrations}</Table.Cell><Table.Cell class="text-right tabular-nums">{d.shooters}</Table.Cell><Table.Cell class="text-right tabular-nums">{chf(d.revenue)}</Table.Cell></Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</section>
			{/if}

		{/if}

		{#if event.data}
			{#each enabled(event.data) as m (m.key)}
				{#if m.statisticsSections}<ModuleSlot load={m.statisticsSections} props={{ tenantId, event: event.data }} />{/if}
			{/each}
		{/if}

		<section class="overflow-hidden rounded-lg border bg-card" aria-label={$t`Exports`}>
			<PanelHead title={$t`Exports`} hint={$t`PDF for printing, CSV for Excel (semicolon separated).`} />
			<ul class="divide-y">
				{#each reports as r (r.id)}
					<li class="flex items-center gap-2 px-4 py-2 text-sm">
						<span class="mr-auto">{r.label}</span>
						<Button size="sm" variant="outline" href={reportUrl(r.id, 'pdf')} target="_blank" onclick={pdfClick}><FileText />PDF</Button>
						<Button size="sm" variant="outline" href={reportUrl(r.id, 'csv')}><FileSpreadsheet />CSV</Button>
					</li>
				{/each}
				{#each programmes.data ?? [] as p (p.id)}
					{#if p.showOnRankings}
						<li class="flex items-center gap-2 px-4 py-2 text-sm">
							<span class="mr-auto">{$t`Ranking ${programmeTitle(p)}`}</span>
							<Button size="sm" variant="outline" href="/api/tenants/{tenantId}/programmes/{p.id}/ranking" target="_blank" onclick={pdfClick}><FileText />PDF</Button>
							<Button size="sm" variant="outline" href="/api/tenants/{tenantId}/programmes/{p.id}/ranking.csv"><FileSpreadsheet />CSV</Button>
						</li>
					{/if}
				{/each}
			</ul>
		</section>
	</div>
</div>
