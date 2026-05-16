package shell

import (
	"fmt"
	"os"
	"strings"
)

type ShellRenderer struct {
	Prompt string
	out    *os.File
}

func NewShellRenderer(prompt string) *ShellRenderer {
	return &ShellRenderer{
		Prompt: prompt,
		out:    os.Stdout,
	}
}

func (s *ShellRenderer) Redraw(buffer []rune, cursorPos int) {
	var b strings.Builder

	b.WriteString("\r\x1b[2K")
	b.WriteString(s.Prompt)
	b.WriteString(string(buffer))

	back := len(buffer) - cursorPos
	if back > 0 {
		fmt.Fprintf(&b, "\x1b[%dD", back)
	}

	s.out.WriteString(b.String())
}

func (s *ShellRenderer) RedrawFresh(buffer []rune, cursorPos int) {
	s.out.WriteString("\r\n")
	s.Redraw(buffer, cursorPos)
}
