package shell

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/executor"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
	"golang.org/x/term"
)

func Run() int {
	fmt.Fprintf(os.Stdout, "Initialized Successfully\r\n")
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	fmt.Fprintf(os.Stdout, "Started Successfully\r\n")
	if err != nil {
		return 1
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	renderer := NewShellRenderer(utils.GetDefaultPrompt())
	editor := NewLineEditor(renderer)
	renderer.Redraw([]rune{}, 0)

	for {
		buf := make([]byte, 1)
		if _, err := os.Stdin.Read(buf); err != nil {
			return 1
		}

		done, command := editor.HandleKey(buf[0])
		if done {
			result := executor.HandleCommand(command)
			if result.Exit {
				return result.Code
			}
			renderer.Redraw([]rune{}, 0)
			renderer.Redraw([]rune{}, 0)

		}
	}
}
