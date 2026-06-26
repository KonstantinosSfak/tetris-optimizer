# Progress Log — tetris-optimizer

Last updated: 2026-06-26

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
- documentation under `docs/`

The accidental empty root-level `parser.go` was removed. Parser code belongs in `internal/parser/parser.go`.

## Completed So Far

### Project Setup

- Go module exists.
- Root CLI files exist.
- `internal/input`, `internal/parser`, and `internal/solver` folders exist.
- The accidental empty `internal/tetris` folder was renamed to `internal/solver`.
- `internal/output` has not been created yet.

### CLI/Input

- `main.go` checks that exactly one argument is provided.
- Missing argument prints `ERROR`.
- Too many arguments prints `ERROR`.
- Missing file path prints `ERROR`.
- `internal/input.ReadFile` reads raw file contents.
- Input reader tests cover successful read and missing path.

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

The normalization test currently expects this input:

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
- cells are connected by side adjacency.
- cells are normalized before being returned.

`isConnected` uses a small stack search:

- starts from the first cell;
- tracks visited cells;
- explores adjacent unvisited cells;
- returns true only if all cells are reachable.

### Solver Board Added

`internal/solver/board.go` currently defines:

- `Board`
- `NewBoard`

`Board` currently stores:

- `Size int`
- `Cells [][]rune`

`NewBoard(size int)` currently:

- creates a square `size` by `size` grid;
- fills every cell with `.`;
- returns the initialized board.

`internal/solver/board_test.go` currently tests:

- `NewBoard(3)` sets `Size` to `3`;
- the board has 3 rows;
- each row has 3 cells;
- every cell starts as `.`.

## Current Status

Normalization is finished.

`normalize(cells []Point) []Point` currently:

- handles empty input;
- finds `minX`;
- finds `minY`;
- builds a new `[]Point`;
- subtracts `minX` and `minY` from each cell;
- returns normalized coordinates.

`ParsePieces` now supports the simple happy path for multiple tetromino blocks separated by one blank line.

Strict parser validation is covered by tests for malformed rows, malformed piece structure, malformed blank-line separation, official bad examples, empty input, and more than 26 pieces.

All current tests pass:

```bash
go test -count=1 ./...
```

```txt
ok  	tetris-optimizer
ok  	tetris-optimizer/internal/input
ok  	tetris-optimizer/internal/parser
ok  	tetris-optimizer/internal/solver
```

## Current Blocking Point

Parser work is complete enough to move to the solver phase.

Initial board representation is implemented and tested.

Last verified after `NewBoard` implementation:

```bash
go test -count=1 ./...
```

## Next Step

Add board placement checks in `internal/solver`.

Concept:

- A normalized piece has coordinates relative to `(0,0)`.
- To test placement, add a candidate board offset to each piece cell.
- A piece cannot be placed if any target cell is outside the board.
- A piece cannot be placed if any target cell is already occupied.

Tiny next implementation step:

1. Add a test for rejecting a piece placed outside the board.
2. Define the smallest placement-check API, for example `CanPlace`.
3. Implement only enough logic to pass that test.
4. Run:

```bash
go test -count=1 ./internal/solver
```

## Important Upcoming Work

After placement rejection:

1. Add board placement rejection test for overlap.
2. Add board placement success tests.
3. Add place/remove helper tests.
4. Implement solver search only after board helpers are understood and tested.
5. Create `internal/output` when output formatting work begins.

## Commands Used Often

Run focused parser tests:

```bash
go test -count=1 ./internal/parser
```

Run all tests:

```bash
go test -count=1 ./...
```

Check formatting:

```bash
gofmt -l .
```
