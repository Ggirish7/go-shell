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
	fmt.Printf("Received Command: %s\n", raw)
	fmt.Printf("Tokenized Arguments: %v\n", argv)
	if len(argv) == 0 {
		return execctx.Success()
	}

	fmt.Fprintf(os.Stdout, "Started Successfully\r\n")
	fmt.Println("Enter Key Pressed !")
	argv, ctx := parser.ExtractRedirector(argv, execctx.Default())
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
