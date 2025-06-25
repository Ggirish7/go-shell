package builtins

import "os"

func Pwd(args []string) {
	currentDir, err := os.Getwd()
	if err != nil {
		os.Stderr.WriteString("Error getting current directory: " + err.Error() + "\n")
		return
	}
	println(currentDir)
}
