package parser

import (
	"os"
)

func ExtractRedirector(input []string) ([]string, *os.File, *os.File) {

	var stdoutFile, stderrFile *os.File
	args := make([]string, 0, len(input))
	skip := false

	for idx, arg := range input {

		if skip {
			skip = false
			continue
		}

		switch {

		case arg == ">" || arg == "1>" && idx+1 < len(input):
			if outputFile, err := os.Create(input[idx+1]); err == nil {
				stdoutFile = outputFile
				skip = true
			}

		case arg == ">>" || arg == "1>>" && idx+1 < len(input):
			if outputFile, err := os.OpenFile(input[idx+1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				stdoutFile = outputFile
				skip = true
			}

		case arg == "2>" && idx+1 < len(input):
			if errorFile, err := os.Create(input[idx+1]); err == nil {
				stderrFile = errorFile
				skip = true
			}

		case arg == "2>>" && idx+1 < len(input):
			if errorFile, err := os.OpenFile(input[idx+1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				stderrFile = errorFile
				skip = true
			}

		default:
			args = append(args, arg)

		}
	}
	return args, stdoutFile, stderrFile
}
