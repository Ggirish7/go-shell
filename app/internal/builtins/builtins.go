package builtins

import (
	"sync"

	"github.com/codecrafters-io/shell-starter-go/app/internal/config"
)

var (
	builtinsMap map[string]func([]string)
	once        sync.Once
)

func getBuiltins() map[string]func([]string) {
	once.Do(func() {
		builtinsMap = map[string]func([]string){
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

func Execute(cmd string, args []string) {
	if fn, ok := getBuiltins()[cmd]; ok {
		fn(args)
	}
}
