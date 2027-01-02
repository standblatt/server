# Accedere con una passkey o una chiave di sicurezza

Ti serve se per il tuo account la sola password non basta, o se vuoi
accedere senza digitarla: con una chiave di sicurezza come una YubiKey,
oppure con il telefono o il computer. La chiave funziona solo al vero
indirizzo di Standblatt, mai su una pagina di accesso contraffatta.

## Aggiungere una chiave {#add}

1. Apri **Account** (nel menu utente in fondo alla barra laterale, nella
   pagina iniziale o nella barra laterale di Il mio allenamento).
2. Sotto **Passkey e chiavi di sicurezza** fai clic su **Aggiungi passkey**.
3. Inserisci un **Nome** che ti permetta di riconoscere la chiave e la tua
   password, poi fai clic su **Continua**.
4. Segui il browser: inserisci la chiave di sicurezza, digita il suo PIN e
   toccala. Per una passkey sul telefono o sul computer usa l’impronta, il
   volto o il PIN del dispositivo.

Da ora la sola password non basta più per accedere. Gli altri dispositivi
vengono disconnessi; i token API continuano a funzionare, controlla quindi
sotto **Token API** di conoscerli tutti. Un account è protetto o dalle
passkey o da un’[app di autenticazione](two-factor.md); se usi l’app,
disattivala prima.

Una chiave di sicurezza senza PIN ne riceve uno in questo passaggio; te lo
chiede il browser.

Se il tuo account ha un indirizzo e-mail confermato, Standblatt ti segnala
ogni nuova chiave per e-mail.

Aggiungi una seconda chiave e conservala in un luogo sicuro, nel caso
perdessi la prima.

## Accedere {#login}

Nella pagina di accesso hai due possibilità:

- **Solo chiave**: fai clic su **Usa una passkey o una chiave di sicurezza**
  e segui il browser. Non inserisci nessun nome utente, la chiave conosce il
  tuo account. Ti chiede il suo PIN, l’impronta o il volto.
- **Password e chiave**: inserisci il nome utente e fai clic su
  **Continua**, poi inserisci la password e fai clic su **Accedi**; il
  browser chiede poi la chiave.

## Rimuovere una chiave {#remove}

Sotto **Passkey e chiavi di sicurezza** fai clic sul cestino accanto alla
chiave e inserisci la password. Anche gli altri dispositivi vengono
disconnessi. Senza nessuna chiave basta di nuovo la sola password.

## Chiave persa {#lost}

Se hai una seconda chiave, accedi con quella e rimuovi subito quella persa.

Altrimenti chiedi al gestore di reimpostare il secondo fattore nel pannello
di amministrazione. Poi accedi con la password e aggiungi una nuova
chiave. Una nuova password tramite **Password dimenticata?** non sostituisce
la chiave.

## Il pulsante manca {#missing}

Le passkey richiedono un browser aggiornato e un indirizzo HTTPS. Aggiorna
il browser. Se manca il pulsante per aggiungere una chiave, il tuo account è
protetto da un’app di autenticazione.
