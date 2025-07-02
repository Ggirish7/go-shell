package main

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/shell"
)

func main() {
	code := shell.Run()
	os.Exit(code)
}
