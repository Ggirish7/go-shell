package utils

import (
	"os"
	"strings"
)

func Complete(input string) []string {

	paths := strings.Split(os.Getenv("PATH"), ":")
	seen := make(map[string]bool)
	var matches []string

	for _, dir := range paths {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, file := range files {
			name := file.Name()

			if strings.HasPrefix(name, input) && !seen[name] {
				matches = append(matches, name)
				seen[name] = true
			}

		}
	}
	return matches
}
