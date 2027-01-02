# Dashboard

La dashboard è la vista dell’accoglienza di una manifestazione: chi tira su
quale bersaglio, chi aspetta, chi ha finito.

![Dashboard](../images/screenshots/dashboard.png){ .screenshot }

- **Al tiro**: iscrizioni su un bersaglio, con il tempo dall’inizio, i
  pulsanti **Risultati**, **Modifica** e **Termina**. Se il modulo
  *Distribuzione munizioni* è attivo, **Munizione** registra che sono state
  consegnate e poi lo mostra un badge verde *munizione* (vedi
  [Aiutanti](helpers.md)).
- **In attesa**: iscrizioni senza bersaglio (per esempio quando tutti i
  bersagli sono occupati). Senza [assegnazione dei
  bersagli](events.md#modules) (o senza stand) non ci sono bersagli né *Al
  tiro*: l’elenco si chiama allora **Iscritti** e offre **Risultati**,
  **Modifica** e **Termina**; un’iscrizione lo lascia appena i suoi
  risultati sono completi.
- **A distanza**: i tiratori che tirano altrove e i cui risultati mancano
  ancora, quando il modulo *Gara a distanza* è attivo (vedi [Far partecipare
  società a distanza](../how-to/remote-shooters.md)).
- **Terminati**: iscrizioni i cui programmi hanno tutti i risultati, con il
  badge *distinzioni da consegnare*, che apre il dialogo dei risultati per
  la consegna, o poi *distinzioni consegnate* (vedi
  [Risultati](results.md#handout)).
- **Bersagli**: ogni bersaglio è *libero*, *occupato* (con il tiratore),
  *prenotato* (con la prenotazione e la sua fine) o *fuori servizio*. Una
  prenotazione compare a partire dal suo anticipo. Una manifestazione su più
  stand mostra una griglia per stand, e la finestra d’iscrizione raggruppa i
  bersagli per stand; un tiratore che passa a un altro stand viene concluso
  e iscritto di nuovo lì.
- Le cifre in alto contano le iscrizioni in attesa, al tiro, a distanza e
  concluse.
- **Iscrizioni oggi** mostra quanti tiratori si sono iscritti in ogni ora
  del giorno, fino a quella attuale. I tiratori a distanza non sono contati.
- *In attesa* e *Concluso* mostrano 50 iscrizioni per pagina; le frecce
  sotto l’elenco sfogliano le pagine.

Tutto si aggiorna in diretta; il punto accanto a **in diretta**
nell’intestazione mostra la connessione (vedi [Aggiornamenti in
diretta](../explanation/data.md#live)). Senza connessione una barra rossa lo
segnala e non si può salvare nulla (vedi
[Offline](../explanation/data.md#offline)).

## Cercare e scansionare

Il campo di ricerca resta in alto durante lo scorrimento. ++f4++ porta al
campo da qualsiasi punto della dashboard.

![Ricerca](../images/screenshots/search.png){ .screenshot }

- Digita un **numero di licenza** (solo cifre, zeri iniziali facoltativi),
  un **nome** (parte del nome o del cognome) o **nome e cognome** in
  qualsiasi ordine.
- Ogni risultato offre **Iscrivi &lt;società&gt;** per ogni società del
  tiratore, **Apri iscrizione** se il tiratore è attualmente iscritto, o
  **Risultati** se ha finito di sparare.
- **Prenotato** sotto un nome mostra i bersagli e l’orario prenotati online
  oggi per il tiratore o la sua società. L’indicazione sparisce appena il
  tiratore è iscritto.
- **Nuovo tiratore** crea un tiratore e apre subito l’iscrizione.
- Uno scanner manuale che legge il [codice
  d’iscrizione](../reference/codes.md) su un foglio di stand o una striscia
  di controllo digita il codice e Invio: i risultati di quell’iscrizione si
  aprono direttamente.

Tutti i tasti: [Tastiera e scanner](../reference/shortcuts.md#dashboard).

## Terminare il tiro

**Termina** chiude un’iscrizione prima che tutti i risultati siano presenti, per esempio quando un tiratore rinuncia o consegna i bersagli più tardi. L’iscrizione passa a *Concluso* e il suo bersaglio si libera; i risultati mancanti si possono ancora registrare.
