package dataParses

import (
	"errors"
)

func checkStartEndData(startEndRoom map[string][]string) error {
	for _, v := range startEndRoom {
		for _, str := range v {

			if str == "" {
				return errors.New("Le nom d'une room start ou end ne peut pas être un caractère vide.\n")
			}
		}
	}
	return nil
}
