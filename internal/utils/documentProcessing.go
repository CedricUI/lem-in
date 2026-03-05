package utils

import (
	"bufio"
	"os"
)

// FileRead() permet de lire un fichier et renvoie un tableau de string.
// Si ce fichier n'est pas trouvé il envoie une erreur.
func FileRead(fileName string) ([]string, error) {
	var strArray []string
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		word := scanner.Text()
		strArray = append(strArray, word)
	}

	file.Close()
	return strArray, nil
}
