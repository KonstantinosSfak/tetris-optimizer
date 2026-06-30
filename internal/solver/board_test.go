package solver

import (
	"testing"
	"tetris-optimizer/internal/parser"
)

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

func TestCanPlaceRejectsPieceOutsideBoard(t *testing.T) {
	board := NewBoard(3)
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 0, Y: 1},
			{X: 0, Y: 2},
			{X: 0, Y: 3},
		},
	}
	canPlace := board.CanPlace(piece, 0, 0)
	if canPlace {
		t.Fatalf("expected piece outside board to be rejected")
	}
}

func TestCanPlaceAcceptsPieceInsideEmptyBoard(t *testing.T) {
	board := NewBoard(2)
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
		},
	}
	canPlace := board.CanPlace(piece, 0, 0)
	if !canPlace {
		t.Fatalf("expected piece inside empty board to be accepted")
	}
}

func TestRejectsPieceWhileOccupied(t *testing.T) {
	board := NewBoard(2)
	board.Cells[0][0] = 'A'
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
		},
	}
	canPlace := board.CanPlace(piece, 0, 0)
	if canPlace {
		t.Fatalf("expected overlapping piece to be rejected")
	}
}

func TestPlaceWritesPieceCells(t *testing.T) {
	board := NewBoard(2)
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
		},
	}
	board.Place(piece, 0, 0, 'A')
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

func TestRemoveClearsPieceCells(t *testing.T) {
	board := NewBoard(2)
	piece := parser.Piece{
		Cells: []parser.Point{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
		},
	}
	board.Place(piece, 0, 0, 'A')
	board.Remove(piece, 0, 0)
	if board.Cells[0][0] != '.' {
		t.Fatalf("board.Cells[0][0] = %q, want %q", board.Cells[0][0], '.')
	}
	if board.Cells[0][1] != '.' {
		t.Fatalf("board.Cells[0][1] = %q, want %q", board.Cells[0][1], '.')
	}
	if board.Cells[1][0] != '.' {
		t.Fatalf("board.Cells[1][0] = %q, want %q", board.Cells[1][0], '.')
	}
	if board.Cells[1][1] != '.' {
		t.Fatalf("board.Cells[1][1] = %q, want %q", board.Cells[1][1], '.')
	}
}
