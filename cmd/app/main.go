package main

import (
	"fmt"
	dataParses "lem-in/pkg/parses/dataParses"
	"lem-in/pkg/utils"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Erreur, il doit y avoir un argument. Exemple : run main.go test<N°>.txt")
		return
	}

	filePath := "../../" + os.Args[1]

	lines, err := utils.ReadFile(filePath)

	if err != nil {
		fmt.Println("Erreur : ", err)
		return
	}
	antstest, roomstest, linkstest, errtest := dataParses.DataParses(lines)
	if errtest != nil {
		fmt.Printf("Erreur de format: %v", errtest)
		return
	}
	fmt.Printf("**** Retour de la func main ****\nants : %d\nrooms : %v\nlinks %v\n", antstest, roomstest, linkstest)

	// fmt.Println("- Tableau du parcours :\n", lines)

	// newlines := utils.DeleteOptions(lines)

	// fmt.Println("- Suppression des options :\n", newlines)

	// rooms, err := parses.ParseRooms(newlines)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	// fmt.Println("- Tableau des Rooms:")
	// for i := range rooms {
	// 	fmt.Printf("Name: %v, X: %v, Y: %v\n", rooms[i].Name, rooms[i].X, rooms[i].Y)
	// }

	// links, err := parses.ParseLinks(newlines, rooms)
	// fmt.Println("links:\n", links)

	// mapGraph, err := utils.Graph(links)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println("- Tableau des Graph:")
	// fmt.Println(mapGraph)
}
