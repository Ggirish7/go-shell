package utils

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func IsBinPath(value string) (string, bool) {
	rawPath := os.Getenv("PATH")
	paths := strings.SplitSeq(rawPath, string(os.PathListSeparator))

	for path := range paths {
		fullPath := filepath.Join(path, value)
		if _, err := os.Stat(fullPath); err == nil {
			// File exists and is accessible
			if unix.Access(fullPath, unix.X_OK) == nil {
				return fullPath, true
			}
		}
	}
	return "", false
}
