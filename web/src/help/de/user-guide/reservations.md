# Reservationen

**Reservationen** sperrt Scheiben des Schiessstands des Anlasses für eine Zeit, zum Beispiel für ein Training oder eine Gruppe. Es ist die Seite des Moduls *Reservationen*, das einen Schiessstand und die *Scheibenzuteilung* braucht.

![Reservationen](../images/screenshots/reservations.png){ .screenshot }

**Neue Reservation** fragt nach:

- **Beschreibung** und, bei mehreren Schiessständen, dem **Schiessstand**.
- **Scheiben**: eine Liste wie `5` oder `1, 5, 7-10`.
- **Von** und **Bis**: der Zeitraum. Reservationen auf derselben Scheibe
  dürfen sich nicht überschneiden; direkt hintereinander geht.
- **Als reserviert zeigen (Minuten vorher)**: Vorlaufzeit, ab der die
  Scheiben im Dashboard und im Kiosk als reserviert erscheinen.

Die Liste zeigt pro Tag einen Block in zeitlicher Reihenfolge. Sie markiert
eine Reservation ab ihrer Vorlaufzeit als *aktiv* und danach als *vorbei*,
und ein Streifen kleiner Kästchen zeigt, welche Scheiben des Stands sie
belegt (ab Tablet-Breite); **vergangene zeigen** fügt die vergangenen
hinzu. Ihr Menü bietet **Scheiben freigeben**, **Bearbeiten**, **Kopieren**
und **Löschen**.

Reservationen gehören zum Schiessstand. Ein Anlass zeigt jene zwischen
seinem ersten und seinem letzten Schiesstag, auch wenn sie in einem anderen
Anlass auf demselben Stand erfasst wurden, und nimmt neue nur für diese Zeit
an. In einem abgeschlossenen Anlass zeigt die Seite alle davon, und nichts
kann mehr geändert werden.

Reservierte Scheiben lassen sich nach einer Bestätigung trotzdem einem
Schützen zuweisen. Der Server kündigt Beginn und Ende von Reservationen
selbst an, so wechseln die Bildschirme ohne Neuladen.

## Scheiben vorzeitig freigeben {#release}

Scheiben, die vor dem Ende nicht mehr gebraucht werden, sind sofort wieder
frei, für Schützen und für neue Reservationen. Die Reservation bleibt mit
der Uhrzeit in der Liste, *freigegeben um 10:41*.

- **Online reserviert mit angemeldeten Schützen**: Sind alle fertig, weil
  alle Resultate erfasst sind oder über *Schiessen beenden*, werden alle
  Scheiben freigegeben.
- **Online reserviert ohne angemeldete Schützen**: Ist ein Schütze, der für
  den Verein der Buchung angemeldet ist, auf einer reservierten Scheibe
  fertig, wird diese Scheibe freigegeben; die anderen bleiben reserviert.
- **Alles andere**, zum Beispiel wenn jemand nicht erscheint oder bei von
  Hand erstellten Reservationen: **Scheiben freigeben** im Menü.

Zeitblöcke derselben Buchung nach einer Pause bleiben reserviert. Um
Scheiben wieder zu reservieren, **Kopieren** wählen, oder **Bearbeiten**,
wenn nur ein Teil der Scheiben freigegeben wurde.

## Online-Reservationen {#online}

Offene Anfragen, die externe Vereine über die
[Online-Reservation](online-booking.md) schicken, stehen in derselben Liste,
mit der Markierung *angefragt* und den gewünschten Scheiben in Amber. Nach
der Bestätigung werden sie zu gewöhnlichen Reservationen mit dem Namen des
zugeordneten Vereins und einem Globus als Markierung; abgelehnte und
stornierte Anfragen sind unter der Liste eingeklappt.

Aufeinanderfolgende Zeitblöcke einer Buchung auf denselben Scheiben sind
eine Zeile mit der ganzen Zeit. *2 Zeitblöcke* auf der Zeile klappt sie auf,
um einen einzelnen Zeitblock zu bearbeiten oder zu löschen; **Löschen** auf
der Zeile selbst entfernt alle.
