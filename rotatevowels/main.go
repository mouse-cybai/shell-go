package main

import (
	"os"

	"github.com/01-edu/z01"
)

// isVowel checks for standard vowels, excluding 'y' as per instructions.
func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]

	// If the number of arguments is less than 1, display a new line.
	if len(args) < 1 {
		z01.PrintRune('\n')
		return
	}

	// 1. Combine all arguments into a single rune slice with spaces between them.
	var fullText []rune
	for i, arg := range args {
		for _, r := range arg {
			fullText = append(fullText, r)
		}
		if i < len(args)-1 {
			fullText = append(fullText, ' ')
		}
	}

	// 2. Identify the indices of all vowels in the combined text.
	var vIdx []int
	for i, r := range fullText {
		if isVowel(r) {
			vIdx = append(vIdx, i)
		}
	}

	// 3. "Mirror" the vowels by swapping them using the indices found.
	// This uses a two-pointer approach on the vIdx slice.
	for i, j := 0, len(vIdx)-1; i < j; i, j = i+1, j-1 {
		idx1 := vIdx[i]
		idx2 := vIdx[j]
		fullText[idx1], fullText[idx2] = fullText[idx2], fullText[idx1]
	}

	// 4. Print the final result and a single trailing newline.
	for _, r := range fullText {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
