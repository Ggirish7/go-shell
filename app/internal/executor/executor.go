package executor

import (
	"fmt"
	"io"
	"os"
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
	cmd.Stdin = unwrapReader(ctx.Stdin)
	cmd.Stdout = unwrapWriter(ctx.Stdout)
	cmd.Stderr = unwrapWriter(ctx.Stderr)

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return execctx.Failure(exitErr.ExitCode())
		}
		return execctx.Failure(1)
	}
	return execctx.Success()
}

func unwrapWriter(w any) io.Writer {
	type unwrapper interface {
		Unwrap() any
	}

	if u, ok := w.(unwrapper); ok {
		if f, ok := u.Unwrap().(*os.File); ok {
			return f
		}
	}
	return w.(io.Writer)
}

func unwrapReader(r any) io.Reader {
	type unwrapper interface {
		Unwrap() any
	}

	if u, ok := r.(unwrapper); ok {
		if f, ok := u.Unwrap().(*os.File); ok {
			return f
		}
	}
	return r.(io.Reader)
}
