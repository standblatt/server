<script lang="ts">
	let { value, max, class: className = '' }: { value: number; max: number; class?: string } = $props();
</script>

<!-- Decorative: the number stands next to the bar. -->
<div class="h-1.5 overflow-hidden rounded-full bg-muted {className}" aria-hidden="true">
	<div class="h-full rounded-full bg-(--series-1) transition-[width] duration-500 motion-reduce:transition-none" style:width="{max > 0 ? (value / max) * 100 : 0}%"></div>
</div>
