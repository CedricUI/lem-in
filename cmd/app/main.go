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

	fileName := "../../" + os.Args[1]

	utils.FileRead(fileName)
}
