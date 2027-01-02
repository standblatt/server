<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { page } from '$app/state';
	import { useQueryClient } from '@tanstack/svelte-query';
	import Fingerprint from '@lucide/svelte/icons/fingerprint-pattern';
	import { api, call, type Me } from '#lib/api';
	import AuthShell from '#lib/AuthShell.svelte';
	import { Button } from '#lib/components/ui/button';
	import { Checkbox } from '#lib/components/ui/checkbox';
	import { Input } from '#lib/components/ui/input';
	import FormError from '#lib/FormError.svelte';
	import FormField from '#lib/FormField.svelte';
	import { ApiError } from '#lib/api';
	import { authOptionsQuery, meKey } from '#lib/me';
	import { forgetMy, myKey } from '#lib/my.svelte';
	import { passkeySupport, usePasskey } from '#lib/passkey';

	const queryClient = useQueryClient();
	const options = authOptionsQuery();
	let name = $state('');
	let password = $state('');
	let code = $state('');
	let remember = $state(false);
	let needCode = $state(false);
	let error = $state('');
	let busy = $state(false);

	/** Takes over the new session and opens the page the login was asked for. */
	function enter(me: Me) {
		forgetMy();
		queryClient.removeQueries({ queryKey: myKey });
		queryClient.setQueryData(meKey, me);
		const next = page.url.searchParams.get('next') ?? '';
		location.assign(next.startsWith('/') && !next.startsWith('//') ? next : '/');
	}

	/** Logs in with a passkey; without options of a login with password the key alone tells who the user is. */
	async function withPasskey(options?: unknown) {
		busy = true;
		error = '';
		try {
			if (!passkeySupport()) throw new Error($t`Your login needs your passkey, but this browser cannot use passkeys here.`);
			options ??= (await call(api.POST('/api/auth/passkey/options'))).options;
			enter(await call(api.POST('/api/auth/passkey', { body: { credential: await usePasskey(options), remember } })));
		} catch (err) {
			error = err instanceof DOMException ? $t`No passkey was used. Try again.` : (err as Error).message;
		} finally {
			busy = false;
		}
	}

	/** Logs in; asks for the passkey or the two-factor code when the server requires it. */
	async function submit(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = '';
		try {
			enter(await call(api.POST('/api/auth/login', { body: { name, password, code: needCode ? code : undefined, remember } })));
		} catch (err) {
			const passkey = err instanceof ApiError && err.errors.find((e) => e.location === 'passkey');
			if (passkey) return await withPasskey(passkey.value);
			if (err instanceof ApiError && err.status === 428) {
				needCode = true;
				return;
			}
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<AuthShell>
	<h1 class="text-2xl font-semibold tracking-tight">{$t`Log in`}</h1>
	<p class="mb-6 text-sm text-muted-foreground">{$t`With your email address, or the user name your club admin gave you.`}</p>
	<form class="grid gap-4" onsubmit={submit}>
		<FormField label={$t`Email or user name`}><Input name="name" autocomplete="username" bind:value={name} required /></FormField>
		<FormField label={$t`Password`}><Input name="password" type="password" autocomplete="current-password" bind:value={password} required /></FormField>
		{#if needCode}
			<FormField label={$t`Code from your authenticator app`}>
				<!-- svelte-ignore a11y_autofocus -->
				<Input name="code" inputmode="numeric" autocomplete="one-time-code" pattern={"[0-9 ]{6,8}"} bind:value={code} required autofocus />
			</FormField>
		{/if}
		<label class="flex items-center gap-2 text-sm"><Checkbox bind:checked={remember} name="remember" />{$t`Stay logged in for 90 days`}</label>
		<FormError message={error} />
		<Button type="submit" class="w-full" disabled={busy}>{$t`Log in`}</Button>
		{#if passkeySupport()}
			<Button variant="outline" class="w-full" disabled={busy} onclick={() => withPasskey()}><Fingerprint />{$t`Use a passkey or security key`}</Button>
		{/if}
	</form>
	<div class="mt-6 flex flex-wrap justify-between gap-2 text-sm">
		<a href="/forgot-password" class="text-muted-foreground hover:text-foreground">{$t`Forgot your password?`}</a>
		{#if options.data?.signup}
			<a href="/signup" class="font-medium underline-offset-4 hover:underline">{$t`Create an account`}</a>
		{/if}
	</div>
</AuthShell>
