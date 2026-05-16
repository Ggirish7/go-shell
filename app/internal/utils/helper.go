package utils

import (
	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
)

func GetDefaultPrompt() string {
	return config.DefaultPrompt
}

func GetNewline() string {
	return "\r\n"
}

func GetClearScreen() string {
	return "\033[2J\033[H"
}

func IsRedirectOp(arg string) bool {
	switch arg {
	case ">", "1>", ">>", "1>>", "2>", "2>>":
		return true
	}
	return false
}
