# Die Ranglisten auf einem Bildschirm in der Halle zeigen

Das brauchst du, wenn Schützen und Zuschauer die Live-Ranglisten auf einem
Bildschirm am Schiessstand verfolgen sollen. Der Bildschirm braucht einen
Browser und Internet, keine Anmeldung. Für das Einrichten braucht es das
Recht *Anlässe konfigurieren* (siehe
[Rollen](../user-guide/users.md#roles)).

1. Schalte unter **Konfiguration** → **Module** des Anlasses
   *Kiosk-Anzeigen* ein.
2. Öffne **Kiosk-Anzeigen** in der Konfiguration.
3. Gib einen Namen für den Bildschirm ein (z. B. *Halle 1*), wähle
   **Dunkel** oder **Hell** und, wenn der Bildschirm nicht die Sprache des
   Anlasses verwenden soll, eine Sprache. Bei einem Anlass mit mehreren
   Schiessständen wähle den Schiessstand, den der Bildschirm zeigt, oder
   *Alle Stände*. Für einen Link, den die Leute am Handy öffnen, siehe
   [Handy](#phones).
4. Klicke auf **Kiosk-Link erstellen**. Der Link öffnet sich mit seinem
   QR-Code: **Link kopieren** oder den **QR-Code** für einen Aushang im
   Stand herunterladen. Die Liste behält beides: Die Knöpfe zum Kopieren und
   für den QR-Code neben einem Bildschirm zeigen sie wieder.
5. Öffne den Link in einem Browser auf dem Bildschirm und klicke oben rechts
   auf den Knopf **Vollbild**.

![Kiosk-Bildschirm](../images/screenshots/kiosk.png){ .screenshot }

Der Bildschirm aktualisiert sich live und verbindet sich nach einem
Netzunterbruch selbst wieder.

## Wählen, was der Bildschirm zeigt {#content}

- Ein Programm erscheint nur, solange **Auf Kiosk-Anzeigen zeigen** auf
  seiner Programmseite an ist (bei neuen Programmen ist es an). Seiten des
  Personals, PDF und CSV rangieren es trotzdem.
- Eine Wertung erscheint mit **Auf Kiosk-Anzeigen zeigen** in ihrem Editor
  (siehe [Wertungen](../user-guide/classifications.md)).
- Mit Scheibenzuteilung fügt **Scheibenstatus auf den Ranglisten zeigen**
  unter **Kiosk-Anzeigen** den Scheibenstatus über den Ranglisten hinzu.

## Handy {#phones}

Der Kiosk-Link funktioniert auch am Handy, z. B. über einen QR-Code im
Stand. Auf Handy und Tablet scrollt die Seite, ein Suchfeld filtert die
Ranglisten nach Name oder Verein, und bei mehr als zwei Ranglisten sind sie
zuerst eingeklappt: Tippe auf einen Titel, um sie zu öffnen. Auf einem
grossen Bildschirm bleibt alles offen und es gibt kein Suchfeld. Zwei
Auswahlen bei **Kiosk-Link erstellen** ändern das für jede Bildschirmgrösse:

- *Am Handy eingeklappt*, *Immer eingeklappt* oder *Nie eingeklappt*
- *Suche am Handy*, *Immer Suche* oder *Keine Suche*

## Ganze Ranglisten durchscrollen {#scroll}

Ein Bildschirm in der Halle zeigt von jeder Rangliste so viel, wie Platz
hat. Für einen Link, den die Leute selber öffnen, z. B. eine öffentliche
Live-Seite auf der Website des Vereins, wähle bei **Kiosk-Link erstellen**
statt *An Bildschirm anpassen* die Option *Ganze Ranglisten scrollen*: Die
Seite zeigt dann jede Zeile jeder Rangliste und lässt sich auch auf grossen
Bildschirmen scrollen. Um einen bestehenden Link zu ändern, hänge
`&scroll=on` an seine Adresse an.

## Einen Bildschirm stoppen {#revoke}

Klicke in der Liste unter **Kiosk-Anzeigen** neben dem Bildschirm auf
**widerrufen**: Der Link funktioniert sofort nicht mehr. *zuletzt gesehen*
sagt, wann ein Bildschirm zuletzt Daten geholt hat. Die Teile des Links
stehen unter [Links ohne Anmeldung](../reference/links.md).
