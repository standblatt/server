# Afficher les classements sur un écran dans la halle

Tu en as besoin quand les tireurs et les spectateurs doivent suivre les
classements en direct sur un écran au stand. L’écran a besoin d’un
navigateur et d’Internet, sans connexion à un compte. La mise en place
demande le droit *Configurer les manifestations* (voir
[Rôles](../user-guide/users.md#roles)).

1. Sous **Configuration** → **Modules** de la manifestation, active
   *Affichages kiosque*.
2. Ouvre **Affichages kiosque** dans la configuration.
3. Saisis un nom pour l’écran (p. ex. *Halle 1*), choisis **Sombre** ou
   **Clair** et, si l’écran ne doit pas utiliser la langue de la
   manifestation, une langue. Pour une manifestation sur plusieurs stands,
   choisis le stand que montre l’écran, ou *Tous les stands*. Pour un lien
   que les gens ouvrent sur leur téléphone, voir [Téléphones](#phones).
4. Clique sur **Créer un lien kiosque**. Le lien s’ouvre avec son code QR :
   **Copier le lien**, ou télécharge le **code QR** pour une affiche au
   stand. La liste garde les deux : les boutons de copie et de code QR à
   côté d’un écran les affichent à nouveau.
5. Ouvre le lien dans un navigateur sur l’écran et clique sur le bouton
   **Plein écran** en haut à droite.

![Écran kiosque](../images/screenshots/kiosk.png){ .screenshot }

L’écran se met à jour en direct et se reconnecte tout seul après une coupure
du réseau.

## Choisir ce que montre l’écran {#content}

- Un programme n’apparaît que tant que **Afficher sur les écrans kiosque**
  est activé sur sa page de programme (c’est le cas pour les nouveaux
  programmes). Les pages du personnel, le PDF et le CSV le classent quand
  même.
- Un classement général apparaît avec **Afficher sur les écrans kiosque**
  dans son éditeur (voir [Classements
  généraux](../user-guide/classifications.md)).
- Avec l’attribution des cibles, **Afficher l’état des cibles sur les
  classements** sous **Affichages kiosque** ajoute l’état des cibles
  au-dessus des classements.

## Téléphones {#phones}

Le lien kiosque fonctionne aussi sur un téléphone, p. ex. via un code QR au
stand. Sur téléphone et tablette, la page défile, un champ de recherche
filtre les classements par nom ou société, et s’il y a plus de deux
classements, ils sont d’abord repliés : touche un titre pour l’ouvrir. Sur
un grand écran, tout reste ouvert et il n’y a pas de champ de
recherche. Deux choix sous **Créer un lien kiosque** changent cela pour
toutes les tailles d’écran :

- *Repliés sur mobile*, *Toujours repliés* ou *Jamais repliés*
- *Recherche sur mobile*, *Toujours la recherche* ou *Sans recherche*

## Faire défiler les classements entiers {#scroll}

Un écran dans la halle montre de chaque classement ce qui tient à
l’écran. Pour un lien que les gens ouvrent eux-mêmes, p. ex. une page
publique en direct sur le site de la société, choisis *Faire défiler les
classements entiers* au lieu de *Adapter à l’écran* sous **Créer un lien
kiosque** : la page montre alors chaque ligne de chaque classement et défile
aussi sur les grands écrans. Pour modifier un lien existant, ajoute
`&scroll=on` à son adresse.

## Arrêter un écran {#revoke}

Clique sur **révoquer** à côté de l’écran dans la liste sous **Affichages
kiosque** : le lien cesse aussitôt de fonctionner. *vu la dernière fois*
indique quand un écran a récupéré des données pour la dernière fois. Les
parties du lien sont listées dans [Liens sans
connexion](../reference/links.md).
