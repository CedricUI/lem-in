package dataParses

import (
	"fmt"
	"lem-in/pkg/utils"
	"strconv"
	"strings"
)

/*
	DataParses retourne :

(1) le nombre de fourmis (ants),
(2) une slice de rooms,
(3) une slice de links,
(4) ainsi qu’une erreur si le format attendu n'est pas le bon.
*/
func DataParses(lines []string) (ants int, rooms, links []string, err error) {
	newlines := utils.DeleteOptions(lines)

	ants, err = strconv.Atoi(newlines[0])
	if err != nil {
		return 0, nil, nil, fmt.Errorf("Nombre de fourmis invalide: %v\n", err)
	}

	for i := 1; i < len(newlines); i++ {
		newlines[i] = strings.TrimSpace(newlines[i])
	
		if newlines[i] == "" {
    continue
}

		if strings.Contains(newlines[i], " ") && !strings.Contains(newlines[i], "-") {
			rooms = append(rooms, newlines[i])
		} else if strings.Contains(newlines[i], "-") && !strings.Contains(newlines[i], " ") {
			links = append(links, newlines[i])
		} else {
			return 0, nil, nil, fmt.Errorf("La liaison des tunnels (links) \"%s\" doit être représentée avec ce caractère \"-\" au lieu de \"%c\"\n", newlines[i], newlines[i][1])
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
