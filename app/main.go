package main

import (
	"bufio"
	"fmt"
	"os"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Fprint

func main() {

	for {
		fmt.Fprint(os.Stdout, "$ ")

		// Wait for user input
		raw, err := bufio.NewReader(os.Stdin).ReadString('\n')
		command := raw[:len(raw)-1]

		if err != nil {
			fmt.Fprintf(os.Stderr, "%v: Error reading input\n", err)
		}

		if command == "exit 0" {
			return
		}

		fmt.Fprintf(os.Stdout, "%v: command not found\n", command)
	}
}
