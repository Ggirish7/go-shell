package shell

import (
	"fmt"
	"os"
	"slices"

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
	switch b {

	case 3: // Ctrl+C
		fmt.Fprint(os.Stdout, "^C")
		utils.PrintNewline()
		le.buffer = le.buffer[:0]
		le.cursorPos = 0

	case 9: // TAB key
		suggestion := utils.Complete(string(le.buffer))
		if len(suggestion) == 1 {
			le.buffer = []rune(suggestion[0])
			le.cursorPos = len(le.buffer)
		} else if len(suggestion) > 1 {
			utils.PrintNewline()
			for _, s := range suggestion {
				fmt.Fprintf(os.Stdout, "%v ", s)
			}
			utils.PrintNewline()
		}

	case 13: // Enter key
		cmd := string(le.buffer)
		utils.PrintNewline()
		le.buffer = []rune{}
		le.cursorPos = 0
		return true, cmd

	case 27:
		seq := make([]byte, 2)
		os.Stdin.Read(seq)
		if seq[0] == '[' {
			switch seq[1] {
			case 'D': //Left
				if le.cursorPos > 0 {
					le.cursorPos--
				}
			case 'C': //Right
				if le.cursorPos < len(le.buffer) {
					le.cursorPos++
				}
			}
		}

	case 127: // Backspace
		if le.cursorPos > 0 {
			le.buffer = slices.Delete(le.buffer, le.cursorPos-1, le.cursorPos)
			le.cursorPos--
		}

	default:
		le.buffer = append(le.buffer, 0)                           // grow the slice by one
		copy(le.buffer[le.cursorPos+1:], le.buffer[le.cursorPos:]) // shift contents right
		le.buffer[le.cursorPos] = rune(b)                          // insert the rune
		le.cursorPos++

	}

	le.renderer.Redraw(le.buffer, le.cursorPos)
	return false, ""
}
