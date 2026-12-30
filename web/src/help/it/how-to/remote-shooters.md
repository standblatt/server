# Far partecipare società a distanza

Ti serve quando i tiratori di un’altra società tirano il programma nel
proprio stand e inviano i risultati. Sono classificati insieme a tutti gli
altri, e un badge **R** indica dove hanno tirato. Per attivarlo serve il
permesso *Configurare le manifestazioni* (vedi
[Ruoli](../user-guide/users.md#roles)).

## Attivarlo {#module}

In **Configurazione** → **Moduli** della manifestazione, attiva **Gara a
distanza**.

## Iscrivere i tiratori {#register}

Se sai in anticipo chi partecipa, iscrivi i tiratori all’accoglienza come
tutti gli altri (vedi [Dashboard](../user-guide/dashboard.md)) e spunta
**Tira altrove (a distanza)**. I bersagli spariscono dalla finestra: un
tiratore a distanza non ne occupa mai uno. Finché non arrivano i risultati,
il tiratore figura sotto *A distanza* sulla dashboard, non sotto *In
attesa*.

Puoi anche saltare questo passo: registrare un risultato iscrive il
tiratore.

## Registrare i risultati {#results}

- **Tiratori iscritti:** clicca sul tiratore sotto *A distanza* sulla
  dashboard e registra le serie.
- **Un elenco della società:** su **Registra risultati**, spunta **Tirato
  altrove (a distanza)** e registra un tiratore dopo l’altro. La spunta
  resta per i tiratori seguenti; toglila prima di registrare risultati
  tirati nel tuo stand.
- **Un file:** aggiungi la colonna `remote` con `yes` all’[importazione dei
  risultati](../reference/csv-import.md#results).

Se un tiratore è già iscritto al programma senza il contrassegno, un
risultato a distanza viene rifiutato. Apri l’iscrizione, spunta **Tira
altrove (a distanza)**, salva e registra di nuovo il risultato.

## Che cosa fa il contrassegno {#mark}

- Le classifiche, le classifiche generali, i display chiosco e il PDF della
  classifica mostrano **R** dopo il nome e lo spiegano sopra la tabella
  (*Remote = gara a distanza*); il CSV della classifica ha la colonna *A
  distanza*.
- Con più tentativi vale il contrassegno del tentativo che conta. Una
  classifica generale lo mostra appena uno dei risultati conteggiati è stato
  tirato a distanza.
- Ranghi, distinzioni, premi speciali e concorso di sezione considerano i
  risultati a distanza come tutti gli altri.

Per correggere il contrassegno, apri l’iscrizione, cambia la spunta e
salva. Il modulo non si può disattivare finché un’iscrizione ha il
contrassegno.
