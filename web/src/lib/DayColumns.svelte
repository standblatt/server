<script lang="ts">
	import { formatDate } from './format';
	import { intlLocale } from './locale.svelte';

	let { days, label }: { days: { date: string; value: number }[]; label: string } = $props();

	const top = $derived(Math.max(1, ...days.map((d) => d.value)));
	/** More columns than this have no room for their own labels: only the first and the last day are named. */
	const crowded = $derived(days.length > 12);
	/** Short weekday of a date (YYYY-MM-DD). */
	const weekday = (date: string) => new Intl.DateTimeFormat(intlLocale(), { weekday: 'short', timeZone: 'UTC' }).format(new Date(date));
	/** Day and month of a date (YYYY-MM-DD). */
	const dayMonth = (date: string) => `${date.slice(8)}.${date.slice(5, 7)}.`;
</script>

<div role="img" aria-label={label}>
	<div class="flex h-52 items-end border-b {crowded ? 'gap-px' : 'gap-2'}">
		{#each days as d (d.date)}
			<div class="group flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1" title="{formatDate(d.date)}: {d.value}">
				{#if !crowded}<span class="text-xs font-medium tabular-nums">{d.value}</span>{/if}
				<div class="flex min-h-0 w-full flex-1 items-end justify-center">
					<div class="w-full max-w-6 rounded-t bg-(--series-1) transition-[height,opacity] duration-500 group-hover:opacity-75 motion-reduce:transition-none" style:height="{(d.value / top) * 100}%"></div>
				</div>
			</div>
		{/each}
	</div>
	<div class="mt-1.5 flex text-center text-xs text-muted-foreground tabular-nums {crowded ? 'justify-between' : 'gap-2'}">
		{#each crowded ? [days[0], days[days.length - 1]] : days as d (d.date)}
			<div class="min-w-0 {crowded ? '' : 'flex-1'}"><div>{weekday(d.date)}</div><div>{dayMonth(d.date)}</div></div>
		{/each}
	</div>
</div>
