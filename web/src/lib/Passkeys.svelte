<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { toast } from 'svelte-sonner';
	import Fingerprint from '@lucide/svelte/icons/fingerprint-pattern';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash from '@lucide/svelte/icons/trash-2';
	import { api, call } from './api';
	import { Button } from './components/ui/button';
	import * as Dialog from './components/ui/dialog';
	import { Input } from './components/ui/input';
	import { formatDate } from './format';
	import FormError from './FormError.svelte';
	import FormField from './FormField.svelte';
	import { meKey, meQuery } from './me';
	import { passkeySupport, passkeysKey, passkeysQuery } from './passkey';

	const queryClient = useQueryClient();
	const me = meQuery();
	const passkeys = passkeysQuery();

	let open = $state(false);
	let name = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	/** Opens the empty dialog for a new passkey. */
	function start() {
		name = password = error = '';
		open = true;
	}

	/** Lets the browser create a passkey and stores it. */
	async function add(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = '';
		try {
			const { options } = await call(api.POST('/api/me/passkeys/options', { body: { password } }));
			const publicKey = PublicKeyCredential.parseCreationOptionsFromJSON(options as PublicKeyCredentialCreationOptionsJSON);
			const credential = (await navigator.credentials.create({ publicKey })) as PublicKeyCredential;
			await call(api.POST('/api/me/passkeys', { body: { name, credential: credential.toJSON() } }));
			open = false;
			password = '';
			await queryClient.invalidateQueries({ queryKey: passkeysKey });
			await queryClient.invalidateQueries({ queryKey: meKey });
			toast.success($t`Passkey added. Other devices were logged out.`);
		} catch (err) {
			if (!(err instanceof DOMException)) error = (err as Error).message;
			else if (err.name === 'InvalidStateError') error = $t`This key is already in your account.`;
			else error = $t`The browser did not add a passkey. Try again.`;
		} finally {
			busy = false;
		}
	}

	let removing = $state<{ id: number; name: string }>();
	/** Removes the chosen passkey after checking the password. */
	async function remove(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		try {
			await call(api.DELETE('/api/me/passkeys/{id}', { params: { path: { id: removing!.id } }, body: { password } }));
			removing = undefined;
			password = '';
			await queryClient.invalidateQueries({ queryKey: passkeysKey });
			await queryClient.invalidateQueries({ queryKey: meKey });
			toast.success($t`Passkey removed. Other devices were logged out.`);
		} catch (err) {
			error = (err as Error).message;
		}
	}
</script>

{#if passkeySupport() || passkeys.data?.length}
	<section class="rounded-xl border bg-card p-4 shadow-sm" aria-label={$t`Passkeys and security keys`}>
		<div class="flex flex-wrap items-center justify-between gap-2">
			<div>
				<h2 class="flex items-center gap-2 font-semibold"><Fingerprint class="size-4" />{$t`Passkeys and security keys`}</h2>
				<p class="text-sm text-muted-foreground">
					{me.data?.totp
						? $t`Your login is protected by an authenticator app. Switch that off first to use passkeys instead.`
						: $t`Log in with a security key such as a YubiKey, or with your phone or computer. The password alone is not enough then.`}
				</p>
			</div>
			{#if passkeySupport() && !me.data?.totp}<Button variant="outline" size="sm" onclick={start}><Plus />{$t`Add passkey`}</Button>{/if}
		</div>
		{#if passkeys.data?.length}
			<ul class="mt-2 divide-y text-sm">
				{#each passkeys.data as p (p.id)}
					<li class="flex items-center gap-3 py-2" data-testid="passkey">
						<div class="min-w-0 flex-1">
							<div class="truncate font-medium">{p.name}</div>
							<div class="text-xs text-muted-foreground">
								{$t`added ${formatDate(p.createdAt.slice(0, 10))}`} · {p.lastUsedAt ? $t`last used ${formatDate(p.lastUsedAt.slice(0, 10))}` : $t`never used`}
							</div>
						</div>
						<Button variant="ghost" size="icon-xs" onclick={() => {
								password = error = '';
								removing = p;
							}} aria-label={$t`Remove ${p.name}`}><Trash /></Button>
					</li>
				{/each}
			</ul>
			{#if passkeys.data.length === 1}
				<p class="text-sm text-muted-foreground">{$t`Add a second key as a spare. If you lose your only one, just the operator of the platform can let you in again.`}</p>
			{/if}
		{/if}
	</section>
{/if}

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{$t`Add a passkey or security key`}</Dialog.Title>
			<Dialog.Description>{$t`Your browser then asks for the key and its PIN, or for your fingerprint or face.`}</Dialog.Description>
		</Dialog.Header>
		<form class="grid gap-3" onsubmit={add}>
			<FormField label={$t`Name`}><Input bind:value={name} required maxlength={100} name="passkeyName" placeholder={$t`e.g. YubiKey on my key ring`} /></FormField>
			<FormField label={$t`Your password`}><Input type="password" bind:value={password} required name="password" autocomplete="current-password" /></FormField>
			<FormError message={error} />
			<Button type="submit" disabled={busy}>{$t`Continue`}</Button>
		</form>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root open={!!removing} onOpenChange={(o) => !o && (removing = undefined)}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{$t`Remove "${removing?.name ?? ''}"?`}</Dialog.Title>
			<Dialog.Description>
				{$t`You can no longer log in with it, and your other devices are logged out.`}
				{#if passkeys.data?.length === 1}{$t`It is your last one: your password alone is enough again.`}{/if}
			</Dialog.Description>
		</Dialog.Header>
		<form class="grid gap-3" onsubmit={remove}>
			<FormField label={$t`Your password`}><Input type="password" bind:value={password} required name="password" autocomplete="current-password" /></FormField>
			<FormError message={error} />
			<Button type="submit" variant="destructive">{$t`Remove`}</Button>
		</form>
	</Dialog.Content>
</Dialog.Root>
