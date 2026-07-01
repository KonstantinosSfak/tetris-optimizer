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

func TestParseInvalidInputs(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{
			name: "empty file",
			raw:  "",
		},
		{
			name: "invalid character",
			raw: `#...
#...
#...
x...`,
		},
		{
			name: "invalid row length",
			raw: `#...
#...
#...
#..`,
		},
		{
			name: "fewer than four rows",
			raw: `#...
#...
#...`,
		},
		{
			name: "more than four rows",
			raw: `#...
#...
#...
#...
....`,
		},
		{
			name: "fewer than four hashes",
			raw: `#...
#...
#...
....`,
		},
		{
			name: "more than four hashes",
			raw: `##..
##..
#...
....`,
		},
		{
			name: "disconnected shape",
			raw: `#..#
....
....
#..#`,
		},
		{
			name: "extra blank line inside piece",
			raw: `#...
#...

#...
#...`,
		},
		{
			name: "extra blank line between pieces",
			raw: `#...
#...
#...
#...


....
....
..##
..##`,
		},
		{
			name: "missing blank line between pieces",
			raw: `#...
#...
#...
#...
....
....
..##
..##`,
		},
		{
			name: "trailing blank line",
			raw:  "#...\n#...\n#...\n#...\n\n",
		},
		{
			name: "official badexample00",
			raw: `####
...#
....
....`,
		},
		{
			name: "official badexample01",
			raw: `...#
..#.
.#..
#...`,
		},
		{
			name: "official badexample02",
			raw: `...#
...#
#...
#...`,
		},
		{
			name: "official badexample03",
			raw: `....
....
....
....`,
		},
		{
			name: "official badexample04",
			raw: `..##
....
....
##..`,
		},
		{
			name: "official badformat",
			raw: `...#
...#
...#
...#
....
....
....
####


.###
...#
....
....

....
..##
.##.
....`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParsePieces(tt.raw)
			if err == nil {
				t.Fatal("ParsePieces error = nil, want non-nil")
			}
		})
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

func TestValidSquarePieceEndingWithNewLine(t *testing.T) {

	raw := "....\n....\n..##\n..##\n"
	pieces, err := ParsePieces(raw)
	if err != nil {
		t.Fatalf("ParsePieces returned unexpected error: %v", err)
	}
	if len(pieces) != 1 {
		t.Fatalf("len(pieces) = %d, want 1", len(pieces))
	}
}

func TestValidSquareTwoPiecesEndingWithNewLine(t *testing.T) {
	raw := "#...\n#...\n#...\n#...\n\n....\n....\n..##\n..##\n"
	pieces, err := ParsePieces(raw)
	if err != nil {
		t.Fatalf("ParsePieces returned unexpected error: %v", err)
	}
	if len(pieces) != 2 {
		t.Fatalf("len(pieces) = %d, want 2", len(pieces))
	}
}

func TestParseRejectsTooManyPieces(t *testing.T) {
	block := `#...
#...
#...
#...`

	raw := block
	for i := 1; i < 27; i++ {
		raw += "\n\n" + block
	}

	_, err := ParsePieces(raw)
	if err == nil {
		t.Fatal("ParsePieces error = nil, want non-nil")
	}
}
