package utils

import (
	"fmt"
	"strings"
)

func ParseLink(ligne string, rooms map[string]bool)[]string{
 parts := strings.Split(ligne, "-" )

 if len(parts) != 2 {
		fmt.Println("invalid link format")
		return nil
 }
 // TrimSace pour eviter les erreur d espace 
roomA := strings.TrimSpace(parts[0])
roomB := strings.TrimSpace(parts[1])
 

 // Est-ce que "0" existe dans mes rooms ?
    if !rooms[roomA] {
        fmt.Printf("ERROR: la room %s n'existe pas\n", roomA)
        return nil
    }

    // Est-ce que "1" existe dans mes rooms ?
    if !rooms[roomB] {
        fmt.Printf("ERROR: la room %s n'existe pas\n", roomB)
        return nil
    }

return []string{roomA, roomB}//return parts
}
