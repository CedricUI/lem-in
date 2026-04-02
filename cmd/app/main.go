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
	var endRooms []string
	visit := make(map[string]bool)

	for endK, endV := range startEndRoom {
		if endK == "##end" {
			endRooms = append(endRooms, endV...)
		}
	}
	fmt.Println("endRooms : ", endRooms)

	for _, roomName := range roomNames {
		visit[roomName] = false
	}
	fmt.Println("visit : ", visit)

	for startK, startV := range startEndRoom {
		if startK == "##start" {
			queues = append(queues, startV...)
		}
	}

	fmt.Println("visited : ", visited)
	fmt.Println("queues : ", queues)
	for _, queue := range queues {
		visited = append(visited, queue)
	}

	for _, v := range visited {
		for visitK, visitV := range visit {
			if v == visitK && visitV == false {
				visit[visitK] = true
			}
		}
	}

	fmt.Println()
	fmt.Println("********************")
	fmt.Println()

	var checkEndInVisited []string

	//_________________________________________________________
	// i := false
	// for i == false {
	// for len(queues) > 0 {
	// traitement
	// }

	fmt.Println("---------------")

	fmt.Println("visited : ", visited)
	fmt.Println("queues : ", queues)

	var newQueue []string
	for _, q := range queues {
		found := false
		for _, v := range visited {
			if q == v {
				found = true
				break
			}
		}
		if !found {
			newQueue = append(newQueue, q)
		}
	}
	queues = newQueue

	fmt.Println("::::::::::::::::::::::::")

	fmt.Println("visited : ", visited)
	fmt.Println("queues : ", queues)

	fmt.Println("---------------")

	fmt.Println("visit : ", visit)

	for _, r := range visited {
		neighbors := mapGraph[r]
		for _, room := range neighbors {
			if !visit[room] {
				queues = append(queues, room)
				visit[room] = true
			}
		}
	}

	fmt.Println("visited : ", visited)
	fmt.Println("queues : ", queues)

	// implanter queues dans visited
	visited = append(visited, queues...)

	for _, endRoom := range endRooms {
		if visit[endRoom] {
			checkEndInVisited = append(checkEndInVisited, endRoom)
		}
	}

	fmt.Println("endRoom : ", endRooms)
	fmt.Println("checkEndInVisited : ", checkEndInVisited)

	// }
	//_________________________________________________

}
