package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var BUILTINS = map[string]bool{
	"exit 0": true,
	"exit":   true,
	"echo":   true,
	"cd":     true,
	"ls":     true,
	"pwd":    true,
	"type":   true,
}

func main() {

	for {
		fmt.Fprint(os.Stdout, "$ ")

		// Wait for user input
		raw, err := bufio.NewReader(os.Stdin).ReadString('\n')
		command := strings.TrimSpace(raw[:len(raw)-1])

		if err != nil {
			fmt.Fprintf(os.Stderr, "%v: Error reading input\n", err)
		}

		// command := "type echovgbhjn"

		switch {
		case BUILTINS[command]:
			os.Exit(0)

		case strings.HasPrefix(command, "echo"):
			fmt.Fprintf(os.Stderr, "%s\n", command[5:])

		case strings.HasPrefix(command, "type"):
			arg := strings.TrimSpace(command[len("type"):])
			found := false

			for key := range BUILTINS {
				if key == arg {
					fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", key)
					found = true
					break
				}
			}
			if !found {
				fmt.Fprintf(os.Stdout, "%v: command not found\n", arg)
			}

		default:
			fmt.Fprintf(os.Stdout, "%v: command not found\n", command)
		}
	}
}
