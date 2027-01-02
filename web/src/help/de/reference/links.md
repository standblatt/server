# Links ohne Anmeldung

Diese Links öffnen eine Seite ohne Anmeldung. Wer den Link hat, kann ihn
nutzen, schicke ihn deshalb nur den Personen, für die er gedacht ist.

| Link | Erstellt mit | Zeigt | Gültig |
|---|---|---|---|
| Kiosk-Link `/kiosk/<secret>` | **Kiosk-Link erstellen** unter **Kiosk-Anzeigen** in der Konfiguration | die Live-Ranglisten des Anlasses: Programme und Wertungen mit *Auf Kiosk-Anzeigen zeigen* und den Scheibenstatus mit *Scheibenstatus auf den Ranglisten zeigen* | bis **widerrufen** oder bis der Anlass gelöscht wird |
| Ranglisten-Link `/r/<code>` | der QR-Code auf dem Resultatblatt, mit dem Modul *Rangliste per QR-Code* | die Ränge des Schützen, dem das Blatt gehört, und die Ranglisten des Anlasses (siehe [Schützen einen Link zu ihrem Rang geben](../how-to/public-ranking.md)) | solange das Modul ein ist und die Anmeldung besteht |
| Helferlink `/h/<secret>` | **Helferlink erstellen** unter **Helferlinks** in der Konfiguration | einen reduzierten Desk des Anlasses für eine [Helferrolle](permissions.md#helper-links) | bis **widerrufen**, bis der Anlass abgeschlossen wird oder bis sieben Tage nach dem letzten Schiesstag (oder nach dem Erstellen, falls später) |
| Reservationslink `/b/<code>` | **Einschalten** unter **Reservationen** in der Konfiguration | die Zeitblöcke des Anlasses mit den freien Scheiben pro Schiessstand und das Anfrageformular | bis **Neuer Link** oder **Ausschalten**; Anfragen nur vom Anmeldebeginn bis zur Frist |
| Verwaltungslink der Reservation `/b/manage/<secret>` | dem Verein nach **Anfrage senden** gemailt | den Status der Anfrage des Vereins; ändern oder stornieren | Ändern und Stornieren bis zur Frist |
| Einladungslink `/invite/<secret>` | **Per E-Mail einladen** unter **Benutzer** | den Verein und die Rolle; annehmen mit einem Konto oder einem neuen Passwort | sieben Tage; endet beim Annehmen, Zurückziehen oder erneuten Senden |
| Verbindungsseite `/connect?code=<code>` | von der App Standblatt Print Agent geöffnet | den Computer des Codes; Verein, Schiessstand und Name des Agents | der Code: zehn Minuten; braucht eine Anmeldung mit *Stände und Drucker* |
| E-Mail-Bestätigung `/verify?token=…` | Hinzufügen oder Ändern der E-Mail-Adresse, Registrierung | bestätigt die Adresse | sieben Tage |
| Passwort-Link `/reset-password?token=…` | **Passwort vergessen?**; der Betreiber im Admin-Panel | setzt ein neues Passwort | eine Stunde; vom Betreiber sieben Tage |

Der geheime Teil von Helfer-, Verwaltungs- und Einladungslinks wird einmal
angezeigt oder gemailt und nur als Hash gespeichert: Ein verlorener Link
lässt sich nicht mehr anzeigen, nur ersetzen. Kiosk-Links zeigen nur, was
ohnehin in der Halle hängt; sie bleiben deshalb gespeichert und lassen sich
unter **Kiosk-Anzeigen** wieder kopieren (Links von vor Version 0.31 nicht).

## URL-Parameter {#parameters}

| Parameter | Link | Wirkung |
|---|---|---|
| `?theme=dark`, `?theme=light` | Kiosk | dunkle oder helle Anzeige |
| `?language=de` (`fr`, `it`, `en`) | Kiosk, Helfer | Sprache der Seite statt der Sprache des Anlasses |
| `?range=<id>` | Kiosk | bei einem Anlass mit mehreren Schiessständen: nur die Scheiben dieses Schiessstands, seine Programme und die Programme ohne Schiessstand |
| `?collapse=on`, `?collapse=off` | Kiosk | Ranglisten auf jedem Bildschirm zuerst eingeklappt, oder nie; ohne den Parameter auf Handy und Tablet eingeklappt, wenn es mehr als zwei sind |
| `?search=on`, `?search=off` | Kiosk | Suchfeld auf jedem Bildschirm, oder keines; ohne den Parameter nur auf Handy und Tablet |
| `?scroll=on` | Kiosk | die Seite zeigt die ganzen Ranglisten und scrollt auf jedem Bildschirm; ohne zeigt ein grosser Bildschirm, was Platz hat, und jede Rangliste endet nach 50 Zeilen |
| `?code=` | Verbinden | der zu bestätigende Code, von der App ausgefüllt |

**Kiosk-Link erstellen** schreibt das dort gewählte Design, die Sprache, den Schiessstand, das Einklappen, die Suche und das Scrollen in den Link.
