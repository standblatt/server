# Programmi

I programmi appartengono a una manifestazione e si gestiscono sotto
**Configurazione** → **Programmi** (diritto *Configurare le
manifestazioni*).

![L’elenco dei programmi](../images/screenshots/setup.png){ .screenshot }

## Aggiungere programmi

- **Nuovo programma** apre una pagina di programma vuota.
- **Aggiungi da … → Biblioteca dei programmi**: un modello della biblioteca
  globale, curata dal gestore della piattaforma.
- **Aggiungi da … → Manifestazione precedente**: copia tutti i programmi di
  un’altra manifestazione della società, comprese combinazioni e premi
  speciali. I programmi il cui nome e variante esistono già vengono saltati.
- **Aggiungi da … → File di programma**: importa un [file di
  programma](../reference/programme-file.md) esportato da un’altra
  manifestazione o società.

## La pagina del programma {#page}

Un clic su un programma nell’elenco apre la sua pagina. Contiene le sezioni
del programma, più una sezione per ogni [modulo](events.md#modules) attivato
che aggiunge qualcosa ai programmi; **Crea** o **Salva** in fondo le salva
insieme.

![Pagina del programma](../images/screenshots/programme-editor.png){
.screenshot }

- **Nome** e **Variante**: i programmi con lo stesso nome sono varianti
  l’uno dell’altro; un tiratore si iscrive a una di esse. Il campo del nome
  propone i nomi dei programmi della manifestazione, e appena il nome
  corrisponde a uno di essi la pagina dice che stai creando una variante e
  avvisa se il nome della variante è vuoto o già usato.
- **Codice a barre**: stampato sul foglio di stand per la segnalazione
  elettronica (vedi [Codici](../reference/codes.md)).
- **Conta per il concorso di sezione**, **Mostra sugli schermi chiosco** e
  **Mostra nella classifica tramite codice QR**: solo finché i moduli
  *Concorso di sezione*, *Display chiosco* e *Classifica tramite codice QR*
  sono attivati.
- **Serie**: colpi, punti massimi, se si contano le mouche e se si
  registrano i **Colpi singoli**, per serie. Con i colpi singoli si può
  registrare ogni colpo e la serie ne è la somma, p. es. per stamparli su un
  modulo; il totale della serie da solo si può ancora registrare.
- **Tentativi** (modulo *Tentativi*, vedi sotto): quante volte un tiratore
  può tirare il programma nella manifestazione.
- **Prezzi (CHF)**: solo le categorie d’età selezionate possono tirare il
  programma. Con più tentativi, un secondo campo per categoria è il prezzo
  di ogni tentativo supplementare (*rachat*); vuoto significa lo stesso
  prezzo, 0 significa che il programma è pagato una volta.
- **Distinzioni** (modulo *Distinzioni*): nome, tipo (carta corona, premio
  in natura o premio in denaro pagato in contanti), valore e totale minimo
  per categoria d’età; lascia vuota una categoria dove la distinzione non è
  disponibile.

Non appena dei tiratori sono iscritti a un programma, le **serie** sono
fisse (vedi [Perché le serie sono
bloccate](../explanation/rankings.md#locked)); la pagina lo segnala e le
disattiva. Tutto il resto resta modificabile: nome, variante, descrizione,
codice a barre, le opzioni, prezzi, nomi delle serie, nomi, valori e limiti
delle distinzioni. Categorie d’età e distinzioni possono essere **aggiunte**
ma non rimosse.

La sezione **Utilizzo** di un programma salvato viene salvata subito a ogni
modifica, anche con tiratori già iscritti:

- **Attivo**: i programmi inattivi non si possono scegliere per nuove
  iscrizioni; quelle esistenti li mantengono.
- **Combinabile con**: il programma di cui questo può prendere le serie
  all’iscrizione (non per i programmi con più tentativi).
- **Stand di tiro** (manifestazioni su più stand): lo stand su cui si tira
  il programma, p. es. *Pistola 50 m*; l’iscrizione offre allora solo i suoi
  bersagli e gli schermi chiosco raggruppano le classifiche per
  stand. *qualsiasi* lascia la scelta aperta. Programmi di stand diversi
  richiedono iscrizioni separate.
- **Modello di stampa** (quando la società ha dei [modelli di
  stampa](print-forms.md)): il modello su cui vengono stampati i risultati
  del programma; *nessuno* non stampa alcun modello.

I **Premi speciali** (modulo *Premi speciali*, vedi sotto) seguono in una sezione propria. **Esporta** in alto nella pagina scarica il programma come file; **Elimina** nel menu del programma nell’elenco è possibile solo finché nessuno è iscritto.

## Tentativi {#attempts}

Di norma un tiratore tira un programma una volta per
manifestazione. **Tentativi per tiratore** ne consente di più, p. es. 3 per
un bersaglio fortuna con rachat a una festa di tiro, o **Illimitato** per un
programma annuale tirato durante tutta la stagione.

- **Tentativo che conta** decide quale tentativo conta per la classifica, il
  concorso di sezione, i premi speciali e *Il mio allenamento*: **Il
  migliore** (secondo le regole della classifica), **Il primo** o
  **L’ultimo**. La classifica lo mostra come *2/3*: conta il secondo di tre
  tentativi (vedi [I tentativi e il tentativo che
  conta](../explanation/rankings.md#attempts)).
- **Solo il tentativo che conta riceve una distinzione**: disattivato, ogni
  tentativo può ricevere la sua distinzione (una carta corona per rachat);
  attivato, solo il tentativo che conta ne riceve una, e la distinzione
  passa a un tentativo migliore appena viene tirato.
- All’iscrizione, un programma con più tentativi mostra un contatore: due
  tentativi insieme danno due schede di risultati, *Tentativo 1* e
  *Tentativo 2*. Altri tentativi si possono aggiungere anche più tardi in
  una nuova iscrizione, o registrando un altro risultato in **Registra
  risultati**, finché il tiratore non ha più tentativi.

Il numero di tentativi può essere modificato mentre ci sono tiratori
iscritti, ma non al di sotto dei tentativi che un tiratore ha già. I
programmi con più tentativi non possono essere combinati.

Passo per passo per una stagione: [Gestire un programma annuale durante la
stagione](../how-to/annual-programme.md).

## Moltiplicatore {#multiplier}

Con il modulo *Moltiplicatore*, **Moltiplica il totale** dà a ogni tiratore
un fattore intero tra **Fattore più basso** e **Fattore più alto**,
p. es. una carta estratta prima di un bersaglio fortuna. Il totale è il
punteggio moltiplicato per il fattore, ovunque: classifica, distinzioni,
classifiche generali, rapporti e modelli di stampa.

- Il fattore si inserisce con i risultati, nel campo **×** della scheda dei
  risultati, dove è obbligatorio. Appartiene al tiratore per il programma:
  vale per tutti i suoi tentativi, e modificarlo in un tentativo modifica
  gli altri e le loro distinzioni.
- La classifica lo mostra nella colonna **×** con il totale già
  moltiplicato; in caso di parità decidono come di consueto i punti delle
  serie.
- Nell’[importazione dei risultati](../reference/csv-import.md#results) lo
  contiene la colonna `multiplier`.
- L’intervallo non può più cambiare una volta iscritti dei tiratori, e i
  programmi con moltiplicatore non possono essere combinati.
- *Il mio allenamento* riprende i punti delle serie senza il fattore; solo
  il rango ne tiene conto.

## Premi speciali {#special-prizes}

La sezione **Premi speciali** della pagina del programma premia i migliori
ranghi di ogni categoria d’età, per esempio i ranghi 1–3 in ogni categoria
con almeno 10 partecipanti, contando solo i tiratori la cui società ha
almeno 4 partecipanti nei programmi con premi speciali. I tiratori saltati
lasciano posto al successivo. **Premio in denaro per rango** (p. es. 20 / 10
/ 5) aggiunge gli importi al rapporto. La regola esatta è nelle [regole di
gara](../reference/rules.md#special-prizes); i vincitori sono nel rapporto
*Premi speciali* in [Statistiche](statistics-reports.md).

![Premi speciali di un programma](../images/screenshots/special-prizes.png){
.screenshot }

**Salva i premi speciali** li salva; ranghi 0 disattiva i premi speciali. Le impostazioni si possono cambiare in qualsiasi momento finché la manifestazione non è chiusa.
