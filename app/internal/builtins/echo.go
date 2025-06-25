package builtins

import (
	"fmt"
	"os"
	"strings"
)

func Echo(args []string) {
	fmt.Fprintf(os.Stdout, "%s\n", strings.Join(args, " "))
}
