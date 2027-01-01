# Modèles d’impression

Un modèle d’impression place les résultats sur une feuille préimprimée,
p. ex. les feuilles de stand que l’armée fournit pour le programme
obligatoire : les coups sont saisis à la cible ou après coup, et la feuille
est imprimée au lieu d’être remplie à la main. Remplir à la main reste
possible ; les modèles sont facultatifs et peuvent être désactivés sous
**Modules de la société** (voir [Modules de la
société](events.md#club-modules)).

Pourquoi et comment fonctionnent les modèles d’impression : [Modèles
d’impression sur feuilles préimprimées](../explanation/printing.md#forms).

## Créer un modèle {#create}

**Modèles d’impression** (droit *Modèles d’impression*, dans la partie société de la barre latérale) liste les modèles de la société. **Nouveau modèle d’impression** demande un nom, ce que le modèle **Imprime** (voir [Source de données](#source)) et un format de papier, puis ouvre l’éditeur. Il a trois colonnes :

- À gauche, les **Champs** : tout ce qu’un modèle peut imprimer, par
  groupes, chacun avec un exemple, et une recherche. Un clic ajoute le champ
  sous l’élément le plus bas ; glissé sur la feuille, il se place là où on
  le lâche.
  - *Texte libre* imprime un texte fixe, *Code QR* et *Code-barres*
    impriment leur valeur sous forme de code, *Ligne* trace une ligne.
  - *Tireur*, *Société et manifestation* et *Résultat* impriment chacun une
    valeur, p. ex. le nom, le total ou les points d’une passe.
  - *Coups individuels* ajoute toute une rangée de cases de coups : *Coups
    passe 1* est un élément `{{s1.shot#}}` répété une fois par coup, à 8 mm
    d’intervalle.
- Au milieu, la **Feuille** montre le modèle à l’échelle sur le scan, avec
  des valeurs inventées ; **Afficher les noms des champs** montre les
  espaces réservés à la place. Des règles en millimètres longent le haut et
  la gauche, le zoom va de 50 à 200 %.
- À droite, les **Propriétés** modifient précisément l’élément sélectionné :
  sa **Valeur** (les espaces réservés comme `{{shooter.name}}` sont remplis
  à l’impression), **x** et **y** en millimètres depuis le coin supérieur
  gauche, **Largeur** et **Hauteur** (avec une largeur de 0, le texte va
  jusqu’au bord droit), **Taille de police**, **Gras**, **Italique**,
  **Renvoyer à la ligne** (le texte se coupe en lignes dans la largeur,
  chacune aussi haute que la hauteur) et **Alignement**. **Répétition**
  l’imprime plusieurs fois, décalé chaque fois de **dx** et **dy** ; `#`
  dans un espace réservé compte 1, 2, 3, …. En dessous, le **Modèle** fixe
  le nom, la taille de la feuille, le décalage de l’imprimante et le **Scan
  du formulaire vide** : un PNG ou JPEG de toute la feuille qui apparaît
  derrière la feuille pour placer les champs sur les cases du formulaire ;
  il n’est jamais imprimé.

**Enregistrer** enregistre le modèle ; un point sur le bouton signale des modifications non enregistrées, et quitter la page avec elles demande d’abord une confirmation. Avec **Enregistrer automatiquement** (activé tant qu’on ne le désactive pas ; le navigateur s’en souvient), les modifications non enregistrées sont enregistrées chaque minute. **Aperçu PDF** ouvre le modèle enregistré exactement tel que le PDF le rend, ce qui peut différer légèrement de la feuille dans le navigateur.

## Source de données {#source}

Ce qu’un modèle **Imprime** détermine ses champs et l’endroit où il est
imprimé :

| Imprime | Champs | Imprimé depuis |
|---|---|---|
| Résultats d'un programme | tireur, société, manifestation, passes, coups isolés, total, distinction et sa valeur | les résultats d’un programme (voir [Utiliser un modèle](#use)) ou comme carte-couronne de la manifestation |
| Une inscription | tireur, société, manifestation, stand et cible, chaque programme avec ses coups, son code-barres et ses résultats, passes, codes QR de l’inscription et vers le classement | comme feuille de stand, bande de contrôle ou feuille de résultats de la manifestation ; avec un bouton dans l’inscription |
| Un rang | tireur, société, manifestation, rang, total, classement, classe | diplômes depuis les classements |

La source peut être changée dans l’éditeur sous **Modèle** ; les champs que
la nouvelle source ne connaît pas n’impriment rien.

Chaque espace réservé : [Champs des
modèles](../reference/form-placeholders.md).

## Modèles intégrés {#builtin}

Standblatt imprime la feuille de stand, la bande de contrôle, la feuille de
résultats et la carte-couronne avec des **modèles intégrés**, listés sous
les modèles de la société. **Copier** en fait un modèle de la société qui se
modifie comme tout autre, p. ex. pour déplacer les champs sur une autre
carte-couronne préimprimée ou pour ajouter le logo de la société. Une
manifestation le choisit ensuite (voir plus bas).

Une copie reprend les textes fixes, comme les titres, dans ta langue ; les
modèles intégrés les impriment dans la langue de la manifestation.

## Choisir les modèles d’une manifestation {#event}

**Configuration** → **Modèles d’impression** d’une manifestation liste ses documents : la feuille de résultats toujours, *Feuille de stand*, *Bande de contrôle* et *Carte-couronne* tant que leur module est activé (la carte-couronne fait partie de *Distinctions*). Chacun s’imprime avec le modèle **Intégré** ou avec un modèle de la société qui imprime les mêmes données ; le choix est enregistré aussitôt. Si le modèle choisi est supprimé, le modèle intégré imprime à nouveau. Le modèle d’un programme se choisit sur sa page (voir [Utiliser un modèle](#use)).

## Listes de programmes {#lists}

Une inscription peut avoir un nombre quelconque de programmes. Deux éléments
des modèles qui impriment **Une inscription** les listent tous :
**Programmes avec codes-barres** comme sur la feuille de stand, avec une
case à cocher, les coups et le code-barres, et **Résultats de tous les
programmes** comme sur la feuille de résultats, avec les passes, le total et
la distinction ; les programmes sans résultats n’y figurent pas. La liste
remplit la largeur et la hauteur de son élément. Les programmes qui n’y
tiennent pas s’impriment sur une autre page, qui répète tout le reste du
modèle.

![Modèles d’impression avec les modèles intégrés et la bibliothèque
d'images](../images/screenshots/print-forms.png){ .screenshot }

## Documents d’inscription et diplômes {#certificates}

Un modèle qui imprime **Une inscription**, en plus de la feuille de stand,
de la bande de contrôle et de la feuille de résultats de la manifestation,
p. ex. une carte de participant ou une quittance, apparaît dans
l’inscription avec un bouton portant son propre nom ; il s’imprime sur
l’imprimante des *Modèles d’impression (préimprimés)*.

Un modèle qui imprime **Un rang** crée des diplômes par **Diplômes** sous
**Classements**, imprimés sur l’imprimante des *Diplômes* du premier stand
de la manifestation ; voir [Imprimer des diplômes pour les meilleurs
rangs](../how-to/certificates.md).

![Diplômes depuis un classement](../images/screenshots/certificates.png){
.screenshot }

## Disposer les éléments {#arrange}

- On **déplace** un élément en le glissant et on le **redimensionne** par
  son coin. Le point rose sur la dernière case d’un élément répété règle
  l’espacement.
- Pendant le déplacement, l’élément **s’aimante** aux bords et aux centres
  des autres éléments et de la feuille, et un repère rose montre la ligne ;
  ailleurs, il s’aligne sur des millimètres entiers. Avec la touche Alt
  enfoncée, on le place librement.
- **Sélectionner plusieurs** avec Maj ou Ctrl et un clic, ou en traçant un
  cadre autour d’eux sur la feuille vide. Les glisser les déplace ensemble ;
  taille de police, gras et alignement s’appliquent alors à tous.
- Un **clic droit** ouvre le menu : *Dupliquer*, *Mettre au premier plan*,
  *Alignement* (bords, centres, répartir uniformément), *Centrer sur la
  feuille* et *Supprimer*.

Touches : [Éditeur de modèles
d’impression](../reference/shortcuts.md#print-forms).

## Images {#images}

Les logos, en-têtes et autres images viennent de la bibliothèque d'images de
la société, sous la liste des **Modèles d’impression** : **Téléverser une
image** ajoute un PNG ou un JPEG de 2 Mo au plus, nommé d'après son
fichier. Dans l'éditeur, le groupe **Images** des champs les liste ; un clic
ou un glisser en pose une sur la feuille, large de 30 mm dans les
proportions de l'image. Ses propriétés choisissent une autre **Image**, sa
position et sa taille, et **Garder les proportions** ajuste à nouveau la
hauteur à la largeur. Une image peut être répétée comme tout autre élément.

Une image ne peut être supprimée que tant qu'aucun modèle ne
l'affiche. **Exporter** met les images d'un modèle dans son fichier, et
**Importer** les ajoute à la bibliothèque en réutilisant une image du même
nom que la société a déjà.

## Calibrer l’imprimante {#calibrate}

**Décalage de l’imprimante vers la droite (mm)** et **Décalage de l’imprimante vers le bas (mm)** sous **Modèle** déplacent chaque élément (en négatif pour déplacer vers la gauche ou vers le haut). **Impression d’essai** ouvre le modèle enregistré avec le décalage et sans le scan ; l’aperçu ignore le décalage. Pourquoi : [Le calibrage en principe](../explanation/printing.md#calibration). Étapes : [Imprimer les résultats sur les feuilles de stand de l’armée](../how-to/army-sheet.md#calibrate).

## Utiliser un modèle {#use}

Un programme choisit son modèle dans la section **Modèle d’impression** de
sa page de programme, même quand des tireurs sont inscrits. Les résultats
complets proposent alors **Imprimer sur le modèle** : dans les résultats à
l’accueil, dans *Saisis à l’instant* sous **Saisir les résultats** et sur
les liens d’aide des cibarres et du bureau des résultats (voir
[Aides](helpers.md)). Il s’imprime sur l’imprimante des *Modèles
d’impression (préimprimés)* du stand de l’inscription, sinon le PDF s’ouvre
(voir [Impression](printing.md)). Étapes : [Imprimer les résultats sur les
feuilles de stand de l’armée](../how-to/army-sheet.md).

**Exporter** télécharge un modèle avec ses images sous forme de fichier et **Importer** le relit, p. ex. pour partager un modèle avec une autre société.
