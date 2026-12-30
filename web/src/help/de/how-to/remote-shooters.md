# Vereine per Fernwettkampf mitmachen lassen

Das brauchst du, wenn Schützen eines anderen Vereins das Programm auf ihrem
eigenen Stand schiessen und die Resultate einschicken. Sie werden zusammen
mit allen anderen rangiert, und ein Abzeichen **R** zeigt, wo geschossen
wurde. Zum Einschalten braucht es das Recht *Anlässe konfigurieren* (siehe
[Rollen](../user-guide/users.md#roles)).

## Einschalten {#module}

Schalte unter **Konfiguration** → **Module** des Anlasses **Fernwettkampf**
ein.

## Die Schützen anmelden {#register}

Weisst du im Voraus, wer mitmacht, melde die Schützen am Desk an wie alle
anderen (siehe [Dashboard](../user-guide/dashboard.md)) und setze das
Häkchen **Schiesst auswärts (fern)**. Die Scheiben verschwinden aus dem
Dialog: Ein Fernschütze belegt nie eine. Bis die Resultate da sind, steht
der Schütze im Dashboard unter *Fern*, nicht unter *Wartend*.

Du kannst diesen Schritt auch weglassen: Wer ein Resultat erhält, ist damit
angemeldet.

## Die Resultate erfassen {#results}

- **Angemeldete Schützen:** Klicke im Dashboard unter *Fern* auf den
  Schützen und erfasse die Passen.
- **Eine Liste des Vereins:** Setze auf **Resultate erfassen** das Häkchen
  **Auswärts geschossen (fern)** und erfasse Schütze um Schütze. Das Häkchen
  bleibt für die nächsten Schützen gesetzt; entferne es, bevor du Resultate
  von deinem Stand erfasst.
- **Eine Datei:** Ergänze im
  [Resultatimport](../reference/csv-import.md#results) die Spalte `remote`
  mit `yes`.

Ist ein Schütze für das Programm bereits ohne Vermerk angemeldet, wird ein
Fernresultat abgelehnt. Öffne die Anmeldung, setze das Häkchen **Schiesst
auswärts (fern)**, speichere und erfasse das Resultat nochmals.

## Was der Vermerk bewirkt {#mark}

- Ranglisten, Wertungen, Kiosk-Anzeigen und das Ranglisten-PDF zeigen **R**
  hinter dem Namen und erklären es über der Tabelle (*Remote =
  Fernwettkampf*); die Ranglisten-CSV hat die Spalte *Fern*.
- Bei mehreren Durchgängen gilt der Vermerk des Durchgangs, der zählt. Eine
  Wertung zeigt ihn, sobald eines der zählenden Resultate auswärts
  geschossen wurde.
- Ränge, Auszeichnungen, Sonderpreise und die Vereinskonkurrenz
  berücksichtigen Fernresultate wie alle anderen.

Um den Vermerk zu korrigieren, öffne die Anmeldung, ändere das Häkchen und
speichere. Das Modul lässt sich nicht ausschalten, solange eine Anmeldung
den Vermerk hat.
