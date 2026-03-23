package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	// creating the 9 rows
	if len(args)  !=  9 {
		fmt.Println("Error")
		return
	}

	// analizeing imput into a 9*9 grid
	var board [9][9]int
	for i, rowStr := range args {
		if len(rowStr)  !=  9 {
			fmt.Println("Error")
			return
		}
		for j, char := range rowStr {
			if char  ==  '.' {
				board[i][j] = 0
			} else if char  >=  '1' && char  <=  '9' {
				board[i][j] = int(char - '0')
			} else {
				fmt.Println("Error")
				return
			}
		}
	}

	// solve and print
	if solve(&board) {
		printBoard(board)
	} else {
		fmt.Println("Error")
	}
}

func isValid(board [9][9]int, row, col, num int) bool {
	for i := 0; i < 9; i++ {
		if board[row][i]  ==  num || board[i][col]  ==  num {
			return false
		}
	}
	startRow, startCol := (row/3)*3, (col/3)*3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j]  ==  num {
				return false
			}
		}
	}
	return true
}

func solve(board *[9][9]int) bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col]  ==  0 {
				for num := 1; num  <=  9; num++ {
					if isValid(*board, row, col, num) {
						board[row][col] = num
						if solve(board) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func printBoard(board [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Print(board[i][j])
			if j < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
