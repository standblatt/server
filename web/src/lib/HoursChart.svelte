<script lang="ts">
	import { plural } from 'lingui-for-svelte/macro';
	import CurveChart from './CurveChart.svelte';

	let { hours, others = [], until, label }: { hours: number[]; others?: number[][]; until?: number; label: string } = $props();

	/** Hours with registrations on any of the days, with one empty hour on each side. */
	const span = $derived.by(() => {
		const used = Array.from({ length: 24 }, (_, h) => h).filter((h) => [hours, ...others].some((row) => row[h] > 0));
		return { from: Math.max(0, (used[0] ?? 8) - 1), to: Math.min(23, Math.max((used.at(-1) ?? 8) + 1, until ?? 0)) };
	});
	/** The part of a day that is shown. */
	const cut = (row: number[], to = span.to) => row.slice(span.from, to + 1);
	const names = $derived(cut(hours).map((_, i) => `${span.from + i}–${span.from + i + 1} h`));
	const ticks = $derived(cut(hours).map((_, i) => `${span.from + i}`));
</script>

<CurveChart values={cut(hours, until ?? span.to)} {names} {ticks} background={others.map((row) => cut(row))} unit={(n) => $plural(Number(n), { one: '# registration', other: '# registrations' })} {label} />
