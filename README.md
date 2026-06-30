# tetris-optimizer

`tetris-optimizer` is a Go command-line program that reads tetrominoes from a
text file, validates the input strictly, and prints the smallest square that can
contain all valid pieces.

Each tetromino is labeled by input order:

```txt
A, B, C, D, ...
```

Invalid program usage or invalid input prints:

```txt
ERROR
```

The program is intentionally split into small packages so each responsibility is
easy to test and explain during audit.

## Project Goal

The program must:

- receive exactly one file path argument;
- read tetromino definitions from that file;
- validate the file format and tetromino shapes;
- reject malformed input by printing `ERROR`;
- find the smallest square board that can hold all pieces;
- print the solved board using uppercase letters and dots;
- use only Go standard packages.

This is not a graphical Tetris game. It is a parser, validator, search
algorithm, and formatter exercise.

## Requirements

Use the Go version required by `go.mod`:

```txt
go 1.26.2
```

Check your installed Go version with:

```bash
go version
```

## How To Run

From the project root:

```bash
go run . path/to/input.txt
```

Example:

```bash
go run . sample.txt
```

If the file is valid, the program prints only the solved board.

If the argument count is wrong, the file cannot be read, or the input is
invalid, the program prints:

```txt
ERROR
```

## Input Format

Each tetromino is written as a 4 by 4 block:

```txt
....
....
..##
..##
```

Rules for each block:

- exactly 4 rows;
- each row has exactly 4 characters;
- only `.` and `#` are allowed;
- exactly four `#` cells must exist;
- all `#` cells must be connected by sides, not only diagonally.

Multiple tetrominoes are separated by exactly one blank line:

```txt
#...
#...
#...
#...

....
....
..##
..##
```

Extra blank lines, missing blank lines, wrong row lengths, invalid characters,
wrong `#` counts, and disconnected shapes are invalid.

## Output Format

On success, the output is a square board:

- uppercase letters represent placed tetrominoes;
- `.` represents empty cells;
- each input tetromino gets one unique letter;
- the first piece is `A`, the second is `B`, and so on;
- no debug text, prompts, spaces, or explanations are printed;
- the formatted board ends with normal newlines.

Example output for one square tetromino:

```txt
AA
AA
```

On failure:

```txt
ERROR
```

## Project Structure

```txt
tetris-optimizer/
|-- main.go
|-- main_test.go
|-- README.md
|-- go.mod
|-- internal/
|   |-- input/
|   |   |-- reader.go
|   |   `-- reader_test.go
|   |-- parser/
|   |   |-- parser.go
|   |   `-- parser_test.go
|   |-- solver/
|   |   |-- board.go
|   |   |-- board_test.go
|   |   |-- solver.go
|   |   `-- solver_test.go
|   `-- output/
|       |-- formatter.go
|       `-- formatter_test.go
`-- docs/
    |-- prd.md
    |-- architecture.md
    |-- workflow.md
    |-- notes.md
    |-- golden_tests.md
    `-- progress_log.md
```

Root-level Go code is only for coordination. Detailed logic lives in
`internal/`.

## Package Responsibilities

### `main.go`

The root program coordinates the full flow:

1. check `os.Args`;
2. read the file;
3. parse and validate pieces;
4. solve the board;
5. format the board;
6. print either the result or `ERROR`.

`main.go` should stay small. It should not contain parsing rules, recursive
search logic, or output formatting details.

### `internal/input`

Owns file reading.

It receives a file path and returns raw file content or an error. It does not
know what a tetromino is.

### `internal/parser`

Owns input validation and piece conversion.

It checks:

- block count and separation;
- row count;
- row length;
- allowed characters;
- exact `#` count;
- connectedness;
- maximum piece count.

It also normalizes each valid piece into coordinates.

### `internal/solver`

Owns board state and the search algorithm.

It provides:

- board creation;
- placement checks;
- placing a piece;
- removing a piece;
- recursive backtracking;
- growing the square until a solution is found.

### `internal/output`

Owns final board formatting.

It converts a solved board into the exact string printed by the CLI.

