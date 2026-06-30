package main

import (
	"fmt"
	"os"
	"tetris-optimizer/internal/input"
	"tetris-optimizer/internal/output"
	"tetris-optimizer/internal/parser"
	"tetris-optimizer/internal/solver"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR")
		return
	}
	content, err := input.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR")
		return
	}
	pieces, err := parser.ParsePieces(content)
	if err != nil {
		fmt.Println("ERROR")
		return
	}
	board, err := solver.Solve(pieces)
	if err != nil {
		fmt.Println("ERROR")
		return
	}
	result := output.FormatBoard(board)
	fmt.Print(result)
}
