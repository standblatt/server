<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';

	let { type, samples, mm }: { type: string; samples: Record<string, string>; /** Pixels per millimetre. */ mm: number } = $props();

	const programmes = $derived(Array.from({ length: 2 }, (_, i) => `p${i + 1}`).filter((p) => samples[`${p}.title`]));
	/** The points of the series of a programme. */
	const series = (p: string) => Object.keys(samples).filter((k) => new RegExp(`^${p}\\.s\\d+$`).test(k)).sort().map((k) => samples[k]);
</script>

<div class="pointer-events-none h-full w-full overflow-hidden" style:line-height="{6 * mm}px">
	{#each programmes as p (p)}
		{#if type === 'results'}
			<div style:height="{26 * mm}px">
				<strong>{samples[`${p}.title`]}</strong>
				<div class="flex" style:gap="{1.5 * mm}px">
					{#each series(p) as v, i (i)}
						<span class="flex items-center justify-center border border-black" style:width="{13 * mm}px" style:height="{11 * mm}px">{v}</span>
					{/each}
					<span class="ml-auto flex items-center justify-center border border-black" style:width="{28 * mm}px" style:height="{11 * mm}px">{samples[`${p}.total`]} / {samples[`${p}.max`]}</span>
				</div>
			</div>
		{:else}
			{const shots = $derived(samples[`${p}.shots`])}
			<div class="flex justify-between" style:height="{19 * mm}px">
				<span>☐ {samples[`${p}.title`]} – {$t`${shots} shots`}</span>
				<span class="w-[45%]" style:height="{12 * mm}px" style:max-width="{56 * mm}px" style:background="repeating-linear-gradient(90deg, #000 0 1px, transparent 1px 3px)"></span>
			</div>
		{/if}
	{/each}
</div>
