<script lang="ts">
	let { parts, total, caption, label }: { parts: { name: string; value: number; text: string }[]; total: string; caption: string; label: string } = $props();

	const sum = $derived(parts.reduce((n, p) => n + p.value, 0));
	const segments = $derived.by(() => {
		let from = 0;
		return parts.map((p, i) => {
			const share = (p.value / sum) * 100;
			const s = { ...p, share, from, color: `var(--series-${i + 1})` };
			from += share;
			return s;
		});
	});
	let active = $state<number | null>(null);
</script>

<div class="flex flex-wrap items-center justify-center gap-x-8 gap-y-4">
	<div class="relative size-44 shrink-0">
		<svg viewBox="0 0 120 120" class="size-full -rotate-90" role="img" aria-label={label}>
			{#each segments as s, i (s.name)}
				<circle
					cx="60" cy="60" r="50" fill="none" stroke={s.color} stroke-width="14" pathLength="100" role="presentation"
					stroke-dasharray="{Math.max(0.3, s.share - (segments.length > 1 ? 0.7 : 0))} 100" stroke-dashoffset={-s.from}
					class="transition-opacity {active !== null && active !== i ? 'opacity-30' : ''}"
					onpointerenter={() => (active = i)} onpointerleave={() => (active = null)}
				/>
			{/each}
		</svg>
		<div class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center px-7 text-center">
			<div class="text-base font-semibold">{active === null ? total : segments[active].text}</div>
			<div class="line-clamp-2 text-xs text-muted-foreground">{active === null ? caption : segments[active].name}</div>
		</div>
	</div>
	<ul class="min-w-44 flex-1 space-y-2 text-sm">
		{#each segments as s, i (s.name)}
			<li class="flex items-center gap-2 transition-opacity {active !== null && active !== i ? 'opacity-40' : ''}" onpointerenter={() => (active = i)} onpointerleave={() => (active = null)}>
				<span class="size-2.5 shrink-0 rounded-full" style:background={s.color}></span>
				<span class="min-w-0 flex-1">{s.name}</span>
				<span class="text-muted-foreground tabular-nums">{Math.round(s.share)}%</span>
			</li>
		{/each}
	</ul>
</div>
