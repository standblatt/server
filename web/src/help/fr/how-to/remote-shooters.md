# Faire participer des sociétés à distance

Tu en as besoin quand les tireurs d’une autre société tirent le programme
dans leur propre stand et envoient les résultats. Ils sont classés avec tous
les autres, et un badge **R** indique où ils ont tiré. Pour l’activer, il
faut le droit *Configurer les manifestations* (voir
[Rôles](../user-guide/users.md#roles)).

## L’activer {#module}

Sous **Configuration** → **Modules** de la manifestation, active **Concours
à distance**.

## Inscrire les tireurs {#register}

Si tu sais à l’avance qui participe, inscris les tireurs à l’accueil comme
tous les autres (voir [Tableau de bord](../user-guide/dashboard.md)) et
coche **Tire ailleurs (à distance)**. Les cibles disparaissent du dialogue :
un tireur à distance n’en occupe jamais. Jusqu’à l’arrivée des résultats, le
tireur figure sous *À distance* sur le tableau de bord, et non sous *En
attente*.

Tu peux aussi sauter cette étape : saisir un résultat inscrit le tireur.

## Saisir les résultats {#results}

- **Tireurs inscrits :** clique sur le tireur sous *À distance* sur le
  tableau de bord et saisis les passes.
- **Une liste de la société :** sur **Saisir les résultats**, coche **Tiré
  ailleurs (à distance)** et saisis tireur après tireur. La coche reste pour
  les tireurs suivants ; enlève-la avant de saisir des résultats tirés dans
  ton stand.
- **Un fichier :** ajoute la colonne `remote` avec `yes` à l’[importation
  des résultats](../reference/csv-import.md#results).

Si un tireur est déjà inscrit au programme sans la mention, un résultat à
distance est refusé. Ouvre l’inscription, coche **Tire ailleurs (à
distance)**, enregistre et saisis de nouveau le résultat.

## Ce que fait la mention {#mark}

- Les classements, les classements généraux, les affichages kiosque et le
  PDF du classement indiquent **R** après le nom et l’expliquent au-dessus
  du tableau (*Remote = concours à distance*) ; le CSV du classement a la
  colonne *À distance*.
- Avec plusieurs tentatives, la mention est celle de la tentative qui
  compte. Un classement général l’affiche dès qu’un des résultats pris en
  compte a été tiré à distance.
- Les rangs, les distinctions, les prix spéciaux et le concours de sections
  prennent en compte les résultats à distance comme tous les autres.

Pour corriger la mention, ouvre l’inscription, change la coche et
enregistre. Le module ne peut pas être désactivé tant qu’une inscription a
la mention.
