package parses

import (
	"errors"
	"fmt"
	"lem-in/pkg/utils"
	"strconv"
	"strings"
)

//Elle retourne le nombre de fourmis(ants),
//les slices links et rooms,
//ainsi qu’une erreur si la conversion échoue.
func DataParses(lines []string )(ants int, links, rooms []string, err error){
	newlines := utils.DeleteOptions(lines)

	err = checkAnts(ants)

	ants, err = strconv.Atoi(newlines[0])
	
	
	for i := 1; i < len(newlines); i++ {
		if strings.Contains(newlines[i], "-") {
			links = append(links, newlines[i])
		}
		
		if strings.Contains(newlines[i], " ") {
			rooms = append(rooms, newlines[i] )
			}	
		}
		err = checkData(ants, links, rooms)
		if err != nil {
			return 0, nil, nil, err
		}
		return ants, links, rooms , nil 
	}
	
	func checkData(ants int, links, rooms []string) error {
		
		if ants <= 0 {
		return fmt.Errorf("checkdata nombre de fourmis invalide\n")
	}

	if len(rooms) == 0 {
		return fmt.Errorf("checkdata aucune room trouvée")
	}
	

	if len(links) == 0 {
		return errors.New("checkdata links est vide")
	}

	for i := 0; i < len(links); i++ {
		parts1 := strings.Split(links[i], "-")
		if len(parts1) != 2 {
			return fmt.Errorf("checkdata seules deux rooms doivent définir un tunnel : %s", links[i])
		}

		for j := i + 1; j < len(links); j++ {
			parts2 := strings.Split(links[j], "-")
			if len(parts2) != 2 {
				return fmt.Errorf("checkdata seules deux rooms doivent définir un tunnel : %s", links[j])
			}

			if links[i] == links[j] {
				return fmt.Errorf("checkdata doublon de tunnel : %s. Index : %d et %d", links[i], i, j)
			}

			if parts1[0] == parts2[1] && parts1[1] == parts2[0] {
				return fmt.Errorf("checkdata doublon inversé de tunnel : %s et %s. Index : %d et %d", links[i], links[j], i, j)
			}
		}
	}

	return nil
}

func checkAnts(ants int ) error {
		if ants <= 0 {
			return fmt.Errorf("checkAnts erreur")

		}
		return nil
}