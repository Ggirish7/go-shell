package parser

import "os"

func ExtractRedirector(input []string) ([]string, *os.File) {

	for idx, arg := range input {
		if arg == ">" || arg == "1>" && idx+1 < len(input) {
			if outputFile, err := os.Create(input[idx+1]); err == nil {
				return input[:idx], outputFile
			} else {
				os.Stderr.WriteString("Error creating output file: " + err.Error() + "\n")
				return input, nil
			}
		}
	}
	return input, nil
}
