### Compréhension du projet

But :   Réaliser une fourmilière. Algo d'exploration

- [] Créer un programme appelé lem-in qui lira un ` fichier.txt `.   
- [] Dans ce fichier il y aura les fourmis et la colonie.  
- [] Ce fichier sera passé en argument. ` os.Arg `
- [] Une fois le chemin le plus rapide trouvé, le programme  lem-inle affichera : 
    - le contenu du fichier passé en argument
    - déplacement des fourmis d'une pièce à l'autre.

### Comment ça marche ?

- Construire un tunnel et des pièces comme une fourmilière
- Placer les fourmis et observer comme elles trouvent la sortie avec ` n ` traversé
- Au début de la partie, toutes les fourmis se trouve dans la pièce `##start` et en minimun de coups les mettre dans la pièce `##end`
> [!NOTE]
> Le chemin le plus court n'est pas forcément le plus simple.
- Certaines colonies auront de nombreuses pièces et de nombreux liens, mais aucun chemin entre `##start` et `##end`.
- Certaines pièces seront reliées entre elles, ce qui perturbera votre recherche de chemin.
- D'autres auront un nombre incorrect de fourmis, des pièces manquantes, en double `##start` ou `##end` , des liens vers des pièces inconnues, des pièces avec des coordonnées invalides, et diverses autres entrées invalides ou mal formatées. 
    - Dans ces cas, le programme renverra un message d'erreur ERROR: invalid data format. 
    - (FACULTATIF) Si vous le souhaitez, vous pouvez préciser le message d'erreur (par exemple : « erreur » ERROR: invalid data format, invalid number of Antsou « erreurERROR: invalid data format, no start room found »).

- Style d'affichage en sortie :
```
number_of_ants
the_rooms
the_links

Lx-y Lz-w Lr-o ...

```
- x, z, r représentent les numéros des fourmis (allant de 1 à n fourmis) et y, w, o représentent les noms des pièces.
- Une pièce est définie par `name coord_x coord_y`, et ressemblera généralement à `"Room 1 2", "nameoftheroom 1 6", "4 6 7"`.
- Les liens sont définis par "name1-name2"et ressembleront généralement à "1-2", "2-5".

### Instruction

Créer des pièces :
- [] les pièces ne doivent pas commencer avec la lettre `L` ou `#` et ne doit pas contenir d'espace.
- [] Chaque pièce ne peut contenir qu'une seule fourmi à la fois *(sauf à ##start et ##end peuvent contenir autant de fourmis que nécessaire).*
Créer des tunnels :
- [] Chaque tunnel ne peut être utilisé qu'une seule fois par tour.
- [] relier les pièces entre elles par autant de tunnels que nécessaire.
- [] Une pièce peut être reliée à plusieurs pièce.
- [] Un tunnel ne relie que deux pièces, jamais plus.
- [] Deux pièces ne peuvent être reliées par plus d'un tunnel.


- [] Pour arriver les premières fourmis devront emprunter le ou les chemins les plus courts. Elles devront également éviter les embouteillages et ne pas marcher sur leurs congénères.

- [] Vous n'afficherez que les fourmis qui se sont déplacées à chaque tour, et vous ne pouvez déplacer chaque fourmi qu'une seule fois et à travers un tunnel (la pièce à l'extrémité de réception doit être vide).

> Les noms des pièces ne seront pas nécessairement des numéros, et ils seront classés par ordre.

- [] Toute commande inconnue sera ignorée.

- [] Le programme doit gérer les erreurs avec soin. Il ne doit en aucun cas s'arrêter de manière inattendue.

- [] Les coordonnées des pièces seront toujours int.


### Algorithme
Lem-In Go utilise une **combinaison d'algorithmes de parcours de graphes et d'heuristiques** pour trouver le chemin optimal pour les fourmis. Les principales étapes de l'algorithme sont les suivantes :

Analyse des données d'entrée pour créer une représentation graphique du labyrinthe.
Appliquer des algorithmes de parcours de graphes (par exemple, l'algorithme de Dijkstra: https://en.wikipedia.org/wiki/Dijkstra%27s_algorithm ) pour trouver les chemins les plus courts entre la pièce de départ et la pièce d'arrivée. Voir plus :https://medium.com/@jamierobertdawson/lem-in-finding-all-the-paths-and-deciding-which-are-worth-it-2503dffb893
Répartir les fourmis le long des chemins tout en évitant les collisions.


## Lancer le programme

- Aller dans le dossier `app`  
- Ouvrir le terminale et taper la commande : `go run . test0.txt`

### Avancement

- [x] Lire un fichier en Go
- [x] Parser le nombre de fourmis (En cours par Séb)
- [x] Parser les rooms
- [x] Parser les liens (Effectuer par Séb)
- [ ] Valider les erreurs (Effectuer par Séb)
- [x] Construire un graphe 

**Avant de poursuivre, grosssssse refacto !**
- Supprimer les commentaires inutiles
- Ajouter les commentaires utiles
- Vérifier les noms des varibles et des fonctions
- Créer une fonction qui sépare le texte en 4 entitées distinctes et vérifie la conformité du fichier texte en retournant une erreur :
    1. le nombre de fournis
    2. la possiton des rooms
    3. les tunnels entre les rooms
    4. les erreurs

    Les erreurs permettrons de gèrer la sécurite du programme pour ne pas qu'il plante. Exemple : vérifier si le texte commence bien par le nombre de fournis, si les rooms on bien un axe X et Y, si les liens ne contient pas de doublons etc .

 En résumé, c'est une fonction qui sépare le texte en 3 données si conforme, sinon renvoie une erreur.

- [ ] Trouver les chemins avec BFS (En cours par Céd et Séb)
- [ ] Gérer plusieurs chemins
- [ ] Simuler les déplacements des fourmis
- [ ] Afficher le résultat