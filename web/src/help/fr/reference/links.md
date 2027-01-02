# Liens sans connexion

Ces liens ouvrent une page sans connexion. Quiconque a le lien peut
l’utiliser ; ne l’envoie donc qu’aux personnes à qui il est destiné.

| Lien | Créé par | Affiche | Valable |
|---|---|---|---|
| Lien kiosque `/kiosk/<secret>` | **Créer un lien kiosque** sous **Affichages kiosque** dans la configuration | les classements en direct de la manifestation : programmes et classements généraux avec *Afficher sur les écrans kiosque*, et l’état des cibles avec *Afficher l’état des cibles sur les classements* | jusqu’à **révoquer** ou la suppression de la manifestation |
| Lien de classement `/r/<code>` | le code QR sur la feuille de résultats, avec le module *Classement par code QR* | les rangs du tireur de la feuille et les classements de la manifestation (voir [Donner aux tireurs un lien vers leur rang](../how-to/public-ranking.md)) | tant que le module est activé et que l’inscription existe |
| Lien d’aide `/h/<secret>` | **Créer un lien d'aide** sous **Liens d'aide** dans la configuration | un accueil réduit de la manifestation pour un [rôle d’aide](permissions.md#helper-links) | jusqu’à **révoquer**, à la clôture de la manifestation ou sept jours après le dernier jour de tir (ou après la création, si elle est plus tardive) |
| Lien de réservation `/b/<code>` | **Activer** sous **Réservations** dans la configuration | les créneaux de la manifestation avec les cibles libres par stand, et le formulaire de demande | jusqu’à **Nouveau lien** ou **Désactiver** ; demandes seulement de l’ouverture des inscriptions jusqu’au délai |
| Lien de gestion de la réservation `/b/manage/<secret>` | envoyé par e-mail à la société après **Envoyer la demande** | le statut de la demande de la société ; la modifier ou l’annuler | modifications et annulation jusqu’au délai |
| Lien d’invitation `/invite/<secret>` | **Inviter par e-mail** sous **Utilisateurs** | la société et le rôle ; accepter avec un compte ou un nouveau mot de passe | sept jours ; prend fin à l’acceptation, au retrait ou à un nouvel envoi |
| Page de connexion de l’agent `/connect?code=<code>` | ouverte par l’application Standblatt Print Agent | l’ordinateur du code ; société, stand et nom de l’agent | le code : dix minutes ; demande une connexion avec *Stands et imprimantes* |
| Confirmation de l’e-mail `/verify?token=…` | ajout ou modification de l’adresse e-mail, inscription | confirme l’adresse | sept jours |
| Lien de mot de passe `/reset-password?token=…` | **Mot de passe oublié ?** ; l’exploitant dans le panneau d’administration | définit un nouveau mot de passe | une heure ; de l’exploitant sept jours |

La partie secrète des liens d’aide, de gestion et d’invitation est affichée
ou envoyée une seule fois et enregistrée uniquement sous forme de hachage :
un lien perdu ne peut pas être réaffiché, seulement remplacé. Les liens
kiosque ne montrent que ce qui est de toute façon affiché dans la halle ;
ils sont donc conservés et peuvent être copiés à nouveau sous **Affichages
kiosque** (sauf les liens créés avant la version 0.31).

## Paramètres d’URL {#parameters}

| Paramètre | Lien | Effet |
|---|---|---|
| `?theme=dark`, `?theme=light` | kiosque | affichage sombre ou clair |
| `?language=de` (`fr`, `it`, `en`) | kiosque, aide | langue de la page au lieu de la langue de la manifestation |
| `?range=<id>` | kiosque | pour une manifestation sur plusieurs stands : seulement les cibles de ce stand, ses programmes et les programmes sans stand |
| `?collapse=on`, `?collapse=off` | kiosque | classements d’abord repliés sur tous les écrans, ou jamais ; sans ce paramètre, repliés sur téléphone et tablette s’il y en a plus de deux |
| `?search=on`, `?search=off` | kiosque | champ de recherche sur tous les écrans, ou aucun ; sans ce paramètre, seulement sur téléphone et tablette |
| `?scroll=on` | kiosque | la page montre les classements entiers et défile sur chaque écran ; sans ce paramètre, un grand écran montre ce qui tient, et chaque classement s’arrête après 50 lignes |
| `?code=` | connect | le code à confirmer, rempli par l’application |

**Créer un lien kiosque** inscrit dans le lien le thème, la langue, le stand, le repliage, la recherche et le défilement qui y ont été choisis.
