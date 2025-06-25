package builtins

import (
	"os"
	"strconv"
)

func Exit(args []string) {
	code := 0
	if len(args) > 0 {
		argCode, err := strconv.Atoi(args[0])
		if err == nil {
			code = argCode
		}
	}
	os.Exit(code)
}
