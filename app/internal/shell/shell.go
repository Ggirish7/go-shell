package shell

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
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

	renderer := &ShellRenderer{Prompt: utils.GetDefaultPrompt()}
	editor := NewLineEditor(renderer)

	renderer.Redraw([]rune{}, 0)

	for {
		select {
		case code := <-config.ExitShell:
			return code
		default:
		}

		buf := make([]byte, 1)
		if _, err := os.Stdin.Read(buf); err != nil {
			return 1
		}

		done, command := editor.HandleKey(buf[0])
		if done {
			executor.HandleCommand(command)

			select {
			case code := <-config.ExitShell:
				return code
			default:
				renderer.Redraw([]rune{}, 0)
			}
		}
	}
}
