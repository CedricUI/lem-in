package utils

import (
	"errors"
	"fmt"
	"slices"
)

// Cette fonction sert à construire un graphe non orienté à partir d’une liste de liens entre des rooms.
// Si le graphe est valide la fonction returne un tableau de map, sinon une erreur.
func Graph(links [][]string) (map[string][]string, error) {
	mapGraph := map[string][]string{}

	err := checkLinks(links)
	if err != nil {
		return nil, err
	}

	for _, link := range links {
		mapGraph[link[0]] = append(mapGraph[link[0]], link[1])
		mapGraph[link[1]] = append(mapGraph[link[1]], link[0])
	}

	return mapGraph, nil
}

// Cette fonction vérifie si les liens sont corrects.
// Si ce n'est pas le cas, il retourne une erreur.
func checkLinks(links [][]string) error {
	if len(links) == 0 {
		return errors.New("links est vide")
	}

	for i := 0; i < len(links); i++ {
		if len(links[i]) != 2 {
			return fmt.Errorf("Seul deux rooms doivent définir un tunnel:\nErreur : %v au lieu de room1-room2", links[i])
		}
		for j := i; j < len(links); j++ {
			if j+1 < len(links) && slices.Equal(links[i], links[j+1]) {
				return fmt.Errorf("Doublon de tunnel: %v. Index: %d et %d\n", links[i], i, j+1)
			}
			if j+1 < len(links) && links[j+1][0] == links[i][1] && links[j+1][1] == links[i][0] {
				return fmt.Errorf("Doublon inversé de tunnel: %v != %v. Index: %d et %d\n", links[i], links[j+1], i, j+1)

			}
		}
	}
	return nil
}
