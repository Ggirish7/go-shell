package executor

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/builtins"
	"github.com/codecrafters-io/shell-starter-go/app/internal/parser"
)

func HandleCommand(raw string) {
	argv := parser.Tokenize(raw)
	if len(argv) == 0 {
		return // Skip empty input
	}

	argv, outputFile, errorFile := parser.ExtractRedirector(argv)

	originalStdout := os.Stdout
	originalStderr := os.Stderr

	if outputFile != nil {
		os.Stdout = outputFile
	}

	if errorFile != nil {
		os.Stderr = errorFile
	}

	command := argv[0]
	args := argv[1:]

	if builtins.IsBuiltin(command) {
		builtins.Execute(command, args)
	} else {
		Executor(command, args)
	}

	if outputFile != nil {
		outputFile.Close()
		os.Stdout = originalStdout
	}

	if errorFile != nil {
		errorFile.Close()
		os.Stderr = originalStderr
	}

}
