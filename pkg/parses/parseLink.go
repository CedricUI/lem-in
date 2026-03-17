package parses

import (
	"fmt"
	"strings"
	"errors"
	"lem-in/internal/models"
)

// ParseLinks extrait les liens valides entre rooms.
// Vérifie chaque ligne avec parsedLink().
// Retourne la liste des liens ou une erreur.
func ParseLinks(Lines []string, roomModels []*models.Room) ([][]string, error) {
	var link []string
	var links [][]string
	// créer la map des noms de rooms
	rooms := make(map[string]bool)
	for i := range roomModels {
		rooms[roomModels[i].Name] = true
	}
	fmt.Println("- Rooms existantes :", rooms)

	fmt.Println("- Tableau des liens :")
	for _, line := range Lines {
		if strings.Contains(line, "-") {
			link, _ = parsedLink(line, rooms)
			if link != nil {
				links = append(links, link)
				fmt.Println(link)
			} else {
				return nil, errors.New("links est vide")
			}
		}
	}
	return links, nil
}


//Cette fonction sert à lire et vérifier un lien entre deux rooms.
func parsedLink(ligne string, rooms map[string]bool) ([]string, error){
 split := strings.Split(ligne, "-" )

// vérification du format
 if len(split) != 2 {
		return nil, fmt.Errorf("Format de lien invalide")
 }

// TrimSpace pour éviter les erreurs d'espace
// vérification si le nom de la room est vide
roomA := strings.TrimSpace(split[0])
roomB := strings.TrimSpace(split[1])
 
// verification si le non de la room es vide et retoune un ereur
	if roomA == "" || roomB == "" {
	
	return nil, fmt.Errorf("ERREUR : nom de salle vide dans le lien")
}

// verification si la roomA n'est pas la meme que la roomB
if roomA == roomB {
	fmt.Printf(" ERREUR:les room ne peuve pas étre éguale")
		return nil, fmt.Errorf(" ERREUR:les room ne peuve pas étre éguale")
	}

// Parcourt les deux rooms du lien (roomA et roomB) pour vérifier qu'elles
// existent bien dans la map `rooms`. Si une room n'est pas trouvée dans la
// map, la fonction retourne immédiatement une erreur indiquant que cette
// room n'existe pas.
for _, room := range []string{roomA, roomB} {
		if !rooms[room] {
			return nil, fmt.Errorf("la room %s n'existe pas", room)
		}
	}

// Si toutes les vérifications ont réussi, la fonction retourne
// un slice contenant les deux rooms du lien (roomA et roomB).
// `nil` indique qu'aucune erreur ne s'est produite.
return []string{roomA, roomB}, nil
}
