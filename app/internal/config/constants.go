package config

const (
	DefaultPrompt = "$ " // DefaultPrompt is the default shell prompt.
	CmdExit       = "exit"
	CmdEcho       = "echo"
	CmdType       = "type"
	CmdPwd        = "pwd"
	CmdCd         = "cd"
)

var ExitShell = make(chan int, 1)
