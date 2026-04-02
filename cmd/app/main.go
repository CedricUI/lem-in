package main

import (
	"fmt"
	"lem-in/pkg/parses"
	dataParses "lem-in/pkg/parses/dataParses"
	"lem-in/pkg/utils"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Erreur, il doit y avoir un argument. Exemple : run main.go checkEndInVisited<N°>.txt")
		return
	}

	filePath := os.Args[1]

	lines, err := utils.ReadFile(filePath)
	if err != nil {
		fmt.Println("Erreur : ", err)
		return
	}

	ants, rooms, links, startEndRoom, err := dataParses.DataParses(lines)
	if err != nil {
		fmt.Printf("Erreur de format: %v", err)
		return
	}

	fmt.Printf("**** Retour de la func main ****\nants : %d\nrooms : %v\nlinks : %v\nstartEndRoom: %v\n", ants, rooms, links, startEndRoom)

	room := parses.ParseRooms(rooms)
	var roomNames []string
	for i := range room {
		fmt.Printf("Room: %v, X: %v, Y: %v\n", room[i].Name, room[i].X, room[i].Y)
		roomNames = append(roomNames, room[i].Name)
	}
	fmt.Println("roomNames:\n", roomNames)

	link := parses.ParseLinks(links)
	fmt.Println("links:\n", link)

	mapGraph := utils.Graph(link)
	fmt.Println("- Tableau des Graph:")
	fmt.Println(mapGraph)

	fmt.Println()
	fmt.Println("********************")
	fmt.Println()

	var queues []string
	var visited []string
	endRooms := make(map[string]bool)
	visit := make(map[string]bool)

	// ___________________________________________________________

	for _, roomName := range roomNames {
		visit[roomName] = false
	}

	for startK, startV := range startEndRoom {
		if startK == "##start" {
			queues = append(queues, startV...)
		}
	}

	for endK, endV := range startEndRoom {
		if endK == "##end" {
			for _, v := range endV {
				endRooms[v] = false
			}
		}
	}

	fmt.Println("queues de départ : ", queues)
	fmt.Println("endRooms : ", endRooms)

	fmt.Println()
	fmt.Println("********************")
	fmt.Println()

	// ___________________________________________________________
	for _, start := range queues {
		visit[start] = true
	}

	for len(queues) > 0 {
		current := queues[0]
		queues = queues[1:]

		for _, neighbor := range mapGraph[current] {
			if !visit[neighbor] {
				visit[neighbor] = true
				queues = append(queues, neighbor)
				visited = append(visited, neighbor)

				fmt.Println()
				fmt.Printf("%v -> [%v]  \n", current, neighbor)
				fmt.Println()
				fmt.Println("current : ", current)
				fmt.Println("neighbor : ", neighbor)
				fmt.Println("visited : ", visited)
				fmt.Println("queues : ", queues)
				fmt.Println("visit : ", visit)

				// if !endRooms[] {

				// }

			}
			// fmt.Println()
			// fmt.Printf("%v -> [%v]  \n", current, neighbor)
			// fmt.Println()
			// fmt.Println("current : ", current)
			// fmt.Println("visited : ", visited)
			// fmt.Println("visit : ", visit)
			// fmt.Println("queues : ", queues)
		}

		// fmt.Println("current : ", current)
		// fmt.Println("visited : ", visited)
		// fmt.Println("visit : ", visit)
		// fmt.Println("queues : ", queues)

	}

	//_________________________________________________

}
