<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { toast } from 'svelte-sonner';
	import { api, call } from '#lib/api';
	import { Button } from '#lib/components/ui/button';
	import { Input } from '#lib/components/ui/input';
	import FormError from '#lib/FormError.svelte';
	import FormField from '#lib/FormField.svelte';
	import type { EventProps } from '..';

	let { tenantId, event }: EventProps = $props();
	const queryClient = useQueryClient();
	const p = $derived({ params: { path: { tenantId, eventId: event.id } } });
	const key = $derived(['tenants', tenantId, 'events', event.id, 'public-ranking']);
	const settings = createQuery(() => ({
		queryKey: key,
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/public-ranking', p))
	}));

	let edited = $state<string>();
	const url = $derived(edited ?? settings.data?.url ?? '');
	let error = $state('');

	/** Saves the address of the club's own ranking. */
	async function save(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		try {
			await call(api.PUT('/api/tenants/{tenantId}/events/{eventId}/public-ranking', { ...p, body: { url } }));
			await queryClient.invalidateQueries({ queryKey: key });
			edited = undefined;
			toast.success($t`Saved.`);
		} catch (err) {
			error = (err as Error).message;
		}
	}
</script>

<div class="space-y-4">
	<section class="space-y-2 rounded-lg border bg-card p-4 text-sm">
		<p>{$t`Every result sheet carries a QR code. Whoever has the link sees the names, clubs, age categories and results, without logging in: of the programmes with "Show in the ranking by QR code" and the classifications with "Show on kiosk displays".`}</p>
		<p>{$t`Until the event is closed, the page says that the ranking is provisional. The link keeps working after that.`}</p>
	</section>
	<form class="grid gap-4 rounded-lg border bg-card p-4" onsubmit={save}>
		<FormField label={$t`Address of the official ranking`} hint={$t`The ranking on your club's website. The page then shows a button to it; this can also be set after the event is closed.`}>
			<Input type="url" maxlength={500} placeholder="https://" value={url} oninput={(e: Event & { currentTarget: HTMLInputElement }) => (edited = e.currentTarget.value)} disabled={!settings.data} />
		</FormField>
		<FormError message={error} />
		<Button type="submit" class="justify-self-start" disabled={!settings.data}>{$t`Save`}</Button>
	</form>
</div>
