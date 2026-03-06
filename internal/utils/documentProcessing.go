package utils

import (
	"bufio"
	"fmt"
	"lem-in/internal/models"
	"os"
	"strconv"
	"strings"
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

// ParseRoom permet d'extraire les pièces et les coordonnées dans un tableau.
// Cette fonction renvoit soit un tableau, soit une erreur.
func ParseRoom(strArray []string) ([]*models.Room, error) {
	var rooms []*models.Room

	for i := 1; i < len(strArray); i++ {
		if strings.Contains(strArray[i], "-") {
			break
		}

		numberArray := strings.Split(strArray[i], " ")
		if len(numberArray) != 3 {
			return nil, fmt.Errorf("ligne invalide: %s. Format attendu: <Nom> <x> <y>", strArray[i])
		}

		x, err := strconv.Atoi(numberArray[1])
		y, err := strconv.Atoi(numberArray[2])
		if err != nil {
			return nil, err
		}

		rooms = append(rooms, &models.Room{Name: numberArray[0], X: x, Y: y})
	}
	return rooms, nil
}

func DeleteOptions(strArray []string) []string {
	var newStrArray []string
	for _, word := range strArray {
		if !(strings.Contains(word, "start") || strings.Contains(word, "end")) {
			newStrArray = append(newStrArray, word)
		}
	}
	return newStrArray
}
