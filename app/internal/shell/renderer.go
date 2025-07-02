package shell

import (
	"fmt"
)

type ShellRenderer struct {
	Prompt string
}

func (s *ShellRenderer) Redraw(buffer []rune, cursorPos int) {
	fmt.Print("\r\x1b[2K")
	fmt.Print(s.Prompt)
	fmt.Print(string(buffer))
	back := len(buffer) - cursorPos
	if back > 0 {
		fmt.Printf("\x1b[%dD", back)
	}
}
