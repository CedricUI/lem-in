package main

import (
	"fmt"
	"lem-in/internal/utils"
	"os"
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
		fmt.Printf("Name: %v, X: %v, Y: %v\n", roomMap[i].Name, roomMap[i].X, roomMap[i].X)
	}

}
