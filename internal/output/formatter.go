package output

import "tetris-optimizer/internal/solver"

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
