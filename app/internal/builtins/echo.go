package builtins

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

func Echo(ctx *execctx.ExecContext, args []string) execctx.Result {
	newLine := true
	output := args

	if len(args) > 0 && args[0] == "-n" {
		newLine = false
		output = args[1:]
	}

	text := strings.Join(output, " ")

	if newLine {
		fmt.Fprintln(ctx.Stdout, text)
	} else {
		fmt.Fprint(ctx.Stdout, text)
		fmt.Fprint(ctx.Stdout, utils.GetNewline())
	}
	return execctx.Success()
}
