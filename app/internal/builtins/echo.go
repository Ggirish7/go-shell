package builtins

import (
	"fmt"
	"os"
	"strings"
)

func Echo(args []string) {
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
}
