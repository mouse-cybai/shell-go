package main

import (
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	// Handle stdin if no args
	if len(args) == 0 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	errFound := false
	for _, arg := range args {
		file, err := os.Open(arg)
		if err != nil {
			// Write the error message exactly
			os.Stdout.WriteString("ERROR: " + err.Error() + "\n")
			errFound = true
			continue
		}
		io.Copy(os.Stdout, file)
		file.Close()
	}

	// If any file failed, we must exit with 1
	if errFound {
		os.Exit(1) 
	}
}
