<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { onMount } from 'svelte';
	import { pushState } from '$app/navigation';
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
	/** The second page asks for the password; a history entry of its own, so the browser's back button works. */
	const askPassword = $derived(!!page.state.askPassword && !!name);

	let passwordField = $state<HTMLInputElement | null>(null);
	$effect(() => passwordField?.focus());

	/** The page the login was asked for. */
	const next = () => {
		const path = page.url.searchParams.get('next') ?? '';
		return path.startsWith('/') && !path.startsWith('//') ? path : '/';
	};

	// The app on the home screen of an iPhone may start on this page although the user is still logged in.
	onMount(async () => {
		const me = await api.GET('/api/me').catch(() => undefined);
		if (me?.data) location.replace(next());
	});

	/** Takes over the new session and opens the page the login was asked for. */
	function enter(me: Me) {
		forgetMy();
		queryClient.removeQueries({ queryKey: myKey });
		queryClient.setQueryData(meKey, me);
		location.assign(next());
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

	/** Goes on to the password without asking the server, which would tell whether the account exists; then logs in and asks for the passkey or the two-factor code when the server requires it. */
	async function submit(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		if (!askPassword) {
			password = code = '';
			needCode = false;
			pushState('', { askPassword: true });
			return;
		}
		busy = true;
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
	<p class="mb-6 text-sm text-muted-foreground">
		{askPassword ? $t`Enter the password of your account.` : $t`With your email address, or the user name your club admin gave you.`}
	</p>
	<form class="grid gap-4" onsubmit={submit}>
		<!-- The name stays in the form on the second page, so password managers know whose password it is. -->
		<FormField label={$t`Email or user name`}><Input name="name" autocomplete="username" bind:value={name} required readonly={askPassword} class="read-only:bg-muted" /></FormField>
		{#if askPassword}
			<FormField label={$t`Password`}>
				<Input name="password" type="password" autocomplete="current-password" bind:ref={passwordField} bind:value={password} required />
			</FormField>
			{#if needCode}
				<FormField label={$t`Code from your authenticator app`}>
					<!-- svelte-ignore a11y_autofocus -->
					<Input name="code" inputmode="numeric" autocomplete="one-time-code" pattern={"[0-9 ]{6,8}"} bind:value={code} required autofocus />
				</FormField>
			{/if}
		{:else}
			<label class="flex items-center gap-2 text-sm"><Checkbox bind:checked={remember} name="remember" />{$t`Stay logged in for 90 days`}</label>
		{/if}
		<FormError message={error} />
		<Button type="submit" class="w-full" disabled={busy}>{askPassword ? $t`Log in` : $t`Continue`}</Button>
		{#if askPassword}
			<Button variant="ghost" class="w-full" disabled={busy} onclick={() => history.back()}>{$t`Back`}</Button>
		{:else if passkeySupport()}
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
