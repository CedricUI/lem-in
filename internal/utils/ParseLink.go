package utils

import (
	"fmt"
	"strings"
)

func ParseLink(ligne string, rooms map[string]bool)[]string{
 parts := strings.Split(ligne, "-" )

 // vérification du format
 if len(parts) != 2 {
		fmt.Println("Format de lien invalide")
		return nil
 }

 // TrimSpace pour éviter les erreurs d'espace
// vérification si le nom de la room est vide
roomA := strings.TrimSpace(parts[0])
roomB := strings.TrimSpace(parts[1])
 
// verification si le non de la room es vide et retoune un ereur
	if roomA == "" || roomB == "" {
	fmt.Println("ERREUR : nom de salle vide dans le lien")
	return nil
}

// verification si la roomA n'est pas la meme que la roomB
if roomA == roomB {
	fmt.Println(" ERREUR:les room ne peuve pas étre éguale")
		return nil
	}


 // Est-ce que "0" existe dans mes rooms ?
    if !rooms[roomA] {
        fmt.Printf("ERREUR: la room %s n'existe pas\n", roomA)
        return nil
    }

    // Est-ce que "1" existe dans mes rooms ?
    if !rooms[roomB] {
        fmt.Printf("ERREUR: la room %s n'existe pas\n", roomB)
        return nil
    }

	
	
return []string{roomA, roomB}//return parts
}
