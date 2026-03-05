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
	fmt.Println(filePath)

	textArray, err := utils.FileRead(filePath)
	if err != nil {
		fmt.Println("Erreur : ", err)
		return
	}

	fmt.Println(textArray)
}
