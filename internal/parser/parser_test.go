package parser

import (
	"testing"
)

func TestParseValidVerticalPiece(t *testing.T) {
	raw := `#...
#...
#...
#...`
	pieces, err := ParsePieces(raw)
	if err != nil {
		t.Fatalf("ParsePieces returned error: %v", err)
	}
	if len(pieces) != 1 {
		t.Fatalf("len(pieces) = %d, want 1", len(pieces))
	}
	if len(pieces[0].Cells) != 4 {
		t.Fatalf("len(pieces[0].Cells) =%d, want 4", len(pieces[0].Cells))
	}
}

func TestParseInvalidCharacter(t *testing.T) {
	raw := `#...
#...
#...
x...`

	_, err := ParsePieces(raw)
	if err == nil {
		t.Fatalf("ParsePieces error = nil, want non-nil")
	}
}

func TestParseInvalidRowLength(t *testing.T) {
	raw := `#...
#...
#...
#..`
	_, err := ParsePieces(raw)
	if err == nil {
		t.Fatalf("ParsePieces error = nil, want non-nil")
	}
}

func TestParseFewerThanFourRows(t *testing.T) {
	raw := `#...
#...
#...`

	_, err := ParsePieces(raw)
	if err == nil {
		t.Fatalf("ParsePieces error = nil, want non-nil")
	}
}

func TestParseFewerThanFourHashes(t *testing.T) {
	raw := `#...
#...
#...
....`

	_, err := ParsePieces(raw)
	if err == nil {
		t.Fatal("ParsePieces error = nil, want non-nil")
	}
}
func TestParseDisconnectedShape(t *testing.T) {
	raw := `#..#
....
....
#..#`

	_, err := ParsePieces(raw)
	if err == nil {
		t.Fatal("ParsePieces error = nil, want non-nil")
	}
}

func TestNormalization(t *testing.T) {
	raw := `....
....
..##
..##`

	pieces, err := ParsePieces(raw)
	if err != nil {
		t.Fatalf("ParsePieces returned error: %v", err)
	}
	if len(pieces) != 1 {
		t.Fatalf("len(pieces) = %d, want 1", len(pieces))
	}
	expected := []Point{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 1},
	}
	if len(pieces[0].Cells) != len(expected) {
		t.Fatalf("len(pieces[0].Cells) = %d, want %d", len(pieces[0].Cells), len(expected))
	}
	for i := range expected {
		if pieces[0].Cells[i] != expected[i] {
			t.Fatalf("cell %d = %+v, want %+v", i, pieces[0].Cells[i], expected[i])
		}
	}
}

func TestParsePieceCounts(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantPieces int
	}{
		{
			name: "two valid pieces",
			raw: `#...
#...
#...
#...

....
....
..##
..##`,
			wantPieces: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pieces, err := ParsePieces(tt.raw)
			if err != nil {
				t.Fatalf("ParsePieces returned error: %v", err)
			}
			if len(pieces) != tt.wantPieces {
				t.Fatalf("len(pieces) = %d, want %d", len(pieces), tt.wantPieces)
			}
		})
	}
}
