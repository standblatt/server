# Proteggere l’accesso con un secondo fattore

Ti serve quando una password da sola non basta per il tuo account. Gli admin
di una società devono avere un secondo fattore, e una società può
richiederlo anche per altri ruoli; se manca, Standblatt ti chiede di
configurarlo dopo l’accesso. Dopo la password, Standblatt chiede allora il
codice a sei cifre di un’app di autenticazione (Google Authenticator, Aegis,
1Password e simili).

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
5. Inserisci il codice mostrato dall’app in **Codice dall’app** e la tua
   password, poi clicca **Attiva**.

Da ora in poi l’accesso chiede **Codice dalla tua app di autenticazione**
dopo la password. Ogni codice funziona una sola volta. Gli altri dispositivi
vengono disconnessi; i token API continuano a funzionare, controlla quindi
sotto **Token API** di conoscerli tutti.

![Account](../images/screenshots/account.png){ .screenshot }

Se **Secondo fattore** manca sulla pagina, il gestore ha disattivato la
funzione per l’intero server.

## Disattivarlo {#off}

1. Apri **Account**.
2. In **Secondo fattore** clicca **Disattiva**, inserisci la tua password e
   conferma con **Disattiva**.

Se il tuo ruolo richiede un secondo fattore, la società è bloccata per te
finché non ne configuri uno nuovo.

## Telefono perso {#lost}

Senza l’app non puoi accedere. Chiedi al gestore della piattaforma di
reimpostare il secondo fattore nel pannello di amministrazione (**Reimposta
il secondo fattore** sul tuo utente), poi accedi con la password e
configuralo di nuovo sul nuovo telefono.
