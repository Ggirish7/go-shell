package builtins

import (
	"strconv"

	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
)

func Exit(args []string) {
	code := 0
	if len(args) > 0 {
		argCode, err := strconv.Atoi(args[0])
		if err == nil {
			code = argCode
		}
	}
	config.ExitShell <- code
}
