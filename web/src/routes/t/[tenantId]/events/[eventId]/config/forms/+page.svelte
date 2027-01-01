<script lang="ts">
	import { t, Trans } from 'lingui-for-svelte/macro';
	import { page } from '$app/state';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { toast } from 'svelte-sonner';
	import type { Event } from '#lib/api';
	import * as NativeSelect from '#lib/components/ui/native-select';
	import type { Source } from '#lib/forms/editor.svelte';
	import { can, membershipOf, meQuery } from '#lib/me';
	import { has, hasClub } from '#lib/modules';
	import PageHeader from '#lib/PageHeader.svelte';
	import { eventQuery, layoutsQuery, updateEvent } from '#lib/tenant';

	type Setting = 'laneSheetFormId' | 'controlStripFormId' | 'resultSheetFormId' | 'wreathCardFormId';

	const tenantId = $derived(Number(page.params.tenantId));
	const eventId = $derived(Number(page.params.eventId));
	const queryClient = useQueryClient();
	const me = meQuery();
	const club = $derived(membershipOf(me.data, tenantId));
	const forms = $derived(hasClub(club, 'forms'));
	const event = eventQuery(
		() => tenantId,
		() => eventId
	);
	const layouts = layoutsQuery(
		() => tenantId,
		() => forms
	);

	/** The documents the event prints, each with the setting that holds its form and the data source the form needs. */
	const documents = $derived.by((): { label: string; setting: Setting; source: Source }[] => [
		...(has(event.data, 'lane_sheet') ? [{ label: $t`Lane sheet`, setting: 'laneSheetFormId', source: 'registration' } as const] : []),
		...(has(event.data, 'control_strip') ? [{ label: $t`Control strip`, setting: 'controlStripFormId', source: 'registration' } as const] : []),
		{ label: $t`Result sheet`, setting: 'resultSheetFormId', source: 'registration' },
		...(has(event.data, 'awards') ? [{ label: $t`Wreath card`, setting: 'wreathCardFormId', source: 'results' } as const] : [])
	]);

	/** The forms of the club that print a data source. */
	const choices = (source: Source) => (layouts.data ?? []).filter((l) => (l.source || 'results') === source);

	/** Saves the form of a document, or the built-in one for 0. */
	async function save(ev: Event, setting: Setting, id: number) {
		await updateEvent(queryClient, tenantId, ev, { settings: { ...ev.settings, [setting]: id || undefined } });
		toast.success($t`Event saved`);
	}
</script>

<PageHeader help="user-guide/print-forms#event" title={$t`Print forms`} description={$t`Which form each document of this event prints with.`} />

{#if club && !forms}
	<p class="text-sm text-muted-foreground">{$t`This module is off.`}</p>
{:else if event.data && layouts.data}
	{const ev = $derived(event.data)}
	<ul class="max-w-3xl divide-y rounded-lg border bg-card">
		{#each documents as d (d.setting)}
			{const list = $derived(choices(d.source))}
			{const chosen = $derived(list.some((l) => l.id === ev.settings[d.setting]) ? ev.settings[d.setting] : 0)}
			<li class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3">
				<label class="font-medium" for={d.setting}>{d.label}</label>
				{#if list.length}
					<NativeSelect.Root id={d.setting} class="w-64" value={chosen} disabled={!!ev.archivedAt} onchange={(e) => save(ev, d.setting, Number(e.currentTarget.value))}>
						<NativeSelect.Option value={0}>{$t`Built-in`}</NativeSelect.Option>
						{#each list as l (l.id)}<NativeSelect.Option value={l.id}>{l.name}</NativeSelect.Option>{/each}
					</NativeSelect.Root>
				{:else}
					<span class="text-sm text-muted-foreground">{$t`Built-in; the club has no form for it yet.`}</span>
				{/if}
			</li>
		{/each}
	</ul>
	<p class="mt-3 max-w-3xl text-sm text-muted-foreground">
		{#if can(club, 'forms.manage')}<Trans>Copy a built-in form or make a new one under <a class="underline" href="/t/{tenantId}/forms">Print forms</a>.</Trans>{/if}
		{$t`The form a programme's results are printed onto is chosen on the page of the programme.`}
	</p>
{/if}
