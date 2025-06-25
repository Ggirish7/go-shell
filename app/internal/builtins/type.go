package builtins

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

func Type(args []string) {
	value := args[0]

	if IsBuiltin(value) {
		fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", value)
		return
	}

	if path, ok := utils.IsBinPath(value); ok {
		fmt.Fprintf(os.Stdout, "%s is %s\n", value, path)
		return
	}

	fmt.Fprintf(os.Stdout, "%v: not found\n", value)
}
