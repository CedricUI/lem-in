package utils

import (
	"bufio"
	"fmt"
	"os"
)

// fileRead() permet de lire un fichier et d'envoyer une erreur
// si celui-ci n'est pas trouvé
func FileRead(fileName string) {
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Erreur : ", err)
		return
	}

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}

	file.Close()
}
