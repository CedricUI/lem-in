package parses

import(
	"strings"
	// "fmt"
	"strconv"
	"lem-in/internal/models"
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
		// if len(numbers) != 3 {
		// 	return nil, fmt.Errorf("ligne invalide: %s. Format attendu: <Nom> <x> <y>", lines[i])
		// }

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