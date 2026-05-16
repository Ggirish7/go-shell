package builtins

import (
	"sort"
	"sync"

	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
	"github.com/codecrafters-io/shell-starter-go/app/internal/execctx"
)

var (
	builtinsMap     map[string]func(*execctx.ExecContext, []string) execctx.Result
	builtinCommands []string
	once            sync.Once
)

func initBuiltins() {
	builtinsMap = map[string]func(*execctx.ExecContext, []string) execctx.Result{
		config.CmdExit: Exit,
		config.CmdEcho: Echo,
		config.CmdType: Type,
		config.CmdPwd:  Pwd,
		config.CmdCd:   Cd,
	}

	builtinCommands = make([]string, 0, len(builtinsMap))
	for cmd := range builtinsMap {
		builtinCommands = append(builtinCommands, cmd)
	}

	sort.Strings(builtinCommands)
}

func getBuiltins() map[string]func(*execctx.ExecContext, []string) execctx.Result {
	once.Do(initBuiltins)
	return builtinsMap
}

func GetBuiltinCommands() []string {
	getBuiltins()
	return builtinCommands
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
