package utils

import(
	"fmt"
	"strconv"
	)
// ParseAntCount lit la première valeur du tableau de chaînes et tente
// de la convertir en entier. Cette valeur représente le nombre de fourmis.
// La fonction vérifie d'abord que le tableau n'est pas vide, puis utilise
// strconv.Atoi pour transformer la chaîne en int.
// Si la conversion échoue ou si aucune donnée n'est fournie,
// une erreur est retournée. Sinon, le nombre de fourmis est retourné.	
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