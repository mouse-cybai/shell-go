package main

import (
	"io"
	"os"
)

func main() {
	// 1. Safety Check: Did the user actually provide a filename?
	if len(os.Args) < 2 {
		return // Stop if no file was named
	}

	// 2. Open the file and check for errors (like if the file doesn't exist)
	file, err := os.Open(os.Args[1])
	if err != nil {
		return // Stop if we can't open it
	}
    
	// 3. Clean up: Tell the computer to close the file when we are done
	defer file.Close()

	// 4. The "Bridge": Copy the file content to the screen
	io.Copy(os.Stdout, file)
}
