package utils

import (
	"fmt"
	"strings"
)
//Cette fonction sert à lire et vérifier un lien entre deux rooms.
func ParseLink(ligne string, rooms map[string]bool) ([]string, error){
 parts := strings.Split(ligne, "-" )

// vérification du format
 if len(parts) != 2 {
		return nil, fmt.Errorf("Format de lien invalide")
 }

// TrimSpace pour éviter les erreurs d'espace
// vérification si le nom de la room est vide
roomA := strings.TrimSpace(parts[0])
roomB := strings.TrimSpace(parts[1])
 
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
