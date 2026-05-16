package executor

import (
	"fmt"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

func Executor(ctx *execctx.ExecContext, command string, args []string) execctx.Result {
	if _, ok := utils.IsBinPath(command); !ok {
		fmt.Fprintf(ctx.Stderr, "%s: command not found\n", command)
		return execctx.Failure(127)
	}

	cmd := exec.Command(command, args...)
	cmd.Stdout = ctx.Stdout
	cmd.Stderr = ctx.Stderr
	cmd.Stdin = ctx.Stdin

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return execctx.Failure(exitErr.ExitCode())
		}
		return execctx.Failure(1)
	}
	return execctx.Success()
}
