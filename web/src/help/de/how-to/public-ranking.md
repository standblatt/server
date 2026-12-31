# Schützen einen Link zu ihrem Rang geben

Das brauchst du, wenn Schützen die Rangliste zu Hause finden sollen, auch
Wochen nach dem Anlass. Das Resultatblatt trägt dann einen QR-Code, der auf
eine öffentliche Seite mit dem eigenen Rang des Schützen und der ganzen
Rangliste führt. Für das Einschalten braucht es das Recht *Anlässe
konfigurieren* (siehe [Rollen](../user-guide/users.md#roles)).

## Einschalten {#module}

Schalte unter **Konfiguration** → **Module** des Anlasses **Rangliste per
QR-Code** ein. Ab jetzt trägt jedes gedruckte Resultatblatt den Code; am
Desk ist sonst nichts zu tun. Vorher gedruckte Blätter haben keinen: Drucke
sie neu, wenn ein Schütze ihn möchte.

## Was die Seite zeigt {#page}

![Die Seite hinter dem QR-Code auf einem
Handy](../images/screenshots/public-ranking.png){ .screenshot .phone }

- Die Ränge des Schützen, dem das Blatt gehört, mit Name, Lizenznummer und
  Alterskategorie, und die Ranglisten mit seinen hervorgehobenen Zeilen.
- Die Programme mit **In der Rangliste per QR-Code zeigen** auf ihrer
  Programmseite (bei neuen Programmen eingeschaltet), egal ob eine
  [Kiosk-Anzeige](kiosk.md) sie zeigt, und die Wertungen mit **Auf
  Kiosk-Anzeigen zeigen**. Die Scheiben und der Jahrgang fehlen.
- *Zwischenstand*, solange der Anlass offen ist; die Seite aktualisiert sich
  dann von selbst. Sobald du [den Anlass
  abschliesst](../explanation/closing.md), steht dort *Definitive
  Rangliste*.

!!! note "Namen auf einer öffentlichen Seite"
    Niemand braucht eine Anmeldung, und ein Link lässt sich weitergeben. Sag den Schützen, dass die Rangliste so veröffentlicht wird, vor allem den Eltern von jungen Schützen. Suchmaschinen werden gebeten, die Seite nicht aufzunehmen.

## Zur Website deines Vereins führen {#website}

Wenn die offizielle Rangliste auf der Website deines Vereins steht, öffne
**Rangliste per QR-Code** in der Konfiguration, gib die Adresse ein und
klicke auf **Speichern**. Die Seite zeigt dann über den Rängen einen Knopf
dorthin. Das geht auch nach dem Abschliessen des Anlasses, und die schon
gedruckten Codes bleiben gleich.

## Die Seite wegnehmen {#off}

Schalte das Modul unter **Module** aus: Alle Links des Anlasses
funktionieren sofort nicht mehr. Klicke bei einem abgeschlossenen Anlass
zuerst auf **Wiedereröffnen** und schliesse ihn danach wieder ab. Schaltest
du das Modul wieder ein, funktionieren die gedruckten Codes wieder.
