package solver

type Board struct {
	Size  int
	Cells [][]rune
}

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
