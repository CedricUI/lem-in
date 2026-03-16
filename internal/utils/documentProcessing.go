package utils

import (
	"bufio"
	"fmt"
	"lem-in/internal/models"
	"os"
	"strconv"
	"strings"
)

// FileRead lit un fichier ligne par ligne et retourne un tableau de chaînes.
// Chaque ligne du fichier est ajoutée dans un slice de string.
// Si le fichier n'existe pas ou ne peut pas être ouvert,
// la fonction retourne une erreur.
func FileRead(fileName string) ([]string, error) {
	var strArray []string

// Ouvre le fichier donné en paramètre
	file, err := os.Open(fileName)

	if err != nil {
		return nil, err
	}
// Création d'un scanner pour lire le fichier ligne par ligne
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

// Lecture de chaque ligne et ajout dans le tableau
	for scanner.Scan() {
		word := scanner.Text()
		strArray = append(strArray, word)
	}

	file.Close()
	return strArray, nil
}

// ParseRoom extrait les rooms et leurs coordonnées à partir d'un tableau de strings.
// Chaque ligne doit respecter le format : <Nom> <x> <y>.
// La fonction s'arrête lorsqu'elle rencontre une ligne contenant un lien (avec "-").
// Elle retourne un slice de pointeurs vers des structures Room ou une erreur si
// le format des données est invalide.
func ParseRoom(strArray []string) ([]*models.Room, error) {
	var rooms []*models.Room

	for i := 1; i < len(strArray); i++ {

	// Si la ligne contient "-", cela signifie que les tunnels commencent
	// donc on arrête l'analyse des rooms.
		if strings.Contains(strArray[i], "-") {
			break
		}

	// Découpe la ligne en trois éléments : nom, x, y
		numberArray := strings.Split(strArray[i], " ")
		if len(numberArray) != 3 {
			return nil, fmt.Errorf("ligne invalide: %s. Format attendu: <Nom> <x> <y>", strArray[i])
		}

		x, err := strconv.Atoi(numberArray[1])
		y, err := strconv.Atoi(numberArray[2])
		if err != nil {
			return nil, err
		}

	// Création de la room et ajout dans le tableau
		rooms = append(rooms, &models.Room{Name: numberArray[0], X: x, Y: y})
	}
	return rooms, nil
}

// DeleteOptions supprime du tableau les lignes contenant les mots
// "start" ou "end". Ces lignes sont utilisées comme options dans le fichier
// mais ne représentent pas des rooms ou des tunnels.
// La fonction retourne un nouveau tableau sans ces options.
func DeleteOptions(strArray []string) []string {
	var newStrArray []string
	for _, word := range strArray {

	// Si la ligne ne contient pas "start" ni "end",
		// elle est conservée dans le nouveau tableau.
		if !(strings.Contains(word, "start") || strings.Contains(word, "end")) {
			newStrArray = append(newStrArray, word)
		}
	}
	return newStrArray
}
