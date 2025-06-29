package executor

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

func Executor(command string, args []string) {
	if _, ok := utils.IsBinPath(command); ok {
		cmd := exec.Command(command, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		cmd.Run()
	} else {
		fmt.Fprintf(os.Stdout, "%v: command not found\n", command)
	}
}
