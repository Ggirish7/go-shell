package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var keywords = map[string]string{
	"EXIT": "exit 0",
	"ECHO": "echo",
	"CD":   "cd",
	"LS":   "ls",
	"PWD":  "pwd",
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

		switch {
		case command == keywords["EXIT"]:
			os.Exit(0)
		case strings.HasPrefix(command, keywords["ECHO"]):
			fmt.Fprintf(os.Stderr, "%s\n", command[5:])
		default:
			fmt.Fprintf(os.Stdout, "%v: command not found\n", command)
		}
	}
}
