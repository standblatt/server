# Prenotazioni

**Prenotazioni** blocca bersagli dello stand della manifestazione per un periodo, per esempio per un allenamento o un gruppo. È la pagina del modulo *Prenotazioni*, che richiede uno stand e *Assegnazione dei bersagli*.

![Prenotazioni](../images/screenshots/reservations.png){ .screenshot }

**Nuova prenotazione** chiede:

- **Descrizione** e, con più stand, lo **Stand di tiro**.
- **Bersagli**: un elenco come `5` o `1, 5, 7-10`.
- **Da** e **A**: il periodo. Le prenotazioni sullo stesso bersaglio non
  possono sovrapporsi; una dopo l’altra va bene.
- **Mostra come prenotato (minuti prima)**: anticipo a partire dal quale i
  bersagli compaiono prenotati nella dashboard e nel chiosco.

L’elenco mostra un blocco per giorno in ordine di tempo. Segna una
prenotazione come *attivo* dal suo tempo di preavviso e come *conclusa* in
seguito, e una striscia di piccole caselle mostra quali bersagli del
poligono occupa (dalla larghezza di un tablet); **mostra passate** aggiunge
quelle concluse. Il suo menu offre **Libera i bersagli**, **Modifica**,
**copia** ed **Elimina**.

Le prenotazioni appartengono allo stand. Una manifestazione mostra quelle
comprese tra il suo primo e il suo ultimo giorno di tiro, anche se inserite
in un’altra manifestazione sullo stesso stand, e ne accetta di nuove solo
per questo periodo. In una manifestazione chiusa la pagina le mostra tutte e
non si può più modificare nulla.

I bersagli prenotati si possono comunque assegnare a un tiratore dopo una
conferma. Il server annuncia da sé inizio e fine delle prenotazioni, così
gli schermi cambiano senza ricaricare.

## Liberare i bersagli in anticipo {#release}

I bersagli che non servono più prima della fine sono subito liberi, per i
tiratori e per nuove prenotazioni. La prenotazione resta nell’elenco con
l’ora, *liberata alle 10:41*.

- **Prenotato online con tiratori annunciati**: quando tutti hanno finito,
  perché tutti i risultati sono inseriti o con *Termina il tiro*, tutti i
  bersagli vengono liberati.
- **Prenotato online senza tiratori annunciati**: quando un tiratore
  iscritto per la società della prenotazione finisce su un bersaglio
  riservato, questo bersaglio viene liberato; gli altri restano riservati.
- **Tutto il resto**, per esempio se qualcuno non si presenta o per le
  prenotazioni create a mano: **Libera i bersagli** nel menu.

Le fasce orarie della stessa prenotazione dopo una pausa restano
riservate. Per riservare di nuovo dei bersagli, scegliere **copia**, oppure
**Modifica** se solo una parte dei bersagli è stata liberata.

## Prenotazioni online {#online}

Le richieste aperte che le società esterne inviano tramite la [prenotazione
online](online-booking.md) compaiono nello stesso elenco, segnate
*richiesta*, con i bersagli desiderati in ambra. Una volta confermate
diventano prenotazioni ordinarie a nome della società a cui sono state
assegnate, segnate con un globo; le richieste rifiutate e annullate sono
raccolte sotto l’elenco.

Le fasce orarie consecutive di una prenotazione sugli stessi bersagli
formano una sola riga con tutta la durata. *2 fasce orarie* sulla riga le
apre, per modificare o eliminare una singola fascia; **Elimina** sulla riga
stessa le toglie tutte.
