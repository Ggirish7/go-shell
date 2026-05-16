package parser

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
)

type RedirectContext struct {
	*execctx.ExecContext
	openFiles []*os.File
}

func (rc *RedirectContext) Close() {
	for _, f := range rc.openFiles {
		f.Close()
	}
}

func ExtractRedirector(input []string, base *execctx.ExecContext) ([]string, *RedirectContext) {
	rc := &RedirectContext{
		ExecContext: &execctx.ExecContext{
			Stdin:  base.Stdin,
			Stdout: base.Stdout,
			Stderr: base.Stderr,
		},
	}

	args := make([]string, 0, len(input))
	skip := false

	for idx, arg := range input {
		if skip {
			skip = false
			continue
		}

		if idx+1 >= len(input) {
			args = append(args, arg)
			continue
		}

		next := input[idx+1]

		switch arg {
		case ">", "1>":
			if f, err := os.Create(next); err == nil {
				rc.Stdout = f
				rc.openFiles = append(rc.openFiles, f)
				skip = true
			}

		case ">>", "1>>":
			if f, err := os.OpenFile(next, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				rc.Stdout = f
				rc.openFiles = append(rc.openFiles, f)
				skip = true
			}

		case "2>":
			if f, err := os.Create(next); err == nil {
				rc.Stderr = f
				rc.openFiles = append(rc.openFiles, f)
				skip = true
			}

		case "2>>":
			if f, err := os.OpenFile(next, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				rc.Stderr = f
				rc.openFiles = append(rc.openFiles, f)
				skip = true
			}

		default:
			args = append(args, arg)
		}
	}

	return args, rc
}
