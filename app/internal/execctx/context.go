package execctx

import (
	"io"
	"os"
)

type ExecContext struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

func Default() *ExecContext {
	return &ExecContext{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}
