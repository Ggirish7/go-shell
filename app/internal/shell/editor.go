package shell

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/internal/completion"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

type LineEditor struct {
	buffer    []rune
	cursorPos int
	renderer  *ShellRenderer
}

func NewLineEditor(renderer *ShellRenderer) *LineEditor {
	return &LineEditor{
		buffer:    []rune{},
		cursorPos: 0,
		renderer:  renderer,
	}
}

func (le *LineEditor) HandleKey(b byte) (bool, string) {
	fmt.Printf("[DEBUG] Command Entered handlekey")
	switch b {

	case 3: // Ctrl+C
		fmt.Fprint(le.renderer.out, "^C"+utils.GetNewline())
		le.buffer = le.buffer[:0]
		le.cursorPos = 0

	case 9: // TAB key
		suggestion := completion.Complete(string(le.buffer))
		if len(suggestion) == 1 {
			le.buffer = []rune(suggestion[0] + " ")
			le.cursorPos = len(le.buffer)
			fmt.Println("[DEBUG] Command Entered pressed Tab")
		} else if len(suggestion) > 1 {
			var b strings.Builder
			b.WriteString(utils.GetNewline())
			for _, s := range suggestion {
				fmt.Fprintf(&b, "%s ", s)
			}
			b.WriteString(utils.GetNewline())
			fmt.Fprint(le.renderer.out, b.String())
		}

	case 12: // Ctrl+L
		fmt.Fprint(le.renderer.out, utils.GetClearScreen())
		le.renderer.Redraw(le.buffer, le.cursorPos)

	case 13: // Enter key
		cmd := string(le.buffer)
		fmt.Fprint(le.renderer.out, utils.GetNewline())
		le.buffer = le.buffer[:0]
		le.cursorPos = 0
		return true, cmd

	case 27:
		seq := make([]byte, 4)
		n, err := os.Stdin.Read(seq)
		if err != nil || n < 2 || seq[0] != '[' {
			break
		}
		switch seq[1] {
		case 'D': //Left
			if le.cursorPos > 0 {
				le.cursorPos--
			}
		case 'C': //Right
			if le.cursorPos < len(le.buffer) {
				le.cursorPos++
			}
		case 'A': //Up
		case 'B': //Down
			// case seq[1] == '3' && seq[2] == '~': //Delete
			// case n >= 3 && seq[1] == '3' && seq[2] == '~': //Delete

		}

	case 127: // Backspace
		if le.cursorPos > 0 {
			le.buffer = slices.Delete(le.buffer, le.cursorPos-1, le.cursorPos)
			le.cursorPos--
		}

	default:
		r, _ := utils.DecodeRune(b, os.Stdin)
		le.buffer = append(le.buffer, 0)
		copy(le.buffer[le.cursorPos+1:], le.buffer[le.cursorPos:])
		le.buffer[le.cursorPos] = r
		le.cursorPos++

	}

	le.renderer.Redraw(le.buffer, le.cursorPos)
	return false, ""
}