## Core Algorithm

The solver uses backtracking.

Simple idea:

1. Start with the smallest possible square size based on total area.
2. Try to place the first piece.
3. If it fits, try to place the next piece.
4. If a later piece cannot be placed, remove the previous piece and try another
   position.
5. If no arrangement works for the current square size, grow the square by one.
6. Repeat until every piece is placed.

The starting size is based on this lower bound:

```txt
minimum area = number of tetrominoes * 4
starting size = smallest size where size * size >= minimum area
```

This lower bound does not guarantee that the pieces fit, but it avoids testing
impossible board sizes.

## Tetromino Normalization

The parser stores pieces as coordinates instead of raw text.

For example:

```txt
....
....
..##
..##
```

The occupied cells are originally offset toward the bottom-right of the 4 by 4
block. Normalization moves the piece so its top-left occupied cell becomes
`(0,0)`.

Normalized coordinates:

```txt
(0,0), (1,0), (0,1), (1,1)
```

This makes placement easier because the solver can add an `(x, y)` board offset
to every cell in the piece.

## Validation Reasoning

The parser rejects invalid input before the solver runs. This keeps the solver
focused on placement instead of text-format problems.

Important invalid cases:

- missing file content;
- zero pieces;
- row count different from 4;
- row length different from 4;
- characters other than `.` and `#`;
- fewer or more than four `#` cells;
- disconnected `#` cells;
- missing blank line between pieces;
- extra blank lines inside or between pieces;
- more pieces than can be clearly labeled with uppercase Latin letters.

Connectedness is side-based. Diagonal contact is not enough.

## Running Tests

Run all tests:

```bash
go test ./...
```

Run all tests without using cached results:

```bash
go test -count=1 ./...
```

Run focused package tests:

```bash
go test -count=1 ./internal/parser
```

```bash
go test -count=1 ./internal/solver
```

```bash
go test -count=1 ./internal/output
```

Check formatting:

```bash
gofmt -l .
```

Format Go files if needed:

```bash
gofmt -w .
```

## Manual CLI Checks

Missing argument:

```bash
go run .
```

Expected:

```txt
ERROR
```

Too many arguments:

```bash
go run . a.txt b.txt
```

Expected:

```txt
ERROR
```

Missing file:

```bash
go run . missing.txt
```

Expected:

```txt
ERROR
```

Valid file:

```bash
go run . sample.txt
```

Expected: only the solved board.

## Sample Input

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

One valid expected solution for that sample is:

```txt
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

For complex inputs, more than one smallest valid board may exist. In those
cases, tests should verify the board size, dot count, labels, and piece
identity instead of relying only on one exact layout.

## Audit Expectations

The important audit checks are:

- the project compiles;
- only standard Go packages are used;
- invalid usage prints exactly `ERROR`;
- invalid input prints exactly `ERROR`;
- valid input prints only the solved board;
- all pieces appear in the output;
- each piece uses one unique uppercase letter;
- each piece occupies exactly four cells;
- the square is the smallest possible valid square;
- successful output contains no debug text;
- tests exist for parser, solver, output, input, and CLI behavior.

Official bad examples should print exactly:

```txt
ERROR
```

Known audit dot-count expectations:

| Case | Expected dot count |
| --- | ---: |
| `goodexample00` | 0 |
| `goodexample01` | 9 |
| `goodexample02` | 4 |
| `goodexample03` | 5 |
| `hardexam` | 1 |

Dot counts are useful audit signals, but they are not enough by themselves. The
output must still preserve every tetromino correctly.

## Development Notes

The recommended development order is documented in `docs/workflow.md`.

Current design documents:

- `docs/prd.md`: product requirements and acceptance criteria;
- `docs/architecture.md`: package boundaries and data flow;
- `docs/workflow.md`: step-by-step development order;
- `docs/notes.md`: edge cases and review reminders;
- `docs/golden_tests.md`: expected manual and automated checks;
- `docs/progress_log.md`: current project progress.

Temporary local samples, binaries, zip files, and downloaded audit assets should
not be submitted.

