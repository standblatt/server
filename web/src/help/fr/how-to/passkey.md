# Se connecter avec une clé d’accès ou de sécurité

Tu en as besoin si un mot de passe seul ne suffit pas pour ton compte, ou si
tu veux te connecter sans en saisir un : avec une clé de sécurité comme une
YubiKey, ou avec ton téléphone ou ton ordinateur. La clé ne fonctionne qu’à
la vraie adresse de Standblatt, jamais sur une fausse page de connexion.

## Ajouter une clé {#add}

1. Ouvre **Compte** (dans le menu utilisateur en bas de la barre latérale,
   sur la page d’accueil ou dans la barre latérale de Mon entraînement).
2. Sous **Clés d’accès et de sécurité**, clique sur **Ajouter une clé
   d’accès**.
3. Saisis un **Nom** qui te permettra de reconnaître la clé, ainsi que ton
   mot de passe, puis clique sur **Continuer**.
4. Suis ton navigateur : branche la clé de sécurité, saisis son code PIN et
   touche-la. Pour une clé d’accès sur ton téléphone ou ton ordinateur,
   utilise ton empreinte, ton visage ou le code PIN de l’appareil.

Désormais, ton mot de passe seul ne suffit plus pour te connecter. Tes
autres appareils sont déconnectés ; les jetons API continuent de
fonctionner, vérifie donc sous **Jetons API** que tu les connais tous. Un
compte est protégé soit par des clés d’accès, soit par une [application
d’authentification](two-factor.md) ; si tu utilises l’application,
désactive-la d’abord.

Une clé de sécurité sans code PIN en reçoit un à cette étape ; ton
navigateur te le demande.

Si ton compte a une adresse e-mail confirmée, Standblatt t’annonce chaque
nouvelle clé par e-mail.

Ajoute une deuxième clé et garde-la en lieu sûr, au cas où tu perdrais la
première.

## Se connecter {#login}

Sur la page de connexion, tu as deux possibilités :

- **Clé seule** : clique sur **Utiliser une clé d’accès ou de sécurité** et
  suis ton navigateur. Tu ne saisis pas de nom d’utilisateur, la clé connaît
  ton compte. Elle demande son code PIN, ton empreinte ou ton visage.
- **Mot de passe et clé** : saisis ton nom d’utilisateur et clique sur
  **Continuer**, puis saisis ton mot de passe et clique sur **Se connecter**
  ; ton navigateur demande ensuite la clé.

## Supprimer une clé {#remove}

Sous **Clés d’accès et de sécurité**, clique sur la corbeille à côté de la
clé et saisis ton mot de passe. Tes autres appareils sont aussi
déconnectés. Sans aucune clé, ton mot de passe seul suffit de nouveau.

## Clé perdue {#lost}

Si tu as une deuxième clé, connecte-toi avec elle et supprime tout de suite
celle que tu as perdue.

Sinon, demande à l’exploitant de réinitialiser le deuxième facteur dans le
panneau d’administration. Connecte-toi ensuite avec ton mot de passe et
ajoute une nouvelle clé. Un nouveau mot de passe via **Mot de passe oublié
?** ne remplace pas la clé.

## Le bouton manque {#missing}

Les clés d’accès demandent un navigateur à jour et une adresse en
HTTPS. Mets ton navigateur à jour. Si le bouton pour ajouter une clé manque,
une application d’authentification protège ton compte.
