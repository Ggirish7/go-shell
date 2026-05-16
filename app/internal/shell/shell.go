package shell

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/executor"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
	"golang.org/x/term"
)

func Run() int {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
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
		fmt.Printf("Read byte: %v, done: %v, command: %s\n", buf[0], done, command)
		if done {
			result := executor.HandleCommand(command)
			if result.Exit {
				return result.Code
			}
			renderer.Redraw([]rune{}, 0)
		}
	}
}
