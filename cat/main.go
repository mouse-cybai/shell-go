package main

import (
	"io"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	errFound := false
	for _, arg := range args {
		file, err := os.Open(arg)
		if err != nil {
			os.Stdout.WriteString("ERROR: " + err.Error() + "\n")
			errFound = true
			continue
		}
		io.Copy(os.Stdout, file)
		file.Close()
	}

	if errFound {
		os.Exit(1)
	}
}
