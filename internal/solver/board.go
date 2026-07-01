// Package solver places validated tetrominoes into the smallest square.
package solver

import (
	"tetris-optimizer/internal/parser"
)

// Board stores the current square grid used by the solver.
type Board struct {
	Size  int
	Cells [][]rune
}

// NewBoard creates an empty square board filled with dots.
func NewBoard(size int) Board {
	cells := make([][]rune, size)
	for y := 0; y < size; y++ {
		cells[y] = make([]rune, size)
		for x := 0; x < size; x++ {
			cells[y][x] = '.'
		}

	}
	return Board{
		Size:  size,
		Cells: cells,
	}
}

// CanPlace reports whether piece fits at the given board offset.
func (b Board) CanPlace(piece parser.Piece, offsetX, offsetY int) bool {

	for _, cell := range piece.Cells {
		boardX := offsetX + cell.X
		boardY := offsetY + cell.Y
		if boardX < 0 {
			return false
		}
		if boardY < 0 {
			return false
		}
		if boardX >= b.Size {
			return false
		}
		if boardY >= b.Size {
			return false
		}
		if b.Cells[boardY][boardX] != '.' {
			return false
		}
	}
	return true
}

// Place writes the piece label into every occupied board cell.
func (b Board) Place(piece parser.Piece, offsetX, offsetY int, label rune) {
	for _, cell := range piece.Cells {
		boardX := offsetX + cell.X
		boardY := offsetY + cell.Y

		b.Cells[boardY][boardX] = label

	}
}

// Remove clears a previously placed piece from the board.
func (b Board) Remove(piece parser.Piece, offsetX, offsetY int) {
	for _, cell := range piece.Cells {
		boardX := offsetX + cell.X
		boardY := offsetY + cell.Y

		b.Cells[boardY][boardX] = '.'

	}
}
