# Donner aux tireurs un lien vers leur rang

Tu en as besoin quand les tireurs doivent trouver le classement chez eux,
même des semaines après la manifestation. La feuille de résultats porte
alors un code QR qui mène à une page publique avec le rang du tireur et tout
le classement. Pour l’activer, il faut le droit *Configurer les
manifestations* (voir [Rôles](../user-guide/users.md#roles)).

## L’activer {#module}

Sous **Configuration** → **Modules** de la manifestation, active
**Classement par code QR**. Désormais, chaque feuille de résultats imprimée
porte le code ; il n’y a rien d’autre à faire à l’accueil. Les feuilles
imprimées avant n’en ont pas : réimprime-les si un tireur le souhaite.

## Ce que la page affiche {#page}

![La page derrière le code QR sur un
téléphone](../images/screenshots/public-ranking.png){ .screenshot .phone }

- Les rangs du tireur à qui appartient la feuille, avec son nom, son numéro
  de licence et sa catégorie d’âge, et les classements avec ses lignes mises
  en évidence.
- Les programmes avec **Afficher dans le classement par code QR** sur leur
  page de programme (activé pour les nouveaux programmes), qu’un [affichage
  kiosque](kiosk.md) les montre ou non, et les classements généraux avec
  **Afficher sur les écrans kiosque**. Les cibles et l’année de naissance
  n’y figurent pas.
- *Classement provisoire* tant que la manifestation est ouverte ; la page
  s’actualise alors d’elle-même. Dès que tu [clôtures la
  manifestation](../explanation/closing.md), elle indique *Classement
  définitif*.

!!! note "Des noms sur une page publique"
    Personne n’a besoin de se connecter, et un lien peut être transmis. Dis aux tireurs que le classement est publié ainsi, surtout aux parents des jeunes tireurs. Les moteurs de recherche sont priés de ne pas répertorier la page.

## Mener au site de ta société {#website}

Quand le classement officiel est sur le site de ta société, ouvre
**Classement par code QR** dans la configuration, saisis l’adresse et clique
sur **Enregistrer**. La page affiche alors un bouton vers celui-ci au-dessus
des rangs. C’est aussi possible après la clôture de la manifestation, et les
codes déjà imprimés restent les mêmes.

## Retirer la page {#off}

Désactive le module sous **Modules** : tous les liens de la manifestation
cessent aussitôt de fonctionner. Pour une manifestation clôturée, clique
d’abord sur **Rouvrir** et clôture-la de nouveau ensuite. Si tu réactives le
module, les codes imprimés fonctionnent de nouveau.
