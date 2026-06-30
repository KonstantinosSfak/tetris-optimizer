package solver

import (
	"testing"
	"tetris-optimizer/internal/parser"
)

func TestSolveOneSquarePiece(t *testing.T) {
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
		},
	}
	board, err := Solve([]parser.Piece{piece})
	if err != nil {
		t.Fatalf("couldn't solve square piece")
	}
	if board.Size != 2 {
		t.Fatalf("board.Size = %d, want 2", board.Size)
	}
	if board.Cells[0][0] != 'A' {
		t.Fatalf("board.Cells[0][0] = %q, want %q", board.Cells[0][0], 'A')
	}
	if board.Cells[0][1] != 'A' {
		t.Fatalf("board.Cells[0][1] = %q, want %q", board.Cells[0][1], 'A')
	}
	if board.Cells[1][0] != 'A' {
		t.Fatalf("board.Cells[1][0] = %q, want %q", board.Cells[1][0], 'A')
	}
	if board.Cells[1][1] != 'A' {
		t.Fatalf("board.Cells[1][1] = %q, want %q", board.Cells[1][1], 'A')
	}
}

func TestSolveGrowsPastMinimumAreaWhenNeeded(t *testing.T) {
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
		},
	}
	pieces := []parser.Piece{piece, piece}
	board, err := Solve(pieces)
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}
	if board.Size != 4 {
		t.Fatalf("board.Size = %d, want 4", board.Size)
	}
}

func TestSolveGrowsUntilPieceFits(t *testing.T) {
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 0, Y: 1},
			{X: 0, Y: 2},
			{X: 0, Y: 3},
		},
	}
	board, err := Solve([]parser.Piece{piece})
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}
	if board.Size != 4 {
		t.Fatalf("board.Size = %d, want 4", board.Size)
	}
	if board.Cells[0][0] != 'A' {
		t.Fatalf("board.Cells[0][0] = %q, want %q", board.Cells[0][0], 'A')
	}
	if board.Cells[1][0] != 'A' {
		t.Fatalf("board.Cells[1][0] = %q, want %q", board.Cells[1][0], 'A')
	}
	if board.Cells[2][0] != 'A' {
		t.Fatalf("board.Cells[2][0] = %q, want %q", board.Cells[2][0], 'A')
	}
	if board.Cells[3][0] != 'A' {
		t.Fatalf("board.Cells[3][0] = %q, want %q", board.Cells[3][0], 'A')
	}

}

func TestSolvePlacesTwoVerticalPieces(t *testing.T) {
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 0, Y: 1},
			{X: 0, Y: 2},
			{X: 0, Y: 3},
		},
	}
	pieces := []parser.Piece{piece, piece}
	board, err := Solve(pieces)
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}
	if board.Size != 4 {
		t.Fatalf("board.Size = %d, want 4", board.Size)
	}
	if board.Cells[0][0] != 'A' || board.Cells[1][0] != 'A' || board.Cells[2][0] != 'A' || board.Cells[3][0] != 'A' {
		t.Fatalf("expected first column to contain A")
	}
	if board.Cells[0][1] != 'B' || board.Cells[1][1] != 'B' || board.Cells[2][1] != 'B' || board.Cells[3][1] != 'B' {
		t.Fatalf("expected second column to contain B")
	}
}
