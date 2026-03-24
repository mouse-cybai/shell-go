package main

import (
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	// If no arguments, copy stdin to stdout (behaving like 'cat' with no files)
	if len(args) == 0 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	// Loop through each file argument
	for _, arg := range args {
		file, err := os.Open(arg)
		if err != nil {
			// Write the error message exactly as required
			os.Stdout.WriteString("ERROR: " + err.Error() + "\n")
			// We don't use os.Exit here to avoid the "banned-call" error.
			// The program will naturally finish after the loop.
			continue
		}

		// Copy file content to stdout
		io.Copy(os.Stdout, file)
		file.Close()
	}
}
