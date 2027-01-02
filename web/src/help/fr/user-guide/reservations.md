# Réservations

**Réservations** bloque des cibles du stand de la manifestation pour une durée, par exemple pour un entraînement ou un groupe. C’est la page du module *Réservations*, qui nécessite un stand et *Attribution des cibles*.

![Réservations](../images/screenshots/reservations.png){ .screenshot }

**Nouvelle réservation** demande :

- **Description** et, sur plusieurs stands, le **Stand de tir**.
- **Cibles** : une liste comme `5` ou `1, 5, 7-10`.
- **De** et **À** : la période. Les réservations sur la même cible ne
  peuvent pas se chevaucher ; à la suite, c’est possible.
- **Afficher comme réservée (minutes avant)** : délai à partir duquel les
  cibles apparaissent réservées dans le tableau de bord et le kiosque.

La liste affiche un bloc par jour dans l’ordre chronologique. Elle marque
une réservation comme *actif* dès son délai d’affichage et comme *terminée*
ensuite, et une bande de petites cases montre quelles cibles du stand elle
occupe (à partir de la largeur d’une tablette) ; **afficher les passées**
ajoute celles qui sont terminées. Son menu propose **Libérer les cibles**,
**Modifier**, **copier** et **Supprimer**.

Les réservations appartiennent au stand. Une manifestation affiche celles
situées entre son premier et son dernier jour de tir, même si elles ont été
saisies dans une autre manifestation sur le même stand, et n’en accepte de
nouvelles que pour cette période. Dans une manifestation clôturée, la page
les affiche toutes et rien ne peut plus être modifié.

Les cibles réservées peuvent quand même être attribuées à un tireur après
confirmation. Le serveur annonce lui-même le début et la fin des
réservations, les écrans changent donc sans recharger.

## Libérer des cibles avant la fin {#release}

Les cibles dont on n’a plus besoin avant la fin sont aussitôt libres, pour
des tireurs et pour de nouvelles réservations. La réservation reste dans la
liste avec l’heure, *libérée à 10:41*.

- **Réservé en ligne avec des tireurs annoncés** : quand tous ont terminé,
  parce que tous les résultats sont saisis ou par *Terminer le tir*, toutes
  les cibles sont libérées.
- **Réservé en ligne sans tireurs annoncés** : quand un tireur inscrit pour
  la société de la réservation termine sur une cible réservée, cette cible
  est libérée ; les autres restent réservées.
- **Tout le reste**, par exemple en cas d’absence ou pour les réservations
  créées à la main : **Libérer les cibles** dans le menu.

Les créneaux de la même réservation après une pause restent réservés. Pour
réserver à nouveau des cibles, choisir **copier**, ou **Modifier** si seule
une partie des cibles a été libérée.

## Réservations en ligne {#online}

Les demandes ouvertes que les sociétés externes envoient par la [réservation
en ligne](online-booking.md) figurent dans la même liste, marquées
*demandée*, avec les cibles souhaitées en ambre. Une fois confirmées, elles
deviennent des réservations ordinaires au nom de la société à laquelle elles
ont été attribuées, marquées d’un globe ; les demandes refusées et annulées
sont repliées sous la liste.

Les créneaux d’une réservation qui se suivent sur les mêmes cibles forment
une seule ligne avec la durée entière. *2 créneaux* sur la ligne les déplie,
pour modifier ou supprimer un seul créneau ; **Supprimer** sur la ligne
elle-même les enlève tous.
