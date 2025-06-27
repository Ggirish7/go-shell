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
	escaped := false
	quoteChar := rune(0)

	for _, r := range input {
		switch {
		case escaped:
			if r == '\n' {
				escaped = false
				continue
			}
			currentToken.WriteRune(r)
			escaped = false

		case r == '\\' && quoteChar != '\'' && quoteChar != '"':
			escaped = true

		case unicode.IsSpace(r) && !inQuotes:
			if currentToken.Len() > 0 {
				tokens = append(tokens, currentToken.String())
				currentToken.Reset()
			}

		case r == '\'' || r == '"':
			if inQuotes && r == quoteChar {
				inQuotes = false
				quoteChar = 0
			} else if !inQuotes {
				inQuotes = true
				quoteChar = r
			} else {
				currentToken.WriteRune(r)
			}

		default:
			currentToken.WriteRune(r)
		}
	}

	if currentToken.Len() > 0 {
		tokens = append(tokens, currentToken.String())
	}

	return tokens
}
