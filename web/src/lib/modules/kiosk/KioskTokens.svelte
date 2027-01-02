<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { intlLocale, localeNames } from '#lib/locale.svelte';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import Copy from '@lucide/svelte/icons/copy';
	import Download from '@lucide/svelte/icons/download';
	import ExternalLink from '@lucide/svelte/icons/external-link';
	import MonitorPlay from '@lucide/svelte/icons/monitor-play';
	import QrCode from '@lucide/svelte/icons/qr-code';
	import { toast } from 'svelte-sonner';
	import { api, call, type KioskToken } from '#lib/api';
	import { Button } from '#lib/components/ui/button';
	import * as Dialog from '#lib/components/ui/dialog';
	import { Input } from '#lib/components/ui/input';
	import * as NativeSelect from '#lib/components/ui/native-select';
	import { ask } from '#lib/confirm.svelte';
	import FormError from '#lib/FormError.svelte';
	import { keys } from '#lib/tenant';
	import type { EventProps } from '..';

	let { tenantId, event }: EventProps = $props();
	const eventId = $derived(event.id);
	const queryClient = useQueryClient();
	const tokens = createQuery(() => ({
		queryKey: keys.kioskTokens(tenantId, eventId),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/kiosk-tokens', { params: { path: { tenantId, eventId } } }))
	}));

	const ranges = $derived(event.ranges);
	let name = $state('');
	let theme = $state('dark');
	let language = $state('');
	let rangeId = $state(0);
	let collapse = $state('auto');
	let search = $state('auto');
	let scroll = $state('off');
	let shown = $state<KioskToken>();
	let error = $state('');

	/** Creates a kiosk token with theme, language, range, collapsing, search and scrolling in its link, then shows the link. */
	async function create(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		const params = new URLSearchParams({ theme });
		if (language) params.set('language', language);
		if (rangeId) params.set('range', String(rangeId));
		if (collapse !== 'auto') params.set('collapse', collapse);
		if (search !== 'auto') params.set('search', search);
		if (scroll === 'on') params.set('scroll', scroll);
		try {
			const r = await call(api.POST('/api/tenants/{tenantId}/events/{eventId}/kiosk-tokens', { params: { path: { tenantId, eventId } }, body: { name, params: params.toString() } }));
			shown = r.token;
			name = '';
			await queryClient.invalidateQueries({ queryKey: keys.kioskTokens(tenantId, eventId) });
		} catch (err) {
			error = (err as Error).message;
		}
	}

	/** Copies a kiosk link to the clipboard. */
	function copy(link: string) {
		navigator.clipboard.writeText(link);
		toast.success($t`Link copied`);
	}

	/** Asks for confirmation, then revokes a kiosk token. */
	async function revoke(k: KioskToken) {
		if (!(await ask({ title: $t`Revoke kiosk display?`, description: $t`"${k.name}" stops working immediately.`, action: $t`Revoke`, destructive: true }))) return;
		await call(api.DELETE('/api/tenants/{tenantId}/kiosk-tokens/{tokenId}', { params: { path: { tenantId, tokenId: k.id } } }));
		await queryClient.invalidateQueries({ queryKey: keys.kioskTokens(tenantId, eventId) });
	}
</script>

<div class="border-b px-4 py-3">
	<h2 class="text-sm font-semibold">{$t`Kiosk displays`}</h2>
	<p class="text-xs text-muted-foreground">{$t`A kiosk link shows the live rankings of this event without login. Anyone with the link can see them.`}</p>
