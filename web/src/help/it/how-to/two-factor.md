# Proteggere l’accesso con un secondo fattore

Ti serve quando una password da sola non basta per il tuo account,
p. es. come admin di una società. Dopo la password, Standblatt chiede allora
il codice a sei cifre di un’app di autenticazione (Google Authenticator,
Aegis, 1Password e simili).

Hai una chiave di sicurezza come una YubiKey? Allora usa le
[passkey](passkey.md); un account ha o le passkey o un’app di
autenticazione.

## Attivarlo {#on}

1. Installa un’app di autenticazione sul tuo telefono.
2. Apri **Account** (nel menu utente in fondo alla barra laterale, nella
   pagina iniziale o nella barra laterale di Il mio allenamento).
3. In **Secondo fattore** clicca **Configura**.
4. Scansiona il codice QR con l’app. Se non riesce a scansionarlo, digita
   nell’app la chiave mostrata sotto il codice.
5. Inserisci il codice mostrato dall’app in **Codice dall’app** e clicca
   **Attiva**.

Da ora in poi l’accesso chiede **Codice dalla tua app di autenticazione**
dopo la password. Ogni codice funziona una sola volta.

![Account](../images/screenshots/account.png){ .screenshot }

Se **Secondo fattore** manca sulla pagina, il gestore ha disattivato la
funzione per l’intero server.

## Disattivarlo {#off}

1. Apri **Account**.
2. In **Secondo fattore** clicca **Disattiva**, inserisci la tua password e
   conferma con **Disattiva**.

## Telefono perso {#lost}

Senza l’app non puoi accedere. Chiedi al gestore della piattaforma di
reimpostare il secondo fattore nel pannello di amministrazione (**Reimposta
il secondo fattore** sul tuo utente), poi accedi con la password e
configuralo di nuovo sul nuovo telefono.
