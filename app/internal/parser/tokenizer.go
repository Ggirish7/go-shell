package parser

import "strings"

func Tokenize(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil // Return nil for empty input
	}
	return strings.Fields(input)
}
