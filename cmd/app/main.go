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
		fmt.Println("Erreur, il doit y avoir un argument. Exemple : run main.go test<N°>.txt")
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

	var queues []string
	var visited []string
	visit := make(map[string]bool)
	for _, roomName := range roomNames {
		visit[roomName] = false
	}
	fmt.Println("visit : ", visit)

	for k, v := range startEndRoom {
		if k == "##start" {
			queues = append(queues, v...)
		}
	}

	fmt.Println("visited : ", visited)
	fmt.Println("queues : ", queues)
	for _, queue := range queues {
		visited = append(visited, queue)
	}
	fmt.Println("visited : ", visited)
	for _, v := range visited {
		for visitK, visitV := range visit {
			if v == visitK && visitV == false {
				visit[visitK] = true
			}

		}

	}
	fmt.Println("visit : ", visit)

}
