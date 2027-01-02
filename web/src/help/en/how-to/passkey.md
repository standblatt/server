# Log in with a passkey or security key

You need this when a password alone is not enough for your account, or when you want to log in without typing one: with a security key such as a YubiKey, or with your phone or computer. It only works at the real address of Standblatt, never on a copied login page.

## Add a key {#add}

1. Open **Account** (in the user menu at the bottom of the sidebar, on the start page or in My training's sidebar).
2. Under **Passkeys and security keys**, click **Add passkey**.
3. Enter a **Name** that tells you later which key it is, and your password, then click **Continue**.
4. Follow your browser: plug in the security key, enter its PIN and touch it. For a passkey on your phone or computer, use your fingerprint, face or device PIN.

From now on, your password alone no longer logs you in. Your other devices are logged out; API tokens keep working, so check under **API tokens** that you know all of them. An account is protected either by passkeys or by an [authenticator app](two-factor.md); switch the app off first if you use one.

A security key without a PIN gets one in this step; your browser asks for it.

If your account has a confirmed email address, Standblatt tells you by mail about every new key.

Add a second key and keep it in a safe place, in case you lose the first one.

## Log in {#login}

You have two ways on the login page:

- **Key only**: click **Use a passkey or security key** and follow your browser. You do not enter a user name, the key knows your account. The key asks for its PIN, your fingerprint or your face.
- **Password and key**: enter your user name, click **Continue**, enter your password and click **Log in**; your browser then asks for the key.

## Remove a key {#remove}

Under **Passkeys and security keys**, click the bin next to the key and enter your password. Your other devices are logged out too. Without any key, your password alone is enough again.

## Lost the key {#lost}

If you have a second key, log in with it and remove the lost one at once.

If not, ask the platform operator to reset the second factor in the admin panel. Then log in with your password and add a new key. A new password through **Forgot your password?** does not replace the key.

## The button is missing {#missing}

Passkeys need an up-to-date browser and an address with HTTPS. Update your browser. If the button to add a key is missing, an authenticator app protects your account.
