package solver

import (
	"errors"
	"tetris-optimizer/internal/parser"
)

// Solve finds the smallest square board that can contain all pieces.
func Solve(pieces []parser.Piece) (Board, error) {
	if len(pieces) < 1 {
		return Board{}, errors.New("empty board")
	}
	// Start at the smallest square that can hold the total occupied area.
	area := len(pieces) * 4
	size := 1

	for size*size < area {
		size++
	}
	for {
		board := NewBoard(size)
		if placePieces(board, pieces, 0) {
			return board, nil
		}
		size++
	}
}

func placePieces(board Board, pieces []parser.Piece, index int) bool {
	if index == len(pieces) {
		return true
	}
	piece := pieces[index]
	label := rune('A' + index)
	// Try every position for this piece, then backtrack if later pieces fail.
	for y := 0; y < board.Size; y++ {
		for x := 0; x < board.Size; x++ {
			if board.CanPlace(piece, x, y) {
				board.Place(piece, x, y, label)
				if placePieces(board, pieces, index+1) {
					return true
				}
				board.Remove(piece, x, y)
			}

		}
	}
	return false
}
