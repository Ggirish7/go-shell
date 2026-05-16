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
