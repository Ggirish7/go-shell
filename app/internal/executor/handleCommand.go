package executor

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/builtins"
	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
	"github.com/codecrafters-io/shell-starter-go/app/internal/parser"
)

func HandleCommand(raw string) execctx.Result {
	argv := parser.Tokenize(raw)
	if len(argv) == 0 {
		return execctx.Success()
	}

	argv, ctx := parser.ExtractRedirector(argv, execctx.Default())
	fmt.Fprintf(os.Stdout, "Started Successfully\r\n")
	fmt.Println("Enter Key Pressed !")
	defer ctx.Close()

	if ctx.Err != nil {
		fmt.Fprintf(ctx.Stderr, "shell: %s\n", ctx.Err.Error())
		return execctx.Failure(1)
	}

	command, args := argv[0], argv[1:]

	if builtins.IsBuiltin(command) {
		return builtins.Execute(ctx.ExecContext, command, args)
	}
	return Executor(ctx.ExecContext, command, args)

}
