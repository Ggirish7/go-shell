package builtins

import (
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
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
		fmt.Fprintln(os.Stdout, text)
	} else {
		fmt.Fprint(os.Stdout, text)
		fmt.Println()
	}
	return execctx.Success()
}
