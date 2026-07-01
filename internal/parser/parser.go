// Package parser validates tetromino text and converts it to coordinates.
package parser

import (
	"errors"
	"strings"
)

// Point stores one occupied cell coordinate inside a tetromino.
type Point struct {
	X int
	Y int
}

// Piece stores a validated tetromino as normalized occupied cells.
type Piece struct {
	Cells []Point
}

func parseOnePiece(s string) (Piece, error) {
	lines := strings.Split(s, "\n")
	if len(lines) != 4 {
		return Piece{}, errors.New("invalid row count")
	}
	hashCount := 0
	cells := []Point{}
	for y, line := range lines {
		if len(line) != 4 {
			return Piece{}, errors.New("invalid row length")
		}
		for x, ch := range line {
			if ch != '.' && ch != '#' {
				return Piece{}, errors.New("invalid character")
			}
			if ch == '#' {
				hashCount++
				cells = append(cells, Point{X: x, Y: y})
			}
		}
	}
	if hashCount != 4 {
		return Piece{}, errors.New("invalid hash count")
	}
	if !isConnected(cells) {
		return Piece{}, errors.New("disconnected shape")
	}
	return Piece{
		Cells: normalize(cells),
	}, nil
}

// ParsePieces validates raw file content and returns pieces in input order.
func ParsePieces(s string) ([]Piece, error) {
	// Accept one normal final newline without accepting extra blank blocks.
	s = strings.TrimSuffix(s, "\n")
	blocks := strings.Split(s, "\n\n")
	if len(blocks) > 26 {
		return nil, errors.New("too many pieces")
	}
	pieces := []Piece{}
	for _, block := range blocks {
		piece, err := parseOnePiece(block)
		if err != nil {
			return nil, err
		}

		pieces = append(pieces, piece)

	}
	return pieces, nil
}

func areAdjacent(a, b Point) bool {
	if a.X == b.X && abs(a.Y-b.Y) == 1 {
		return true
	}
	if a.Y == b.Y && abs(a.X-b.X) == 1 {
		return true
	}
	return false
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func isConnected(cells []Point) bool {
	if len(cells) == 0 {
		return false
	}
	// Walk through side-adjacent cells and count how many are reachable.
	visited := make([]bool, len(cells))
	visited[0] = true
	toVisit := []int{0}
	visitedCount := 1

	for len(toVisit) > 0 {
		currentIndex := toVisit[len(toVisit)-1]
		toVisit = toVisit[:len(toVisit)-1]

		for nextIndex := range cells {
			if visited[nextIndex] {
				continue
			}
			if areAdjacent(cells[currentIndex], cells[nextIndex]) {
				visited[nextIndex] = true
				visitedCount++
				toVisit = append(toVisit, nextIndex)
			}
		}
	}
	return visitedCount == len(cells)
}

func normalize(cells []Point) []Point {
	if len(cells) == 0 {
		return nil
	}
	// Shift the piece so its top-left occupied cell becomes (0, 0).
	minX := cells[0].X
	minY := cells[0].Y
	for _, cell := range cells {
		if cell.X < minX {
			minX = cell.X
		}
		if cell.Y < minY {
			minY = cell.Y
		}
	}
	normalized := []Point{}
	for _, cell := range cells {
		shifted := Point{
			X: cell.X - minX,
			Y: cell.Y - minY,
		}
		normalized = append(normalized, shifted)
	}

	return normalized
}
