package parses

import (
	"strings"
)

func ParseLinks(Lines []string) [][]string {
	var links [][]string

	for _, line := range Lines {
		links = append(links, strings.Split(line, "-"))
	}
	return links
}
