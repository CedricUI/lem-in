package test

import "errors"

//1 separation des données "A-B" => "A" et "B"
//2 Initialiser le map
//3 Ajouter les données à la map
// Attention au double sens des chemins A-B.
// Si A va vers B alors B va vers A
//Exemple : A->B et B->A donc 2 de clés pour 1 lien

/***** Mémo
Quand tu lis une connexion :

X-Y

Ton cerveau doit penser :

1. séparer X et Y
2. ajouter Y comme voisin de X
3. ajouter X comme voisin de Y
*/

var Graphe = map[string][]string{
	"0": {"4", "6"},
	"1": {"2", "3"},
}

func Graph(links [][]string) (map[string][]string, error) {
	mapGraph := map[string][]string{}

	if len(links) == 0 {
		return nil, errors.New("links est vide")
	}

	for _, link := range links {
		mapGraph[link[0]] = append(mapGraph[link[0]], link[1])
		mapGraph[link[1]] = append(mapGraph[link[1]], link[0])
	}

	return mapGraph, nil
}
