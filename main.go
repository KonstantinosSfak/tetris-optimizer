package main

import (
	"fmt"
	"os"
	"tetris-optimizer/internal/input"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR")
		return
	}
	_, err := input.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR")
		return
	}
}
