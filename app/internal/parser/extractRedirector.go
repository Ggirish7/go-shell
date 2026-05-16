package parser

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

type RedirectContext struct {
	*execctx.ExecContext
	openFiles []*os.File
	Err       error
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

		if utils.IsRedirectOp(arg) {
			if idx+1 >= len(input) {
				rc.Err = fmt.Errorf("syntax error near unexpected token `newline'")
				return args, rc
			}
			rc.applyRedirect(arg, input[idx+1])
			skip = true
			continue
		}
		args = append(args, arg)
	}

	return args, rc
}

func (rc *RedirectContext) applyRedirect(op, target string) {
	var f *os.File
	var err error

	switch op {
	case ">", "1>":
		fmt.Fprintf(os.Stdout, "[DEBUG] redirect op=%s target=%s\r\n", op, target)
		f, err = os.Create(target)
	case ">>", "1>>":
		fmt.Fprintf(os.Stdout, "[DEBUG] redirect op=%s target=%s\r\n", op, target)
		f, err = os.OpenFile(target, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	case "2>":
		fmt.Fprintf(os.Stdout, "[DEBUG] redirect op=%s target=%s\r\n", op, target)
		f, err = os.Create(target)
	case "2>>":
		fmt.Fprintf(os.Stdout, "[DEBUG] redirect op=%s target=%s\r\n", op, target)
		f, err = os.OpenFile(target, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	}

	if err != nil {
		fmt.Fprintf(os.Stdout, "[DEBUG] redirect failed err=%v\r\n", err)
		rc.Err = fmt.Errorf("%s: No such file or directory", target)
		return
	}

	rc.openFiles = append(rc.openFiles, f)

	switch op {
	case ">", "1>", ">>", "1>>":
		rc.Stdout = f
	case "2>", "2>>":
		rc.Stderr = f
	}

	fmt.Fprintf(os.Stdout, "[DEBUG] redirect success file=%v\r\n", f.Name())

}
