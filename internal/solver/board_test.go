package solver

import "testing"

func TestNewBoardCreatesEmptySquare(t *testing.T) {
	board := NewBoard(3)

	if board.Size != 3 {
		t.Fatalf("board.Size = %d, want 3", board.Size)
	}
	if len(board.Cells) != 3 {
		t.Fatalf("len(board.Cells) = %d, want 3", len(board.Cells))
	}
	for y, row := range board.Cells {
		if len(row) != 3 {
			t.Fatalf("len(board.Cells[%d]) = %d, want 3", y, len(row))
		}
		for x, cell := range row {
			if cell != '.' {
				t.Fatalf("board.Cells[%d][%d] = %q, want %q", y, x, cell, '.')
			}
		}
	}
}
