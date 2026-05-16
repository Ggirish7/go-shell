package builtins

import (
	"sync"

	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
)

var (
	builtinsMap map[string]func(*execctx.ExecContext, []string) execctx.Result
	once        sync.Once
)

func getBuiltins() map[string]func(*execctx.ExecContext, []string) execctx.Result {
	once.Do(func() {
		builtinsMap = map[string]func(*execctx.ExecContext, []string) execctx.Result{
			config.CmdExit: Exit,
			config.CmdEcho: Echo,
			config.CmdType: Type,
			config.CmdPwd:  Pwd,
			config.CmdCd:   Cd,
		}
	})
	return builtinsMap
}

func IsBuiltin(cmd string) bool {
	_, exists := getBuiltins()[cmd]
	return exists
}

func Execute(ctx *execctx.ExecContext, cmd string, args []string) execctx.Result {
	if fn, ok := getBuiltins()[cmd]; ok {
		return fn(ctx, args)
	}
	return execctx.Failure(1)
}
