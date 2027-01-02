# Protéger ta connexion par un deuxième facteur

Tu en as besoin quand un mot de passe seul ne suffit pas pour ton
compte. Les admins d’une société doivent avoir un deuxième facteur, et une
société peut aussi l’exiger pour d’autres rôles ; s’il manque, Standblatt te
demande de le configurer après la connexion. Après le mot de passe,
Standblatt demande alors le code à six chiffres d’une app d’authentification
(Google Authenticator, Aegis, 1Password et autres).

Tu as une clé de sécurité comme une YubiKey ? Utilise plutôt les [clés
d’accès](passkey.md) ; un compte a soit des clés d’accès, soit une
application d’authentification.

## L’activer {#on}

1. Installe une app d’authentification sur ton téléphone.
2. Ouvre **Compte** (dans le menu utilisateur en bas de la barre latérale,
   sur la page d’accueil ou dans la barre latérale de Mon entraînement).
3. Sous **Deuxième facteur**, clique sur **Configurer**.
4. Scanne le code QR avec l’app. Si elle ne peut pas le scanner, tape dans
   l’app la clé affichée sous le code.
5. Saisis le code que montre l’app dans **Code de l’app** ainsi que ton mot
   de passe, puis clique sur **Activer**.

Désormais, la connexion demande le **Code de ton app d’authentification**
après le mot de passe. Chaque code ne fonctionne qu’une fois. Tes autres
appareils sont déconnectés ; les jetons API continuent de fonctionner,
vérifie donc sous **Jetons API** que tu les connais tous.

![Compte](../images/screenshots/account.png){ .screenshot }

Si **Deuxième facteur** manque sur la page, l’exploitant a désactivé la
fonction pour tout le serveur.

## Le désactiver {#off}

1. Ouvre **Compte**.
2. Sous **Deuxième facteur**, clique sur **Désactiver**, saisis ton mot de
   passe et confirme avec **Désactiver**.

Si ton rôle demande un deuxième facteur, la société t’est fermée jusqu’à ce
que tu en configures un nouveau.

## Téléphone perdu {#lost}

Sans l’app, tu ne peux pas te connecter. Demande à l’exploitant de la
plateforme de réinitialiser le deuxième facteur dans le panneau
d’administration (**Réinitialiser le deuxième facteur** sur ton
utilisateur), puis connecte-toi avec le mot de passe et configure-le à
nouveau sur le nouveau téléphone.
