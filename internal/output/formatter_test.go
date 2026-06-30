package output

import (
	"testing"
	"tetris-optimizer/internal/solver"
)

func TestFormatBoardReturnsRowsWithFinalNewline(t *testing.T) {
	board := solver.NewBoard(2)
	board.Cells[0][0] = 'A'
	board.Cells[0][1] = 'A'
	board.Cells[1][0] = 'A'
	board.Cells[1][1] = 'A'
	got := FormatBoard(board)
	want := "AA\nAA\n"
	if got != want {
		t.Fatalf("FormatBoard() = %q, want %q", got, want)
	}
}

func TestFormatBoardPreservesDotsAndLabels(t *testing.T) {
	board := solver.NewBoard(3)
	board.Cells[0][0] = 'A'
	board.Cells[0][1] = 'B'
	board.Cells[1][0] = 'C'

	got := FormatBoard(board)
	want := "AB.\nC..\n...\n"
	if got != want {
		t.Fatalf("FormatBoard() = %q, want %q", got, want)
	}
}
