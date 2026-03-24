package main

import (
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	// If no arguments, copy stdin to stdout
	if len(args) == 0 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			os.Exit(1)
		}
		return
	}

	exitCode := 0
	// Loop through each file argument
	for _, arg := range args {
		file, err := os.Open(arg)
		if err != nil {
			// Print error to stderr and set exit status to 1
			os.Stderr.WriteString("ERROR: " + err.Error() + "\n")
			exitCode = 1
			continue
		}

		// Copy file content to stdout
		_, err = io.Copy(os.Stdout, file)
		if err != nil {
			os.Stderr.WriteString("ERROR: " + err.Error() + "\n")
			exitCode = 1
		}
		file.Close()
	}

	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
