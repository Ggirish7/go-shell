package builtins

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

func Type(ctx *execctx.ExecContext, args []string) execctx.Result {
	value := args[0]

	if IsBuiltin(value) {
		fmt.Fprintf(ctx.Stdout, "%s is a shell builtin\n", value)
		return execctx.Success()
	}

	if path, ok := utils.IsBinPath(value); ok {
		fmt.Fprintf(ctx.Stdout, "%s is %s\n", value, path)
		return execctx.Success()
	}

	fmt.Fprintf(ctx.Stdout, "%v: not found\n", value)
	return execctx.Failure(1)
}
