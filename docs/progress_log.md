# Progress Log — tetris-optimizer

Last updated: 2026-06-30

## Collaboration Rule

Follow `AGENTS.md` strictly. This project is in mentor mode:

- Explain the concept first.
- Explain the technical reasoning.
- Break work into very small steps.
- Let the student implement each step.
- Review the student's code before continuing.
- Give hints before corrections.
- Do not provide full solutions unless explicitly requested.

## Project State

Current working directory:

```txt
/home/kostis/Zone01/Imperative 2/tetris-optimizer
```

The project currently has:

- `go.mod`
- `main.go`
- `main_test.go`
- `internal/input/reader.go`
- `internal/input/reader_test.go`
- `internal/parser/parser.go`
- `internal/parser/parser_test.go`
- `internal/solver/board.go`
- `internal/solver/board_test.go`
- `internal/solver/solver.go`
- `internal/solver/solver_test.go`
- `internal/output/formatter.go`
- `internal/output/formatter_test.go`
- documentation under `docs/`

The accidental empty root-level `parser.go` was removed earlier. Parser code belongs in `internal/parser/parser.go`.

## Completed So Far

### Project Setup

- Go module exists.
- Root CLI files exist.
- `internal/input`, `internal/parser`, `internal/solver`, and `internal/output` folders exist.
- The accidental empty `internal/tetris` folder was renamed to `internal/solver` earlier.
- Root-level Go logic is still limited to CLI coordination.

### CLI/Input

- `main.go` checks that exactly one argument is provided.
- Missing argument prints `ERROR`.
- Too many arguments prints `ERROR`.
- Missing file path prints `ERROR`.
- `internal/input.ReadFile` reads raw file contents.
- Input reader tests cover successful read and missing path.
- `main.go` is not yet connected to parser, solver, or output formatting.

### Parser Tests Added

`internal/parser/parser_test.go` currently tests:

- valid vertical tetromino parses successfully;
- invalid inputs using a table-driven test:
  - empty file;
  - invalid character;
  - invalid row length;
  - fewer than four rows;
  - more than four rows;
  - fewer than four `#` cells;
  - more than four `#` cells;
  - disconnected shape;
  - extra blank line inside a piece;
  - extra blank line between pieces;
  - missing blank line between pieces;
  - trailing blank line;
  - official `badexample00` through `badexample04`;
  - official `badformat`;
- normalization of a bottom-right square is expected;
- two valid pieces separated by one blank line parse successfully;
- more than 26 pieces is rejected.

The normalization test expects this input:

```txt
....
....
..##
..##
```

to produce normalized cells:

```txt
(0,0), (1,0), (0,1), (1,1)
```

### Parser Implementation Added

`internal/parser/parser.go` currently defines:

- `Point`
- `Piece`
- `ParsePieces`
- `parseOnePiece`
- `areAdjacent`
- `abs`
- `isConnected`
- `normalize`

`ParsePieces` currently:

- splits input blocks using one blank line (`\n\n`);
- rejects more than 26 pieces;
- loops over each block;
- calls `parseOnePiece`;
- returns pieces in input order.

`parseOnePiece` currently validates one tetromino block:

- exactly 4 rows;
- each row length is 4;
- only `.` and `#`;
- exactly four `#` cells;
- cells are connected by side adjacency;
- cells are normalized before being returned.

`isConnected` uses a small stack search:

- starts from the first cell;
- tracks visited cells;
- explores adjacent unvisited cells;
- returns true only if all cells are reachable.

### Solver Board Helpers Added

`internal/solver/board.go` currently defines:

- `Board`
- `NewBoard`
- `CanPlace`
- `Place`
- `Remove`

`Board` currently stores:

- `Size int`
- `Cells [][]rune`

`NewBoard(size int)` currently:

- creates a square `size` by `size` grid;
- fills every cell with `.`;
- returns the initialized board.

`CanPlace(piece, offsetX, offsetY)` currently:

- adds each piece cell coordinate to the placement offset;
- rejects cells outside the board;
- rejects occupied target cells;
- returns `true` only when all piece cells fit on empty cells.

