package builtins

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
)

func Cd(ctx *execctx.ExecContext, args []string) execctx.Result {
	if len(args) == 0 {
		return execctx.Failure(1)
	}

	path := args[0]

	if path == "~" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(ctx.Stderr, "cd: %s: %v\n", path, err)
			return execctx.Failure(1)
		}
		path = homeDir
	}

	if err := os.Chdir(path); err != nil {
		fmt.Fprintf(ctx.Stderr, "cd: %s: No such file or directory\n", path)
		return execctx.Failure(1)
	}
	return execctx.Success()
}
