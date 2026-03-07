package utils

import(
	"fmt"
	"strconv"
	)

func ParseAntCount(tableaux []string) (int, error) {
	if len(tableaux)== 0 {
		return 0, fmt.Errorf("aucune donnée")
	}

	ants, err := strconv.Atoi(tableaux[0])
	if err != nil {
		return 0, fmt.Errorf("le nombre de fourmis doit être un int")
	}

	return ants, nil
}