package shell

import (
	"bufio"
	"fmt"
	"os"
	"syscall"

	"github.com/codecrafters-io/shell-starter-go/app/internal/builtins"
	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
	"github.com/codecrafters-io/shell-starter-go/app/internal/executor"
	"github.com/codecrafters-io/shell-starter-go/app/internal/parser"
)

func Run() {
	// This function is a placeholder for the shell's main execution loop. (REPL)
	for {
		fmt.Fprintf(os.Stdout, "%s", config.DefaultPrompt)

		raw, err := bufio.NewReader(os.Stdin).ReadString('\n')

		if err != nil {
			fmt.Fprintf(os.Stderr, "%v: Error reading input\n", err)
			continue
		}

		argv := parser.Tokenize(raw)
		if len(argv) == 0 {
			continue // Skip empty input
		}

		argv, outputFile := parser.ExtractRedirector(argv)
		if outputFile != nil {
			os.Stdout = outputFile
		}

		command := argv[0]
		args := argv[1:]

		if builtins.IsBuiltin(command) {
			builtins.Execute(command, args)
		} else {
			executor.Executor(command, args)
		}

		if outputFile != nil {
			outputFile.Close()
			os.Stdout = os.NewFile(uintptr(syscall.Stdout), "/dev/stdout")
		}

	}
}
