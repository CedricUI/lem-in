package utils

import (
	"bufio"
	"os"
	"strings"
)

// ReadFile lit un fichier ligne par ligne et retourne un tableau de chaînes.
// Chaque ligne du fichier est ajoutée dans un slice de string.
// Si le fichier n'existe pas ou ne peut pas être ouvert,
// la fonction retourne une erreur.
func ReadFile(fileName string) ([]string, error) {
	var lines []string

// Ouvre le fichier donné en paramètre
	file, err := os.Open(fileName)

	if err != nil {
		return nil, err
	}
// Création d'un scanner pour lire le fichier ligne par ligne
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

// Lecture de chaque ligne et ajout dans le tableau
	for scanner.Scan() {
		word := scanner.Text()
		lines = append(lines, word)
	}

	file.Close()
	return lines, nil
}



// DeleteOptions supprime du tableau les lignes contenant les mots
// "start" ou "end". Ces lignes sont utilisées comme options dans le fichier
// mais ne représentent pas des rooms ou des tunnels.
// La fonction retourne un nouveau tableau sans ces options.
func DeleteOptions(lines []string) []string {
	var cleanLines []string
	for _, word := range lines {

	// Si la ligne ne contient pas "start" ni "end",
		// elle est conservée dans le nouveau tableau.
		if !(strings.Contains(word, "start") || strings.Contains(word, "end")) {
			cleanLines = append(cleanLines, word)
		}
	}
	return cleanLines
}

