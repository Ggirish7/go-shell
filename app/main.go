package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

var BUILTINS = []string{"exit", "echo", "type"}

func main() {

	for {
		fmt.Fprint(os.Stdout, "$ ")

		raw, err := bufio.NewReader(os.Stdin).ReadString('\n')

		if err != nil {
			fmt.Fprintf(os.Stderr, "%v: Error reading input\n", err)
			os.Exit(1)
		}

		argv := strings.Fields(raw)
		if len(argv) == 0 {
			continue // Skip empty input
		}
		command := argv[0]

		switch command {
		case "exit":
			ExitCommand(argv)

		case "echo":
			EchoCommand(argv)

		case "type":
			TypeCommand(argv)

		default:
			DefaultCase(command, argv)
		}
	}
}

func ExitCommand(argv []string) {
	code := 0
	if len(argv) > 1 {
		argCode, err := strconv.Atoi(argv[1])
		if err == nil {
			code = argCode
		}
	}
	os.Exit(code)
}

func EchoCommand(argv []string) {
	fmt.Fprintf(os.Stdout, "%s\n", strings.Join(argv[1:], " "))
}

func TypeCommand(argv []string) {
	value := argv[1]

	if slices.Contains(BUILTINS, value) {
		fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", value)
		return
	}

	if path, ok := isBinPath(value); ok {
		fmt.Fprintf(os.Stdout, "%s is %s\n", value, path)
		return
	}

	fmt.Fprintf(os.Stdout, "%v: not found\n", value)
}

func isBinPath(value string) (string, bool) {
	rawPath := os.Getenv("PATH")
	paths := strings.Split(rawPath, string(os.PathListSeparator))

	for _, path := range paths {
		fullPath := filepath.Join(path, value)
		if _, err := os.Stat(fullPath); err == nil {
			// File exists and is accessible
			if unix.Access(fullPath, unix.X_OK) == nil {
				return fullPath, true
			}
		}
	}
	return "", false
}

func DefaultCase(command string, argv []string) {
	if path, ok := isBinPath(command); ok {
		cmd := exec.Command(path, argv[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "%v: execution failed: %v\n", command, err)
		}
	} else {
		fmt.Fprintf(os.Stdout, "%v: command not found\n", command)
	}
}
