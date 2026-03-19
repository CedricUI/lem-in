package parses

import (
	"strings"
	// "fmt"
	"lem-in/internal/models"
	"strconv"
)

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
		x, _ := strconv.Atoi(numbers[1])
		y, _ := strconv.Atoi(numbers[2])

		// Création de la room et ajout dans le tableau
		rooms = append(rooms, &models.Room{Name: numbers[0], X: x, Y: y})
	}
	return rooms, nil
}
