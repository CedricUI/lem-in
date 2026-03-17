package utils

import (
	"bufio"
	"fmt"
	"lem-in/internal/models"
	"os"
	"strconv"
	"strings"
)

// ReadFile lit un fichier ligne par ligne et retourne un tableau de chaînes.
// Chaque ligne du fichier est ajoutée dans un slice de string.
// Si le fichier n'existe pas ou ne peut pas être ouvert,
// la fonction retourne une erreur.
func ReadFile(fileName string) ([]string, error) {
	var lines []string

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
		lines = append(lines, word)
	}

	file.Close()
	return lines, nil
}

// ParseRooms extrait les rooms et leurs coordonnées à partir d'un tableau de strings.
// Chaque ligne doit respecter le format : <Nom> <x> <y>.
// La fonction s'arrête lorsqu'elle rencontre une ligne contenant un lien (avec "-").
// Elle retourne un slice de pointeurs vers des structures Room ou une erreur si
// le format des données est invalide.
func ParseRooms(lines []string) ([]*models.Room, error) {
	var rooms []*models.Room

	for i := 1; i < len(lines); i++ {

	// Si la ligne contient "-", cela signifie que les tunnels commencent
	// donc on arrête l'analyse des rooms.
		if strings.Contains(lines[i], "-") {
			break
		}

	// Découpe la ligne en trois éléments : nom, x, y
		numbers := strings.Split(lines[i], " ")
		if len(numbers) != 3 {
			return nil, fmt.Errorf("ligne invalide: %s. Format attendu: <Nom> <x> <y>", lines[i])
		}

		x, err := strconv.Atoi(numbers[1])
		y, err := strconv.Atoi(numbers[2])
		if err != nil {
			return nil, err
		}

	// Création de la room et ajout dans le tableau
		rooms = append(rooms, &models.Room{Name: numbers[0], X: x, Y: y})
	}
	return rooms, nil
}

// DeleteOptions supprime du tableau les lignes contenant les mots
// "start" ou "end". Ces lignes sont utilisées comme options dans le fichier
// mais ne représentent pas des rooms ou des tunnels.
// La fonction retourne un nouveau tableau sans ces options.
func DeleteOptions(lines []string) []string {
	var cleanLines []string
	for _, word := range lines {

	// Si la ligne ne contient pas "start" ni "end",
		// elle est conservée dans le nouveau tableau.
		if !(strings.Contains(word, "start") || strings.Contains(word, "end")) {
			cleanLines = append(cleanLines, word)
		}
	}
	return cleanLines
}

