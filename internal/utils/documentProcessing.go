package utils

import (
	"bufio"
	"fmt"
	"os"
)

// fileRead() permet de lire un fichier et d'envoyer une erreur
// si celui-ci n'est pas trouvé ou un tableau de string si le text est trouvé.
func FileRead(fileName string) ([]string, error) {
	var strArray []string
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Erreur : ", err)
		return nil, err
	}

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		strArray = append(strArray, line)
	}

	file.Close()
	return strArray, nil
}
