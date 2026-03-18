package parses

import (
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
	ants, err = strconv.Atoi(newlines[0])
	if err!= nil{
		return -0, nil, nil, fmt.Errorf("Erreur de format: %v\n", err)
		}

	for i:=1; len(newlines) >i ; i++{
		if strings.Contains(newlines[i], "-") {
			links = append(links, newlines[i])
		}
		
		if strings.Contains(newlines[i], " ") {
			rooms = append(rooms, newlines[i] )
		}	
	}
	
return ants, links, rooms , nil 
}