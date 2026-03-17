package main

import (
	"errors"
	"fmt"
	"lem-in/internal/models"
	"lem-in/internal/utils"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Erreur, il doit y avoir un argument. Exemple : run main.go test<N°>.txt")
		return
	}

	filePath := "../../" + os.Args[1]

	textArray, err := utils.FileRead(filePath)

	if err != nil {
		fmt.Println("Erreur : ", err)
		return
	}
	fmt.Println("- Tableau du parcours :\n", textArray)

	newTextArray := utils.DeleteOptions(textArray)
	fmt.Println("- Suppression des options :\n", newTextArray)

	roomMap, err := utils.ParseRoom(newTextArray)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("- Tableau des Rooms:")
	for i := range roomMap {
		fmt.Printf("Name: %v, X: %v, Y: %v\n", roomMap[i].Name, roomMap[i].X, roomMap[i].Y)
	}

	// 	// créer la map des noms de rooms
	// 	rooms := make(map[string]bool)
	// 	for i := range roomMap {
	// 		rooms[roomMap[i].Name] = true
	// 	}
	// fmt.Println("- Rooms existantes :", rooms)

	// fmt.Println("- Tableau des liens :")
	// 	for _, line := range newTextArray {
	// 		if strings.Contains(line, "-") {
	// 			link := utils.ParseLink(line, rooms)
	// 			if link != nil {
	// 				fmt.Println(link)
	// 			}
	// 		}
	// 	}

	links, err := MapLink(newTextArray, roomMap)
	fmt.Println("links:\n", links)

	// var links = [][]string{{"0", "4"}, {"0", "6"}, {"1", "2"}, {"1", "3"}}
	mapGraph, err := utils.Graph(links)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("- Tableau des Graph:")
	fmt.Println(mapGraph)
}

func MapLink(newTextArray []string, roomMap []*models.Room) ([][]string, error) {
	var link []string
	var links [][]string
	// créer la map des noms de rooms
	rooms := make(map[string]bool)
	for i := range roomMap {
		rooms[roomMap[i].Name] = true
	}
	fmt.Println("- Rooms existantes :", rooms)

	fmt.Println("- Tableau des liens :")
	for _, line := range newTextArray {
		if strings.Contains(line, "-") {
			link, _ = utils.ParseLink(line, rooms)
			if link != nil {
				links = append(links, link)
				fmt.Println(link)
			} else {
				return nil, errors.New("links est vide")
			}
		}
	}
	return links, nil
}
