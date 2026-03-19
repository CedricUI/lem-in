package parses

import (
	"errors"
	"fmt"
	"lem-in/pkg/utils"
	"strconv"
	"strings"
)

// Elle retourne le nombre de fourmis(ants),
// les slices links et rooms,
// ainsi qu’une erreur si la conversion échoue.
func DataParses(lines []string) (ants int, rooms, links []string, err error) {
	newlines := utils.DeleteOptions(lines)

	ants, err = strconv.Atoi(newlines[0])
	if err != nil {
		return 0, nil, nil, fmt.Errorf("Nombre de fourmis invalide: %v\n", err)
	}

	for i := 1; i < len(newlines); i++ {

		if strings.Contains(newlines[i], " ") {
			rooms = append(rooms, newlines[i])
		}

		if strings.Contains(newlines[i], "-") {
			links = append(links, newlines[i])
		}
	}
	fmt.Println("**** Function DataParse ****")
	fmt.Println("DataParse ants =", ants)
	fmt.Println("DataParse rooms =", rooms)
	fmt.Println("DataParse links =", links)

	err = checkData(ants, rooms, links)
	if err != nil {
		return 0, nil, nil, err
	}

	return ants, rooms, links, nil
}

func checkData(ants int, rooms, links []string) (err error) {
	//Ajouter une nouvel fonction qui vérifie si les rooms existe par rapport à au link:
	err = checkAnts(ants)
	if err != nil {
		return err
	}

	err = checkRooms(rooms)
	if err != nil {
		return err
	}

	err = checkLinks(links)
	if err != nil {
		return err
	}

	return nil
}

func checkAnts(ants int) error {
	if ants <= 0 {
		return fmt.Errorf("Nombre de fourmis invalide: %v. Format attendu: [fournis > 0]\n", ants)
	}
	return nil
}

func checkRooms(rooms []string) (err error) {
	//Ajouter une erreur si les coordonnées sont identiques

	if len(rooms) == 0 {
		return fmt.Errorf("Aucune room trouvée: %v\n", rooms)
	}

	for i := range rooms {
		numbers := strings.Split(rooms[i], " ")

		if len(numbers) != 3 {
			return fmt.Errorf("Room invalide: [%s]. Format attendu: [<Nom> <x> <y>]\n", rooms[i])
		}

		_, err = strconv.Atoi(numbers[1])
		if err != nil {
			return fmt.Errorf("Room invalide: %s. Format attendu: int au lieu de \"%s\"\n", numbers, numbers[1])
		}

		_, err = strconv.Atoi(numbers[2])
		if err != nil {
			return fmt.Errorf("Room invalide: %s. Format attendu: int au lieu de \"%s\"\n", numbers, numbers[2])

		}
	}

	return nil
}

func checkLinks(links []string) error {
	//Ajouter une erreur de format de caractère

	if len(links) == 0 {
		return errors.New("Links est vide")
	}

	for i := 0; i < len(links); i++ {
		parts1 := strings.Split(links[i], "-")
		if len(parts1) != 2 {
			return fmt.Errorf("Seules deux rooms doivent définir un tunnel (link) : %s", links[i])
		}

		for j := i + 1; j < len(links); j++ {
			parts2 := strings.Split(links[j], "-")
			if len(parts2) != 2 {
				return fmt.Errorf("Seules deux rooms doivent définir un tunnel (link): %s", links[j])
			}

			if links[i] == links[j] {
				return fmt.Errorf("Doublon de tunnel (link) : %s. Index : %d et %d", links[i], i, j)
			}

			if parts1[0] == parts2[1] && parts1[1] == parts2[0] {
				return fmt.Errorf("Doublon inversé de tunnel (link) : %s et %s. Index : %d et %d", links[i], links[j], i, j)
			}
		}
	}
	return nil
}
