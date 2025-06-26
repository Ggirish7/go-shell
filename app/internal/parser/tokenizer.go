package parser

import (
	"strings"
	"unicode"
)

func Tokenize(input string) []string {

	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}
	var tokens []string
	var currentToken strings.Builder
	inQuotes := false
	quoteChar := rune(0)

	for _, char := range input {
		switch {

		case unicode.IsSpace(char) && !inQuotes:
			if currentToken.Len() > 0 {
				tokens = append(tokens, currentToken.String())
				currentToken.Reset()
			}

		case char == '\'' || char == '"':
			if inQuotes && char == quoteChar {
				inQuotes = false
			} else if !inQuotes {
				inQuotes = true
				quoteChar = char
			} else {
				currentToken.WriteRune(char)
			}

		default:
			currentToken.WriteRune(char)

		}
	}

	if currentToken.Len() > 0 {
		tokens = append(tokens, currentToken.String())
		currentToken.Reset()
	}

	return tokens
}
