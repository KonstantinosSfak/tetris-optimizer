# tetris-optimizer

A Go command-line program that reads tetrominoes from a text file and arranges
them in the smallest square that can hold them all.

It uses only the Go standard library. I built it while training at Zone01
Athens.

## Example

Save this as `input.txt`:

```txt
...#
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
....

....
.##.
.##.
....

....
....
##..
.##.

##..
.#..
.#..
....

....
###.
.#..
....
```

Run the program:

```bash
go run . input.txt
```

Output:

```txt
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

Each letter is one piece, in the order it appears in the file. Dots are empty
cells.

## Requirements

Go 1.26.2 or newer.

## Input format

- Each piece is a 4 by 4 block of `.` and `#`.
- Each block has exactly four `#` cells, connected by their sides.
- Pieces are separated by exactly one blank line.
- A file can hold up to 26 pieces, one for each letter.
- Lines must end with `\n`. Windows line endings (`\r\n`) are not supported.

The file may end with a single newline. Anything else that breaks these rules
prints `ERROR`, and so does a missing file or a wrong number of arguments.

## How it works

1. **Parse and validate.** Each block is checked, then stored as four
   coordinates moved to the top-left corner. A small graph search confirms that
   the four cells are connected.
2. **Pick a starting size.** `n` pieces cover `4n` cells, so the search starts
   from the smallest square with at least that area.
3. **Search with backtracking.** The solver places the pieces in order, trying
   every position. When a piece does not fit, it removes the previous one and
   tries its next position.
4. **Grow if needed.** If no arrangement works, the square grows by one and the
   search starts again. The first solution found is therefore in the smallest
   possible square.

Backtracking is exponential in the worst case, so inputs with many pieces and
almost no empty space can take noticeably longer.

## Project structure

```txt
main.go            connects the steps and prints the result
internal/input     reads the file
internal/parser    validates the input and builds the pieces
internal/solver    holds the board and the backtracking search
internal/output    formats the solved board
docs/              design notes and development log
```

## Tests

```bash
go test ./...
```

The tests cover valid and invalid input, board placement, the solver, the output
format and the program as a whole.
