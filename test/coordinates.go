package test

//  1  procedure BFS(G, root) is
//  2      let Q be a queue
//  3      label root as explored
//  4      Q.enqueue(root)
//  5      while Q is not empty do
//  6          v := Q.dequeue()
//  7          if v is the goal then
//  8              return v
//  9          for all edges from v to w in G.adjacentEdges(v) do
// 10              if w is not labeled as explored then
// 11                  label w as explored
// 12                  w.parent := v
// 13                  Q.enqueue(w)

/*
L’algorithme BFS parcourt un graphe en visitant d’abord les nœuds du niveau
de profondeur courant, avant de passer au niveau suivant.
Il démarre depuis un point choisi, visite d’abord ses voisins immédiats,
puis les voisins de ces voisins, et ainsi de suite,
jusqu’à ce qu’une condition soit atteinte ou que tout le graphe ait été parcouru.

Tableau de noeud visité + un tableau de vérifiacation de noeud qui a été visité (pour améliorer les performances)
File d'attente


1)Trouver le point de départ
2)Trouver les voisins
3)Sauvegarder l'avance en mémoire
4)Dire si visité
Ainsi de suite


*/
