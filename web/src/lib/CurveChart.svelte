<script lang="ts" module>
	/** SVG path of a smooth curve through the points that never overshoots them (monotone cubic interpolation). */
	export function curve(p: [number, number][]): string {
		if (p.length < 2) return '';
		const slope = p.slice(1).map((q, i) => (q[1] - p[i][1]) / (q[0] - p[i][0]));
		const tangent = p.map((_, i) => {
			const a = slope[i - 1];
			const b = slope[i];
			if (a === undefined || b === undefined) return a ?? b;
			return a * b <= 0 ? 0 : (2 * a * b) / (a + b);
		});
		return p.slice(1).reduce((d, q, i) => {
			const h = (q[0] - p[i][0]) / 3;
			return `${d}C${p[i][0] + h} ${p[i][1] + tangent[i] * h} ${q[0] - h} ${q[1] - tangent[i + 1] * h} ${q[0]} ${q[1]}`;
		}, `M${p[0][0]} ${p[0][1]}`);
	}
</script>

<script lang="ts">
	type Mark = { at: number; label: string };
	let {
		values,
		names,
		ticks = names,
		tickShift = 0,
		background = [],
		marks = [],
		unit,
		label
	}: { values: number[]; names: string[]; ticks?: string[]; tickShift?: number; background?: number[][]; marks?: Mark[]; unit: (n: number) => string; label: string } = $props();

	const H = 200;
	const pad = { l: 34, r: 20, t: 14, b: 22 };
	/** Dash patterns that tell the marks apart, also without colour. */
	const dashes = ['7 4', '1.5 3'];
	let W = $state(480);
	let hover = $state<number | null>(null);

	/** Whole-number gridline distance that gives two to five lines. */
	const step = $derived.by(() => {
		const max = Math.max(1, ...values, ...background.flat());
		const size = 10 ** Math.floor(Math.log10(max));
		return Math.max(1, [0.2, 0.5, 1, 2].map((f) => f * size).find((s) => max / s <= 5) ?? size);
	});
	const top = $derived(Math.ceil(Math.max(1, ...values, ...background.flat()) / step) * step);
	const grid = $derived(Array.from({ length: Math.round(top / step) + 1 }, (_, i) => i * step));
	/** Horizontal position of a (fractional) index. */
	const x = (i: number) => pad.l + (names.length < 2 ? 0.5 : i / (names.length - 1)) * (W - pad.l - pad.r);
	/** Vertical position of a value. */
	const y = (v: number) => pad.t + (1 - v / top) * (H - pad.t - pad.b);
	/** Curve through a row of values. */
	const line = (row: number[]) => curve(row.map((v, i) => [x(i), y(v)]));
	/** Only every nth tick is written when they would touch. */
	const every = $derived(Math.max(1, Math.ceil((names.length * 46) / (W - pad.l - pad.r))));

	/** Selects the point nearest to the pointer. */
	function onMove(e: PointerEvent & { currentTarget: SVGSVGElement }) {
		const box = e.currentTarget.getBoundingClientRect();
		const at = (((e.clientX - box.left) / box.width) * W - pad.l) / (W - pad.l - pad.r);
		hover = Math.max(0, Math.min(values.length - 1, Math.round(at * (names.length - 1))));
	}
</script>

<div class="relative" bind:clientWidth={W}>
	<svg viewBox="0 0 {W} {H}" height={H} class="block w-full touch-pan-y" role="img" aria-label={label} onpointermove={onMove} onpointerdown={onMove} onpointerleave={() => (hover = null)}>
		{#each grid as g (g)}
			<line x1={pad.l} x2={W - pad.r} y1={y(g)} y2={y(g)} class="stroke-border" />
			<text x={pad.l - 8} y={y(g)} text-anchor="end" dominant-baseline="central" class="fill-muted-foreground text-[11px] tabular-nums">{g}</text>
		{/each}
		{#each ticks as name, i (i)}
			{#if i % every === 0 && i + tickShift >= 0}<text x={x(i + tickShift)} y={H - 5} text-anchor="middle" class="fill-muted-foreground text-[11px] tabular-nums">{name}</text>{/if}
		{/each}
		{#each background as row, i (i)}
			<path d={line(row)} fill="none" class="stroke-muted-foreground/30" stroke-width="1.5" />
		{/each}
		{#if values.length > 1}
			<path d="{line(values)}L{x(values.length - 1)} {y(0)}L{x(0)} {y(0)}Z" class="fill-(--series-1)/12" />
			<path d={line(values)} fill="none" class="stroke-(--series-1)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
		{/if}
		{#each marks as m, i (m.label)}
			<line x1={x(m.at)} x2={x(m.at)} y1={pad.t} y2={y(0)} class="stroke-muted-foreground" stroke-width="1.5" stroke-dasharray={dashes[i % 2]} />
		{/each}
		{#if hover !== null && hover < values.length}
			<line x1={x(hover)} x2={x(hover)} y1={pad.t} y2={y(0)} class="stroke-muted-foreground/50" />
		{/if}
		{#each hover !== null && hover < values.length ? [hover] : [values.length - 1] as i (i)}
			{#if i >= 0 && (hover !== null || values[i] > 0)}
				<circle cx={x(i)} cy={y(values[i])} r="4.5" class="fill-(--series-1) stroke-card" stroke-width="2" />
			{/if}
		{/each}
	</svg>
	{#if hover !== null && hover < values.length}
		<div
			class="pointer-events-none absolute top-0 z-10 rounded-md border bg-popover px-2.5 py-1.5 text-xs whitespace-nowrap shadow-md {x(hover) > W / 2 ? '-translate-x-[calc(100%+0.75rem)]' : 'translate-x-3'}"
			style:left="{x(hover)}px"
		>
			<div class="text-muted-foreground">{names[hover]}</div>
			<div class="font-semibold">{unit(values[hover])}</div>
		</div>
	{/if}
</div>
{#if marks.length}
	<ul class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
		{#each marks as m, i (m.label)}<li class="flex items-center gap-1.5"><svg class="h-0.5 w-6 stroke-muted-foreground" viewBox="0 0 24 2" aria-hidden="true"><line x2="24" y1="1" y2="1" stroke-width="1.5" stroke-dasharray={dashes[i % 2]} /></svg>{m.label}</li>{/each}
	</ul>
{/if}
