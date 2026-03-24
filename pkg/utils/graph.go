package utils

func Graph(links [][]string) map[string][]string {
	graphs := map[string][]string{}

	// Parcourt tous les liens pour construire le graphe
	// Comme le graphe est non orienté, chaque room est ajoutée
	// dans la liste des voisins de l'autre.
	for _, link := range links {
		graphs[link[0]] = append(graphs[link[0]], link[1])
		graphs[link[1]] = append(graphs[link[1]], link[0])
	}

	return graphs
}
