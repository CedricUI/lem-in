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
	for i := range room {
		fmt.Printf("Room: %v, X: %v, Y: %v\n", room[i].Name, room[i].X, room[i].Y)
	}

	link := parses.ParseLinks(links)
	fmt.Println("links:\n", link)

	mapGraph := utils.Graph(link)
	fmt.Println("- Tableau des Graph:")
	fmt.Println(mapGraph)

	// fmt.Println("Start = ", startEndRoom[0])

}
