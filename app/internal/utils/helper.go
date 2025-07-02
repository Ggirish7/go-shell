package utils

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
)

func GetDefaultPrompt() string {
	return config.DefaultPrompt
}

func PrintPrompt() {
	fmt.Fprint(os.Stdout, GetDefaultPrompt())
}

func PrintNewline() {
	fmt.Fprint(os.Stdout, "\r\n")
}
