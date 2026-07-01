// Package output formats solved boards for exact CLI printing.
package output

import "tetris-optimizer/internal/solver"

// FormatBoard converts a solved board into rows ending with newlines.
func FormatBoard(board solver.Board) string {
	result := ""
	for _, row := range board.Cells {
		for _, cell := range row {
			result += string(cell)
		}
		result += "\n"
	}
	return result
}
