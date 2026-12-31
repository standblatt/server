# Programme

Programme gehören zu einem Anlass und werden unter **Konfiguration** →
**Programme** verwaltet (Recht *Anlässe konfigurieren*).

![Die Programmliste](../images/screenshots/setup.png){ .screenshot }

## Programme hinzufügen

- **Neues Programm** öffnet eine leere Programmseite.
- **Übernehmen aus … → Programm-Bibliothek**: eine Vorlage der globalen
  Bibliothek, die der Plattformbetreiber pflegt.
- **Übernehmen aus … → Früherer Anlass**: kopiert alle Programme eines
  anderen Anlasses des Vereins, inklusive Kombinationen und
  Sonderpreisen. Programme, deren Name und Variante schon existieren, werden
  übersprungen.
- **Übernehmen aus … → Programmdatei**: importiert eine
  [Programmdatei](../reference/programme-file.md), die aus einem anderen
  Anlass oder Verein exportiert wurde.

## Die Programmseite {#page}

Ein Klick auf ein Programm in der Liste öffnet seine Seite. Sie hat die
Abschnitte des Programms und dazu einen Abschnitt für jedes eingeschaltete
[Modul](events.md#modules), das etwas zu Programmen beiträgt; **Erstellen**
oder **Speichern** unten speichert sie zusammen.

![Programmseite](../images/screenshots/programme-editor.png){ .screenshot }

- **Name** und **Variante**: Programme mit gleichem Namen sind Varianten
  voneinander; ein Schütze meldet sich für eine davon an. Das Namensfeld
  schlägt die Namen der Programme des Anlasses vor, und sobald der Name zu
  einem passt, sagt die Seite, dass du eine Variante anlegst, und warnt,
  wenn der Variantenname leer oder schon vergeben ist.
- **Barcode**: wird für die elektronische Trefferanzeige auf das Standblatt
  gedruckt (siehe [Codes](../reference/codes.md)).
- **Zählt für die Vereinskonkurrenz**, **Auf Kiosk-Anzeigen zeigen** und
  **In der Rangliste per QR-Code zeigen**: nur solange die Module
  *Vereinskonkurrenz*, *Kiosk-Anzeigen* und *Rangliste per QR-Code* an sind.
- **Passen**: Schüsse, Maximalpunkte, ob Mouchen gezählt und ob
  **Einzelschüsse** erfasst werden, pro Passe. Mit Einzelschüssen lässt sich
  jeder Schuss erfassen, und die Passe ist deren Summe, z. B. um sie auf ein
  Formular zu drucken; das Passentotal allein lässt sich weiterhin erfassen.
- **Durchgänge** (Modul *Durchgänge*, siehe unten): wie oft ein Schütze das
  Programm am Anlass schiessen darf.
- **Preise (CHF)**: Nur die angekreuzten Alterskategorien dürfen das
  Programm schiessen. Bei mehreren Durchgängen ist ein zweites Feld pro
  Kategorie der Preis jedes weiteren Durchgangs (*Nachdoppel*); leer heisst
  gleicher Preis, 0 heisst, das Programm wird einmal bezahlt.
- **Auszeichnungen** (Modul *Auszeichnungen*): Name, Art (Kranzkarte,
  Naturalgabe oder Geldpreis, der in bar ausbezahlt wird), Wert und das
  Mindesttotal pro Alterskategorie; lass eine Kategorie leer, wo die
  Auszeichnung nicht verfügbar ist.

Sobald Schützen für ein Programm angemeldet sind, sind die **Passen** fest
(siehe [Warum die Passen gesperrt sind](../explanation/rankings.md#locked));
die Seite sagt das und graut sie aus. Alles andere lässt sich weiterhin
ändern: Name, Variante, Beschreibung, Barcode, die Schalter, Preise,
Passennamen, Namen, Werte und Limiten der Auszeichnungen. Alterskategorien
und Auszeichnungen können **hinzugefügt**, aber nicht entfernt werden.

Der Abschnitt **Einsatz** eines gespeicherten Programms wird bei jeder
Änderung sofort gespeichert, auch wenn schon Schützen angemeldet sind:

- **Aktiv**: Inaktive Programme lassen sich für neue Anmeldungen nicht
  wählen; bestehende behalten sie.
- **Kombinierbar mit**: das Programm, dessen Passen dieses bei der Anmeldung
  übernehmen darf (nicht bei Programmen mit mehreren Durchgängen).
- **Schiessstand** (Anlässe auf mehreren Ständen): der Stand, auf dem das
  Programm geschossen wird, z. B. *Pistole 50 m*; die Anmeldung bietet dann
  nur seine Scheiben an, und Kiosk-Bildschirme gruppieren die Ranglisten
  nach Stand. *beliebig* lässt es offen. Programme verschiedener Stände
  brauchen getrennte Anmeldungen.
- **Druckvorlage** (wenn der Verein [Druckvorlagen](print-forms.md) hat):
  die Vorlage, auf die die Resultate des Programms gedruckt werden; *keine*
  druckt keine Vorlage.

**Sonderpreise** (Modul *Sonderpreise*, siehe unten) folgen als eigener Abschnitt. **Exportieren** oben auf der Seite lädt das Programm als Datei herunter; **Löschen** im Menü des Programms in der Liste geht nur, solange niemand angemeldet ist.

## Durchgänge {#attempts}

Normalerweise schiesst ein Schütze ein Programm einmal pro
Anlass. **Durchgänge pro Schütze** erlaubt mehr, z. B. 3 für einen
Glücksstich mit Nachdoppel am Schützenfest, oder **Unbegrenzt** für ein
Jahresprogramm über die ganze Saison.

- **Zählender Durchgang** bestimmt, welcher Durchgang in Rangliste,
  Vereinskonkurrenz, Sonderpreisen und *Mein Training* zählt: **Der beste**
  (nach den Ranglistenregeln), **Der erste** oder **Der letzte**. Die
  Rangliste zeigt ihn als *2/3*: Der zweite von drei Durchgängen zählt
  (siehe [Durchgänge und der zählende
  Durchgang](../explanation/rankings.md#attempts)).
- **Nur der zählende Durchgang erhält eine Auszeichnung**: ausgeschaltet
  kann jeder Durchgang seine Auszeichnung erhalten (eine Kranzkarte pro
  Nachdoppel); eingeschaltet erhält nur der zählende Durchgang eine, und die
  Auszeichnung wandert, wenn ein besserer Durchgang geschossen wird.
- Bei der Anmeldung zeigt ein Programm mit mehreren Durchgängen einen
  Zähler: Zwei Durchgänge auf einmal sind zwei Resultatkarten, *Durchgang 1*
  und *Durchgang 2*. Weitere Durchgänge lassen sich auch später in einer
  neuen Anmeldung hinzufügen oder indem man unter **Resultate erfassen** ein
  weiteres Resultat erfasst, bis der Schütze keine Durchgänge mehr hat.

Die Anzahl Durchgänge lässt sich ändern, solange Schützen angemeldet sind,
aber nicht unter die Durchgänge, die ein Schütze schon hat. Programme mit
mehreren Durchgängen können nicht kombiniert werden.

Schritt für Schritt für eine Saison: [Ein Jahresprogramm über die Saison
durchführen](../how-to/annual-programme.md).

## Multiplikator {#multiplier}

Mit dem Modul *Multiplikator* gibt **Total multiplizieren** jedem Schützen
einen ganzzahligen Faktor zwischen **Tiefster Faktor** und **Höchster
Faktor**, z. B. eine vor einem Glücksstich gezogene Karte. Das Total ist die
Punktzahl mal den Faktor, überall: Rangliste, Auszeichnungen, Wertungen,
Berichte und Druckvorlagen.

- Der Faktor wird mit den Resultaten erfasst, im Feld **×** der
  Resultatkarte, und ist dort Pflicht. Er gehört dem Schützen für das
  Programm: Er gilt für alle seine Durchgänge, und eine Änderung bei einem
  Durchgang ändert die anderen und deren Auszeichnungen.
- Die Rangliste zeigt ihn in der Spalte **×** und das Total bereits
  multipliziert; bei Gleichstand entscheiden wie üblich die Punkte der
  Passen.
- Im [Resultatimport](../reference/csv-import.md#results) trägt ihn die
  Spalte `multiplier`.
- Der Bereich lässt sich nicht mehr ändern, sobald Schützen angemeldet sind,
  und Programme mit Multiplikator können nicht kombiniert werden.
- *Mein Training* übernimmt die Punkte der Passen ohne den Faktor; nur der
  Rang berücksichtigt ihn.

## Sonderpreise {#special-prizes}

Der Abschnitt **Sonderpreise** auf der Programmseite zeichnet die besten
Ränge jeder Alterskategorie aus, zum Beispiel die Ränge 1–3 in jeder
Kategorie mit mindestens 10 Teilnehmern, wobei nur Schützen zählen, deren
Verein mindestens 4 Teilnehmer in den Programmen mit Sonderpreisen
hat. Übersprungene Schützen machen dem nächsten Platz. **Preisgeld pro
Rang** (z. B. 20 / 10 / 5) fügt die Beträge dem Bericht hinzu. Die genaue
Regel steht in den [Wettkampfregeln](../reference/rules.md#special-prizes);
die Gewinner stehen im Bericht *Sonderpreise* unter
[Statistik](statistics-reports.md).

![Sonderpreise eines Programms](../images/screenshots/special-prizes.png){
.screenshot }

**Sonderpreise speichern** speichert sie; Ränge 0 schaltet die Sonderpreise aus. Die Einstellungen lassen sich jederzeit ändern, bis der Anlass abgeschlossen ist.
