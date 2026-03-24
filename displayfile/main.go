package main

import (
	"fmt"
	"os"
)

func main() {
	// Check if any argument was passed
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	}

	// Read the file provided as the first argument
	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		// If the file doesn't exist, this prints the error
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Print the content
	fmt.Print(string(content))
}
