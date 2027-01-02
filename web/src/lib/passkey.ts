/** Whether this browser can use passkeys here; they need HTTPS (or localhost) and a browser from 2025 or later. */
export const passkeySupport = () => typeof PublicKeyCredential !== 'undefined' && 'parseRequestOptionsFromJSON' in PublicKeyCredential;
