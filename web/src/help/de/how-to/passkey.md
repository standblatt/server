# Mit Passkey oder Sicherheitsschlüssel anmelden

Das brauchst du, wenn dir ein Passwort allein für dein Konto nicht reicht
oder wenn du dich ohne Passwort anmelden willst: mit einem
Sicherheitsschlüssel wie einem YubiKey oder mit deinem Handy oder
Computer. Der Schlüssel funktioniert nur unter der echten Adresse von
Standblatt, nie auf einer nachgemachten Anmeldeseite.

## Schlüssel hinzufügen {#add}

1. Öffne **Konto** (im Benutzermenü unten in der Seitenleiste, auf der
   Startseite oder in der Seitenleiste von Mein Training).
2. Klicke unter **Passkeys und Sicherheitsschlüssel** auf **Passkey
   hinzufügen**.
3. Gib einen **Namen** ein, an dem du den Schlüssel später erkennst, und
   dein Passwort. Klicke dann auf **Weiter**.
4. Folge deinem Browser: Stecke den Sicherheitsschlüssel ein, gib seine PIN
   ein und berühre ihn. Für einen Passkey auf dem Handy oder Computer nimmst
   du Fingerabdruck, Gesicht oder die PIN des Geräts.

Ab jetzt reicht dein Passwort allein nicht mehr zum Anmelden. Deine anderen
Geräte werden abgemeldet; API-Tokens funktionieren weiter, prüfe deshalb
unter **API-Tokens**, ob du alle kennst. Ein Konto ist entweder mit Passkeys
oder mit einer [Authenticator-App](two-factor.md) geschützt; verwendest du
die App, schalte sie zuerst aus.

Ein Sicherheitsschlüssel ohne PIN bekommt in diesem Schritt eine; dein
Browser fragt danach.

Hat dein Konto eine bestätigte E-Mail-Adresse, meldet dir Standblatt jeden
neuen Schlüssel per Mail.

Füge einen zweiten Schlüssel hinzu und bewahre ihn an einem sicheren Ort
auf, falls du den ersten verlierst.

## Anmelden {#login}

Auf der Anmeldeseite hast du zwei Möglichkeiten:

- **Nur Schlüssel**: Klicke auf **Passkey oder Sicherheitsschlüssel
  verwenden** und folge deinem Browser. Einen Benutzernamen gibst du nicht
  ein, der Schlüssel kennt dein Konto. Er fragt nach seiner PIN, deinem
  Fingerabdruck oder deinem Gesicht.
- **Passwort und Schlüssel**: Gib deinen Benutzernamen ein und klicke auf
  **Weiter**, gib dann dein Passwort ein und klicke auf **Anmelden**; danach
  fragt dein Browser nach dem Schlüssel.

## Schlüssel entfernen {#remove}

Klicke unter **Passkeys und Sicherheitsschlüssel** auf den Papierkorb neben
dem Schlüssel und gib dein Passwort ein. Deine anderen Geräte werden dabei
auch abgemeldet. Ohne Schlüssel reicht wieder dein Passwort allein.

## Schlüssel verloren {#lost}

Hast du einen zweiten Schlüssel, melde dich damit an und entferne den
verlorenen sofort.

Sonst bittest du den Betreiber, den zweiten Faktor im Admin-Panel
zurückzusetzen. Melde dich danach mit deinem Passwort an und füge einen
neuen Schlüssel hinzu. Ein neues Passwort über **Passwort vergessen?**
ersetzt den Schlüssel nicht.

## Der Knopf fehlt {#missing}

Passkeys brauchen einen aktuellen Browser und eine Adresse mit
HTTPS. Aktualisiere deinen Browser. Fehlt der Knopf zum Hinzufügen, schützt
eine Authenticator-App dein Konto.
