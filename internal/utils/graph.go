package utils

import "errors"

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
