package shell

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/executor"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
	"golang.org/x/term"
)

func Run() int {
	// oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	// if err != nil {
	// 	return 1
	// }
	// defer term.Restore(int(os.Stdin.Fd()), oldState)

	var oldState *term.State

	interactive := term.IsTerminal(int(os.Stdin.Fd())) &&
		term.IsTerminal(int(os.Stdout.Fd()))

	if interactive {
		state, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			return 1
		}
		oldState = state
		defer term.Restore(int(os.Stdin.Fd()), oldState)
	}

	renderer := NewShellRenderer(utils.GetDefaultPrompt())
	editor := NewLineEditor(renderer)

	if interactive {
		renderer.Redraw([]rune{}, 0)
	}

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
			if interactive {
				renderer.Redraw([]rune{}, 0)
			}
		}
	}
}
