package builtins

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
)

func Pwd(ctx *execctx.ExecContext, args []string) execctx.Result {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(ctx.Stderr, "pwd: "+err.Error())
		return execctx.Failure(1)
	}
	fmt.Fprintln(ctx.Stdout, dir)
	return execctx.Success()
}
