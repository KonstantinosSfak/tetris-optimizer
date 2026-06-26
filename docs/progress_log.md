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
- empty `internal/solver/` folder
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
- invalid character is rejected;
- invalid row length is rejected;
- fewer than four rows is rejected;
- fewer than four `#` cells is rejected;
- disconnected shape is rejected;
- normalization of a bottom-right square is expected;
- two valid pieces separated by one blank line parse successfully.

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

The focused parser test currently passes:

```bash
go test -count=1 ./internal/parser
```

```txt
ok
```

## Current Blocking Point

Parser separator validation is not strict enough yet.

Because `ParsePieces` uses `strings.Split(s, "\n\n")`, the parser needs tests and logic for malformed file-level structure:

- empty file;
- extra blank lines between pieces;
- missing blank line between pieces;
- trailing blank lines or extra trailing content;
- more pieces than uppercase labels can clearly represent.

## Next Step

Add parser tests for strict file-level validation.

Tiny next test step:

1. Add an empty-file parser test.
2. Run:

```bash
go test -count=1 ./internal/parser
```

3. Then add tests for extra and missing blank lines.

## Important Upcoming Work

After strict parser validation:

1. Add parser tests for official bad examples from `docs/golden_tests.md`.
2. Create `internal/output` when output formatting work begins.
3. Move on to `internal/solver` only after parser behavior is understood and tested.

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
