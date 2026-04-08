package main

import (
	"fmt"
	"lem-in/pkg/parses"
	dataParses "lem-in/pkg/parses/dataParses"
	"lem-in/pkg/utils"
	"math"
	"os"
	"sort"
	"strings"
)

type PathInfo struct {
	Path   []string
	AntNbr int
}

type Ant struct {
	ID    int
	Path  []string
	Index int
}

var finalPaths [][]string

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
		fmt.Println(err)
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
	fmt.Println()
	fmt.Println("roomNames : ", roomNames)
	fmt.Println("startEndRoom : ", startEndRoom)
	fmt.Println("ants : ", ants)
	fmt.Println()

	linkData := parses.ParseLinks(links)
	mapGraph := utils.Graph(linkData)
	fmt.Println(mapGraph)

	// 3. Lancement du DFS pour trouver le chemin
	start := startEndRoom["##start"][0]
	graphDFS(startEndRoom, mapGraph, nil, start)
	if len(finalPaths) == 0 {
		fmt.Println("ERROR: no path found")
		return
	}
	fmt.Println()
	fmt.Println("finalPaths :", finalPaths)
	fmt.Println()

	finalPathsTest := parsespath(startEndRoom)

	fmt.Println()
	fmt.Println("finalPathsTest :", finalPathsTest)
	fmt.Println()

	nbrexit := howmanyend(links, start)
	fmt.Println(nbrexit)
	selectedpath := selectepath(finalPathsTest, nbrexit)
	if len(selectedpath) == 0 {
		fmt.Println("ERROR: no valid path combination found")
		return
	}

	// 4. Déplacement des fourmis
	pathInfos := convertToPathInfo(selectedpath)
	moveAllAnts(ants, pathInfos)

}

/*
prendre un nombre de chemin a trouver (le nbr de tunel qui menne a la sortie)
prend tout les chemin possible (fptest) du plus petit au plus grand
ressort les chemins voulu
*/
func selectepath(fptest [][]string, nbr int) [][]string {
	var bestSet [][]string

	for i := 0; i < len(fptest); i++ {
		currentSet := [][]string{fptest[i]}

		for j := 0; j < len(fptest); j++ {
			if i == j {
				continue
			}
			if !iscross(currentSet, fptest[j]) {
				currentSet = append(currentSet, fptest[j])
			}
			if len(currentSet) == nbr {
				return currentSet
			}
		}

		// Garde le meilleur ensemble trouvé jusqu'ici
		if len(currentSet) > len(bestSet) {
			bestSet = currentSet
		}
	}

	return bestSet // jamais nil, au pire le premier chemin seul
}

/*
retourne false si aucune salle n'as de room qui entre en collision
*/
func iscross(selectedpath [][]string, path []string) bool {
	// salles internes de path
	inner2 := path[1 : len(path)-1]

	// set pour path
	set2 := make(map[string]bool)
	for _, room := range inner2 {
		set2[room] = true
	}

	// comparer path avec chaque path de selectedpath
	for _, p := range selectedpath {
		if len(p) < 2 {
			continue
		}

		inner1 := p[1 : len(p)-1]

		for _, room := range inner1 {
			if set2[room] {
				return true // salle commune trouvée
			}
		}
	}

	return false // aucune salle commune
}

/*
permet de compter le nombre de chemins menant a la sortie
*/
func howmanyend(links []string, start string) int {
	count := 0
	for _, link := range links {
		parts := strings.Split(link, "-")
		if parts[0] == start || parts[1] == start {
			count++
		}
	}
	return count
}

/*
trier les chemin en regardant ceux qui on une end
- du plus petit au plus grand
*/
func parsespath(startEndRoom map[string][]string) [][]string {
	var finalPathsTest [][]string

	for _, finalPath := range finalPaths {
		if contains(finalPath, startEndRoom["##start"][0]) &&
			contains(finalPath, startEndRoom["##end"][0]) {
			finalPathsTest = append(finalPathsTest, finalPath)
		}
	}

	// Tri du plus petit chemin au plus grand
	sort.Slice(finalPathsTest, func(i, j int) bool {
		return len(finalPathsTest[i]) < len(finalPathsTest[j])
	})

	return finalPathsTest
}

func contains(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

/*
retourn tout les chemins possible
*/
func graphDFS(startend, graph map[string][]string, path []string, current string) {
	newPath := append([]string{}, path...)
	newPath = append(newPath, current)

	if current == startend["##end"][0] {
		finalPaths = append(finalPaths, newPath)
		return
	}

	for _, next := range graph[current] {
		if !isvisited(next, newPath) {
			graphDFS(startend, graph, newPath, next)
		}
	}
}

func isvisited(tunel string, path []string) bool {

	for _, cur := range path {
		if cur == tunel {
			return true
		}
	}

	return false

}

func moveAllAnts(totalAnts int, finalPaths []PathInfo) {

	// --- 1. Distribution des fourmis (inchangée, elle est correcte) ---
	for i := 0; i < totalAnts; i++ {
		bestIndex := 0
		minTime := math.MaxInt32

		for j, p := range finalPaths {
			finishTime := (len(p.Path) - 1) + p.AntNbr
			if finishTime < minTime {
				minTime = finishTime
				bestIndex = j
			}
		}
		finalPaths[bestIndex].AntNbr++
	}

	// --- 2. Création des fourmis en alternant les chemins ---
	// Au lieu de créer toutes les fourmis du chemin 0 puis du chemin 1,
	// on alterne : fourmi 1 sur chemin 0, fourmi 2 sur chemin 1, etc.
	// Ainsi L1 et L2 partent ensemble dès le tour 1.
	var ants []*Ant
	id := 1

	// Trouver le max d'AntNbr pour savoir combien de "rounds" d'affectation
	maxAnts := 0
	for _, p := range finalPaths {
		if p.AntNbr > maxAnts {
			maxAnts = p.AntNbr
		}
	}

	for round := 0; round < maxAnts; round++ {
		for _, p := range finalPaths {
			if round < p.AntNbr {
				ants = append(ants, &Ant{
					ID:    id,
					Path:  p.Path,
					Index: 0,
				})
				id++
			}
		}
	}

	// --- 3. Simulation du déplacement ---
	// On marque aussi la salle START comme occupée pour éviter
	// que deux fourmis soient au même endroit
	finished := 0

	for finished < totalAnts {
		var moves []string
		// occupied représente les salles qui seront occupées EN FIN de tour
		occupied := make(map[string]bool)

		for _, ant := range ants {
			if ant.Index >= len(ant.Path)-1 {
				continue
			}

			nextIndex := ant.Index + 1
			nextRoom := ant.Path[nextIndex]
			isEnd := nextIndex == len(ant.Path)-1

			occupyKey := nextRoom
			if isEnd {
				occupyKey = "end:" + ant.Path[nextIndex-1]
			}

			if !occupied[occupyKey] {
				ant.Index = nextIndex
				moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, nextRoom))
				occupied[occupyKey] = true
				if isEnd {
					finished++
				}
			}
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}
	}
}

/*
prend path et le convertie en pathInfo
*/
func convertToPathInfo(paths [][]string) []PathInfo {
	result := make([]PathInfo, len(paths))
	for i, p := range paths {
		result[i] = PathInfo{
			Path:   p,
			AntNbr: 0,
		}
	}
	return result
}
