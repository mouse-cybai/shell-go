package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// Step 2: Handle missing arguments
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	}

	// Step 3: Loop through all files
	for _, fileName := range os.Args[1:] {
		// Step 4: Open the file
		file, err := os.Open(fileName)
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			continue
		}

		// Step 4 cont.: Read the file content
		data, err := io.ReadAll(file)
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			file.Close()
			continue
		}

		// Step 5: Print to output
		fmt.Print(string(data))
		file.Close()
	}
}
