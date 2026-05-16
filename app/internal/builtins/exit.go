package builtins

import (
	"strconv"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
)

func Exit(ctx *execctx.ExecContext, args []string) execctx.Result {
	code := 0
	if len(args) > 0 {
		argCode, err := strconv.Atoi(args[0])
		if err == nil {
			code = argCode
		}
	}
	return execctx.ExitWith(code)
}
