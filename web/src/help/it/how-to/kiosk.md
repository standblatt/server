# Mostrare le classifiche su uno schermo nella sala

Ti serve quando tiratori e spettatori devono seguire le classifiche in
diretta su uno schermo allo stand. Lo schermo ha bisogno di un browser e di
internet, nessun accesso. Configurarlo richiede il permesso *Configurare le
manifestazioni* (vedi [Ruoli](../user-guide/users.md#roles)).

1. In **Configurazione** → **Moduli** della manifestazione, attiva *Display
   chiosco*.
2. Apri **Display chiosco** nella configurazione.
3. Inserisci un nome per lo schermo (p. es. *Hall 1*), scegli **Scuro** o
   **Chiaro** e, se lo schermo non deve usare la lingua della
   manifestazione, una lingua. In una manifestazione con più stand, scegli
   lo stand che lo schermo mostra, o *Tutti gli stand*. Per un link che le
   persone aprono sul cellulare, vedi [Cellulari](#phones).
4. Clicca su **Crea link chiosco**. Il link si apre con il suo codice QR:
   **Copia link**, oppure scarica il **codice QR** per un avviso allo
   stand. La lista conserva entrambi: i pulsanti per copiare e per il codice
   QR accanto a uno schermo li mostrano di nuovo.
5. Apri il link in un browser sullo schermo e clicca il pulsante **Schermo
   intero** in alto a destra.

![Schermo chiosco](../images/screenshots/kiosk.png){ .screenshot }

Lo schermo si aggiorna in diretta e si ricollega da solo dopo
un’interruzione di rete.

## Scegliere cosa mostra lo schermo {#content}

- Un programma compare solo se **Mostra sugli schermi chiosco** è attivo
  sulla sua pagina del programma (è attivo per i nuovi programmi). Le pagine
  del personale, il PDF e il CSV lo classificano comunque.
- Una classifica generale compare con **Mostra sugli schermi chiosco** nel
  suo editor (vedi [Classifiche
  generali](../user-guide/classifications.md)).
- Con l’assegnazione dei bersagli, **Mostra lo stato dei bersagli sulle
  classifiche** in **Display chiosco** aggiunge lo stato dei bersagli sopra
  le classifiche.

## Cellulari {#phones}

Il link chiosco funziona anche su un cellulare, p. es. tramite un codice QR
allo stand. Su cellulare e tablet la pagina scorre, un campo di ricerca
filtra le classifiche per nome o società e, con più di due classifiche,
all’inizio sono compresse: tocca un titolo per aprirla. Su uno schermo
grande tutto resta aperto e non c’è il campo di ricerca. Due scelte in
**Crea link chiosco** cambiano questo per ogni dimensione dello schermo:

- *Compresse su cellulare*, *Sempre compresse* o *Mai compresse*
- *Ricerca su cellulare*, *Ricerca sempre* o *Senza ricerca*

## Scorrere le classifiche intere {#scroll}

Uno schermo nella sala mostra di ogni classifica quanto ci sta. Per un link
che le persone aprono da sole, p. es. una pagina pubblica in diretta sul
sito della società, scegli *Scorri le classifiche intere* invece di *Adatta
allo schermo* in **Crea link chiosco**: la pagina mostra allora ogni riga di
ogni classifica e scorre anche sugli schermi grandi. Per modificare un link
esistente, aggiungi `&scroll=on` al suo indirizzo.

## Fermare uno schermo {#revoke}

Clicca **revoca** accanto allo schermo nell’elenco in **Display chiosco**:
il link smette subito di funzionare. *visto l’ultima volta* indica quando
uno schermo ha caricato dati l’ultima volta. Le parti del link sono elencate
in [Link senza accesso](../reference/links.md).