</div>
<ul class="divide-y">
	{#each tokens.data ?? [] as k (k.id)}
		<li class="flex flex-wrap items-center gap-3 px-4 py-2.5 text-sm">
			<MonitorPlay class="size-4 text-muted-foreground" />
			<span class="font-medium">{k.name}</span>
			<span class="text-muted-foreground">{k.lastUsedAt ? $t`last seen ${new Date(k.lastUsedAt).toLocaleString(intlLocale())}` : $t`never used`}</span>
			<div class="ml-auto flex items-center gap-1">
				{#if k.link}
					<Button variant="ghost" size="icon-sm" title={$t`Copy link`} aria-label={$t`Copy link`} onclick={() => copy(k.link ?? '')}><Copy /></Button>
					<Button variant="ghost" size="icon-sm" title={$t`QR code`} aria-label={$t`QR code`} onclick={() => (shown = k)}><QrCode /></Button>
				{:else}
					<span class="text-xs text-muted-foreground" title={$t`Links created before this version were shown only once. Create a new one to copy it again.`}>{$t`link not stored`}</span>
				{/if}
				<Button variant="ghost" size="sm" class="text-destructive" onclick={() => revoke(k)}>{$t`revoke`}</Button>
			</div>
		</li>
	{:else}
		<li class="px-4 py-3 text-sm text-muted-foreground">{$t`No kiosk displays.`}</li>
	{/each}
</ul>
<div class="space-y-3 border-t p-4">
	<form class="flex max-w-3xl flex-wrap gap-2" onsubmit={create}>
		<Input placeholder={$t`Display name, e.g. Hall 1`} bind:value={name} required aria-label={$t`Display name`} />
		<NativeSelect.Root class="w-28 shrink-0" bind:value={theme} aria-label={$t`Theme`}>
			<NativeSelect.Option value="light">{$t`Light`}</NativeSelect.Option>
			<NativeSelect.Option value="dark">{$t`Dark`}</NativeSelect.Option>
		</NativeSelect.Root>
		<NativeSelect.Root class="w-40 shrink-0" bind:value={language} aria-label={$t`Language`}>
			<NativeSelect.Option value="">{$t`Event language`}</NativeSelect.Option>
			{#each Object.entries(localeNames) as [code, label] (code)}<NativeSelect.Option value={code}>{label}</NativeSelect.Option>{/each}
		</NativeSelect.Root>
		{#if ranges.length > 1}
			<NativeSelect.Root class="w-40 shrink-0" bind:value={rangeId} aria-label={$t`Range`}>
				<NativeSelect.Option value={0}>{$t`All ranges`}</NativeSelect.Option>
				{#each ranges as r (r.id)}<NativeSelect.Option value={r.id}>{r.name}</NativeSelect.Option>{/each}
			</NativeSelect.Root>
		{/if}
		<NativeSelect.Root class="w-48 shrink-0" bind:value={collapse} aria-label={$t`Collapse rankings`}>
			<NativeSelect.Option value="auto">{$t`Collapsed on phones`}</NativeSelect.Option>
			<NativeSelect.Option value="on">{$t`Always collapsed`}</NativeSelect.Option>
			<NativeSelect.Option value="off">{$t`Never collapsed`}</NativeSelect.Option>
		</NativeSelect.Root>
		<NativeSelect.Root class="w-48 shrink-0" bind:value={search} aria-label={$t`Search`}>
			<NativeSelect.Option value="auto">{$t`Search on phones`}</NativeSelect.Option>
			<NativeSelect.Option value="on">{$t`Search always`}</NativeSelect.Option>
			<NativeSelect.Option value="off">{$t`No search`}</NativeSelect.Option>
		</NativeSelect.Root>
		<NativeSelect.Root class="w-56 shrink-0" bind:value={scroll} aria-label={$t`Scrolling`}>
			<NativeSelect.Option value="off">{$t`Fit the screen`}</NativeSelect.Option>
			<NativeSelect.Option value="on">{$t`Scroll whole rankings`}</NativeSelect.Option>
		</NativeSelect.Root>
		<Button type="submit" variant="outline">{$t`Create kiosk link`}</Button>
	</form>
	<FormError message={error} />
</div>

<Dialog.Root open={!!shown} onOpenChange={(o) => !o && (shown = undefined)}>
	<Dialog.Content class="sm:max-w-md">
		{#if shown?.link}
			<Dialog.Header>
				<Dialog.Title>{shown.name}</Dialog.Title>
				<Dialog.Description>{$t`Open the link on the screen, or print the QR code for phones.`}</Dialog.Description>
			</Dialog.Header>
			<img src={shown.qr} alt={$t`QR code of the kiosk link`} class="mx-auto size-64 rounded-md bg-white p-2" />
			<a class="text-sm break-all underline" href={shown.link} target="_blank" data-testid="kiosk-url">{shown.link}</a>
			<Dialog.Footer class="gap-2">
				<Button variant="outline" href={shown.qr} download="kiosk-{shown.name}.png"><Download />{$t`QR code`}</Button>
				<Button variant="outline" href={shown.link} target="_blank"><ExternalLink />{$t`Open link`}</Button>
				<Button onclick={() => copy(shown?.link ?? '')}><Copy />{$t`Copy link`}</Button>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
