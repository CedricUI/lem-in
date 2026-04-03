package main

import (
	"fmt"
	"lem-in/pkg/parses"
	dataParses "lem-in/pkg/parses/dataParses"
	"lem-in/pkg/utils"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Erreur, il doit y avoir un argument. Exemple : run main.go file.txt")
		return
	}

	filePath := os.Args[1]
	lines, err := utils.ReadFile(filePath)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	ants, rooms, links, startEndRoom, err := dataParses.DataParses(lines)
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// 1. Affichage du fichier d'origine (requis par le sujet)
	fmt.Println(strings.Join(lines, "\n"))
	fmt.Println()

	// 2. Parsing et préparation du graphe
	roomData := parses.ParseRooms(rooms)
	var roomNames []string
	for _, r := range roomData {
		roomNames = append(roomNames, r.Name)
	}

	linkData := parses.ParseLinks(links)
	mapGraph := utils.Graph(linkData)

	// 3. Lancement du BFS pour trouver le chemin
	path := graphBFS(roomNames, startEndRoom, mapGraph)

	if len(path) == 0 {
		fmt.Println("ERROR: no path found")
		return
	}

	// 4. Déplacement des fourmis
	moveAnts(ants, path)
}

func graphBFS(roomNames []string, startEndRoom map[string][]string, mapGraph map[string][]string) []string {
	queues := []string{}
	visit := make(map[string]bool)
	parent := make(map[string]string) // Pour reconstruire le chemin
	endRooms := make(map[string]bool)
	
	var startNode string
	var endNode string

	// Initialisation
	for _, name := range roomNames {
		visit[name] = false
	}

	for k, V := range startEndRoom {
		if k == "##start" {
			startNode = V[0]
			queues = append(queues, startNode)
			visit[startNode] = true
		} else if k == "##end" {
			endNode = V[0]
			endRooms[endNode] = true
		}
	}

	found := false
	for len(queues) > 0 {
		current := queues[0]
		queues = queues[1:]

		if current == endNode {
			found = true
			break
		}

		for _, neighbor := range mapGraph[current] {
			if !visit[neighbor] {
				visit[neighbor] = true
				parent[neighbor] = current
				queues = append(queues, neighbor)
			}
		}
	}

	// Reconstruction du chemin
	var path []string
	if found {
		curr := endNode
		for curr != "" {
			path = append([]string{curr}, path...)
			curr = parent[curr]
			if curr == startNode {
				path = append([]string{startNode}, path...)
				break
			}
		}
	}
	return path
}

type Ant struct {
	ID    int
	Path  []string
	Index int // Position actuelle dans le slice Path
}

func moveAnts(totalAnts int, path []string) {
	ants := make([]*Ant, totalAnts)
	for i := 0; i < totalAnts; i++ {
		ants[i] = &Ant{ID: i + 1, Path: path, Index: 0}
	}

	finished := 0
	for finished < totalAnts {
		var moves []string
		occupied := make(map[string]bool)

		for _, ant := range ants {
			// Si la fourmi n'est pas encore arrivée
			if ant.Index < len(path)-1 {
				nextIndex := ant.Index + 1
				nextRoom := path[nextIndex]

				// La règle : une fourmi par pièce sauf start et end
				// Mais ici on simplifie car on a un seul chemin
				if !occupied[nextRoom] || nextRoom == path[len(path)-1] {
					ant.Index = nextIndex
					moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, ant.Path[ant.Index]))
					
					// Si ce n'est pas la fin, la pièce est occupée pour ce tour
					if ant.Index < len(path)-1 {
						occupied[nextRoom] = true
					} else {
						finished++
					}
				}
			}
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}
	}
}