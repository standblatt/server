import { createQuery } from '@tanstack/svelte-query';
import { api, call } from './api';

export const passkeysKey = ['me', 'passkeys'];

/** Query of the passkeys of the logged-in user. */
export const passkeysQuery = () => createQuery(() => ({ queryKey: passkeysKey, queryFn: () => call(api.GET('/api/me/passkeys')) }));

/** Whether this browser can use passkeys here; they need HTTPS (or localhost) and a browser from 2025 or later. */
export const passkeySupport = () => typeof PublicKeyCredential !== 'undefined' && 'parseRequestOptionsFromJSON' in PublicKeyCredential;

/** Lets the browser answer login options of the server with a passkey; throws a DOMException when none was used. */
export async function usePasskey(options: unknown) {
	const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(options as PublicKeyCredentialRequestOptionsJSON);
	return ((await navigator.credentials.get({ publicKey })) as PublicKeyCredential).toJSON();
}