`Place(piece, offsetX, offsetY, label)` currently:

- writes the label rune into every target board cell for that piece.

`Remove(piece, offsetX, offsetY)` currently:

- writes `.` back into every target board cell for that piece.

`internal/solver/board_test.go` currently tests:

- `NewBoard(3)` creates a 3 by 3 board full of `.`;
- `CanPlace` rejects a piece outside the board;
- `CanPlace` accepts a piece inside an empty board;
- `CanPlace` rejects overlap with an occupied cell;
- `Place` writes all piece cells;
- `Remove` clears all piece cells.

### Solver Search Added

`internal/solver/solver.go` currently defines:

- `Solve`
- `placePieces`

`Solve(pieces []parser.Piece) (Board, error)` currently:

- rejects empty piece input with an error;
- calculates the area lower-bound starting size with `len(pieces) * 4`;
- grows the board size until all pieces can be placed;
- returns the first solved board.

`placePieces(board, pieces, index)` currently:

- returns `true` when `index == len(pieces)`;
- labels pieces by input order using `rune('A' + index)`;
- tries every `(x, y)` position on the current board;
- calls `CanPlace` before `Place`;
- recursively tries the next piece;
- calls `Remove` when a deeper placement path fails.

`internal/solver/solver_test.go` currently tests:

- one square piece solves as a 2 by 2 board filled with `A`;
- two square pieces grow past the area lower bound and solve in a 4 by 4 board;
- one vertical line grows until it fits in a 4 by 4 board;
- two vertical line pieces solve side by side in a 4 by 4 board with `A` then `B`.

### Output Package Started

`internal/output/formatter.go` currently defines:

- `FormatBoard(board solver.Board) string`

Current implementation status:

- `FormatBoard` has the correct basic signature.
- `FormatBoard` currently returns an empty string placeholder.

`internal/output/formatter_test.go` currently tests:

- a known 2 by 2 board containing `A` cells should format as exactly `"AA\nAA\n"`.

## Current Status

Parser work is complete enough for the current stage.

Solver board helpers and the first recursive solver are implemented and tested.

Output formatting is the current active step. The first formatter test exists and is intentionally failing because `FormatBoard` has not been implemented yet.

Last verified with:

```bash
go test -count=1 ./...
```

Current result:

```txt
ok  	tetris-optimizer
ok  	tetris-optimizer/internal/input
FAIL	tetris-optimizer/internal/output
ok  	tetris-optimizer/internal/parser
ok  	tetris-optimizer/internal/solver
```

The failing output test is:

```txt
FormatBoard() = "", want "AA\nAA\n"
```

## Current Blocking Point

Implement `FormatBoard` in `internal/output/formatter.go`.

Concept:

- Walk through the solved board row by row.
- Convert each rune cell to text.
- Add a newline after each board row.
- Return the final string.

Tiny next implementation step:

1. In `FormatBoard`, start with an empty result string.
2. Loop over `board.Cells`.
3. Loop over each cell in the row.
4. Append `string(cell)` to the result.
5. Append `"\n"` after each row.
6. Return the result.
7. Run:

```bash
go test -count=1 ./internal/output
```

Then run:

```bash
go test -count=1 ./...
```

## Important Upcoming Work

After output formatting passes:

1. Add more output formatting tests if useful, especially dots and mixed labels.
2. Connect packages through `main.go`:
   - read file;
   - parse pieces;
   - solve board;
   - format board;
   - print solution or `ERROR`.
3. Update `main_test.go` for full CLI behavior.
4. Run package tests.
5. Run golden manual tests from `docs/golden_tests.md`.
6. Check official bad examples and dot-count expectations when local fixtures or audit files are available.
7. Refactor only after tests pass.
8. Keep temporary audit/sample assets out of the final submission.

## Commands Used Often

Run focused parser tests:

```bash
go test -count=1 ./internal/parser
```

Run focused solver tests:

```bash
go test -count=1 ./internal/solver
```

Run focused output tests:

```bash
go test -count=1 ./internal/output
```

Run all tests:

```bash
go test -count=1 ./...
```

Check formatting:

```bash
gofmt -l .
```
