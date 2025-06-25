package builtins

import (
	"fmt"
	"os"
)

func Cd(args []string) {
	if len(args) == 0 {
		return
	}

	path := args[0]

	if path == "~" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "cd: %s: %v\n", path, err)
			return
		}
		path = homeDir
	}

	if err := os.Chdir(path); err != nil {
		fmt.Fprintf(os.Stderr, "cd: %s: No such file or directory\n", path)
		return
	}
}
