<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { useQueryClient } from '@tanstack/svelte-query';
	import type { Snippet } from 'svelte';
	import { Button } from './components/ui/button';
	import { meQuery } from './me';
	import { logout } from './my.svelte';
	import Passkeys from './Passkeys.svelte';
	import TwoFactor from './TwoFactor.svelte';
	import Wordmark from './Wordmark.svelte';

	/** Shows the setup of a second factor instead of the page: admins see it everywhere, other roles in the club that asks for it. */
	let { tenantId, children }: { tenantId?: number; children: Snippet } = $props();
	const queryClient = useQueryClient();
	const me = meQuery();
	const club = $derived(me.data?.tenants.find((m) => m.secondFactorMissing && (m.roleKey === 'admin' || m.tenantId === tenantId)));
</script>

{#if club}
	<main class="mx-auto grid max-w-2xl gap-4 p-4 pt-[calc(1rem+env(safe-area-inset-top))] *:min-w-0 md:p-8">
		<header class="flex items-center justify-between gap-3">
			<Wordmark class="text-xl" />
			<Button variant="ghost" size="sm" onclick={() => logout(queryClient)}>{$t`Log out`}</Button>
		</header>
		<div>
			<h1 class="text-lg font-semibold tracking-tight">{$t`Set up a second factor first`}</h1>
			<p class="text-sm text-muted-foreground">{$t`Your role in ${club.tenantName} needs more than a password. Choose one of the two, then you can go on.`}</p>
		</div>
		<Passkeys />
		<TwoFactor />
		{#if club.roleKey !== 'admin'}<a href="/" class="text-sm text-muted-foreground hover:text-foreground">{$t`Back to the list`}</a>{/if}
	</main>
{:else}
	{@render children()}
{/if}
