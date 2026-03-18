package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	var fullText []rune
	for i, arg := range args {
		for _, r := range arg {
			fullText = append(fullText, r)
		}
		if i < len(args)-1 {
			fullText = append(fullText, ' ')
		}
	}

	var vIdx []int
	for i, r := range fullText {
		if isVowel(r) {
			vIdx = append(vIdx, i)
		}
	}

	for i, j := 0, len(vIdx)-1; i < j; i, j = i+1, j-1 {
		idx1 := vIdx[i]
		idx2 := vIdx[j]
		fullText[idx1], fullText[idx2] = fullText[idx2], fullText[idx1]
	}

	for _, r := range fullText {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
