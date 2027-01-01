# Segnaposto dei modelli

Un [modello di stampa](../user-guide/print-forms.md) stampa al posto di un
segnaposto come `{{shooter.name}}` il suo valore. Un segnaposto senza valore
non stampa nulla; lo stesso vale per uno che la [fonte di
dati](../user-guide/print-forms.md#source) del modello non conosce. In un
elemento ripetuto, `#` conta 1, 2, 3, …: `{{s1.shot#}}` stampa
`{{s1.shot1}}`, `{{s1.shot2}}`, ….

## Ogni fonte di dati {#common}

| Segnaposto | Campo | Esempio |
|---|---|---|
| `{{shooter.name}}` | Nome (prima il cognome) | Example Anna |
| `{{shooter.lastname}}` | Cognome | Example |
| `{{shooter.firstname}}` | Nome | Anna |
| `{{shooter.license}}` | Numero di licenza | 123456 |
| `{{shooter.birthday}}` | Data di nascita | 02.06.1985 |
| `{{shooter.birthyear}}` | Anno di nascita | 1985 |
| `{{shooter.postalcode}}` | NPA | 9999 |
| `{{shooter.city}}` | Località | Hilltown |
| `{{category}}` | Categoria d’età | Élite |
| `{{club}}` | Società | SG Hilltown |
| `{{club.ssv}}` | Numero FST | 1.23.4.56 |
| `{{event.name}}` | Manifestazione | Programma annuale 2027 |
| `{{event.date}}` | Data: il giorno in cui il tiratore si è iscritto; sugli attestati di una classificazione il giorno della stampa | 12.05.2027 |
| `{{event.organizer}}` | Organizzatore | SG Hilltown |
| `{{today}}` | Oggi, nel fuso orario della manifestazione | 12.05.2027 |

## Risultati di un programma {#results}

Modelli dei programmi e carte corona.

| Segnaposto | Campo | Esempio |
|---|---|---|
| `{{programme}}` | Programma, con la sua variante | Obbligatorio |
| `{{lane}}` | Bersaglio | 7 |
| `{{registration}}` | Numero d’iscrizione | 1042 |
| `{{total}}` | Totale | 85 |
| `{{mouches}}` | Mouches | 3 |
| `{{multiplier}}` | Moltiplicatore, per i programmi che ne hanno uno | 1 |
| `{{s1}}`, `{{s2}}`, … | Serie 1, 2, … | 47 |
| `{{s1.mouches}}`, … | Mouches serie 1, … | 1 |
| `{{s1.shot1}}`, `{{s1.shot#}}`, … | colpi singoli della serie 1 (serie con **Colpi singoli**) | 5 |
| `{{award}}` | Distinzione | Carta |
| `{{award.value}}` | Valore della distinzione | CHF 12.00 |
| `{{award.value.words}}` | Valore in lettere, nella lingua della manifestazione | dodici franchi |

`{{award.value}}` e `{{award.value.words}}` restano vuoti a meno che *Stampa
il valore della distinzione sulle carte corona* sia attivo e la distinzione
abbia un valore.

## Un’iscrizione {#registration}

Fogli di stand, strisce di controllo, fogli dei risultati e documenti
d’iscrizione.

| Segnaposto | Campo | Esempio |
|---|---|---|
| `{{category.short}}` | Categoria d’età, abbreviata | E |
| `{{range}}` | Stand del bersaglio, per le manifestazioni su più stand | Rifle 300 m |
| `{{lane}}` | Bersaglio | 7 |
| `{{registration}}` | Numero d’iscrizione | 1042 |
| `{{registration.code}}` | Codice QR dell’iscrizione (il [codice d’iscrizione](codes.md)) | REGCODEAAAA1042AAAAL123456 |
| `{{programmes}}` | Programmi, separati da virgola | Obbligatorio, Tiro in campagna |
| `{{passes}}` | Serie: `P1 P2` per programma, `P0` per un programma che prende le sue serie da un altro, `*` sulle serie che vengono prese | P1 P2 + P0 |
| `{{p1.title}}`, `{{p2.title}}`, `{{p#.title}}`, … | titolo del primo, secondo, … programma | Obligatory |
| `{{p1.shots}}`, … | il suo numero di colpi | 20 |
| `{{p1.barcode}}`, … | il suo codice a barre | 123456 |
| `{{p1.combined}}`, … | il programma da cui riprende le serie | Field match |
| `{{p1.s1}}`, `{{p1.s2}}`, … | le sue serie 1, 2, … | 47 |
| `{{p1.total}}`, `{{p1.max}}`, … | il suo totale e il massimo | 85 |
| `{{p1.award}}`, … | la sua distinzione | Card |
| `{{ranking.url}}` | indirizzo della [classifica pubblica](../how-to/public-ranking.md) | https://example.org/r/… |
| `{{ranking.title}}` | Testo accanto al codice QR per la classifica, nella lingua della manifestazione | Your rank and the ranking |

Serie, totale, massimo e distinzione di un programma sono vuoti finché non
ha risultati. I due campi della classifica sono vuoti finché non tutti i
programmi hanno risultati e finché il modulo *Classifica tramite codice QR*
è disattivato.

## Un rango {#rank}

Diplomi.

| Segnaposto | Campo | Esempio |
|---|---|---|
| `{{rank}}` | Rango | 1 |
| `{{total}}` | Totale | 98 |
| `{{ranking}}` | Classifica: il programma o la classifica generale | Campionato di sezione |
| `{{class}}` | Classe della classifica generale; vuoto per un programma | Juniori |

Un diploma di un programma compila anche ogni segnaposto di [Risultati di un
programma](#results) dal tentativo che conta.

## Elementi {#elements}

| Elemento | Stampa |
|---|---|
| *Testo libero* | il suo testo, con eventuali segnaposto |
| *Codice QR* | il suo valore come codice QR |
| *Codice a barre* | il suo valore come codice a barre Code 128 |
| *Linea* | una linea |
| *Programmi con codici a barre* | tutti i programmi di un’iscrizione con colpi e codice a barre (vedi [Elenchi di programmi](../user-guide/print-forms.md#lists)) |
| *Risultati di tutti i programmi* | tutti i programmi di un’iscrizione con serie, totale e distinzione |
| immagine | un’immagine della [biblioteca di immagini](../user-guide/print-forms.md#images) della società |
