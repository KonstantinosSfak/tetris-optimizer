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
- documentation under `docs/`

The accidental empty root-level `parser.go` was removed. Parser code belongs in `internal/parser/parser.go`.

## Completed So Far

### Project Setup

- Go module exists.
- Root CLI files exist.
- `internal/input`, `internal/parser`, `internal/solver`, and `internal/output` folders were created.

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
- normalization of a bottom-right square is expected.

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
- `areAdjacent`
- `abs`
- `isConnected`
- partial `normalize`

`ParsePieces` currently validates one tetromino block:

- exactly 4 rows;
- each row length is 4;
- only `.` and `#`;
- exactly four `#` cells;
- cells are connected by side adjacency.

`isConnected` uses a small stack search:

- starts from the first cell;
- tracks visited cells;
- explores adjacent unvisited cells;
- returns true only if all cells are reachable.

## Current Blocking Point

Normalization is not finished.

`normalize(cells []Point) []Point` currently:

- handles empty input;
- finds `minX`;
- finds `minY`;
- still returns the original `cells`.

Because `ParsePieces` also returns raw `cells`, the normalization test fails with:

```txt
cell 0 = {X:2 Y:2}, want {X:0 Y:0}
```

## Next Step

Continue inside `normalize`.

Concept:

- find the smallest `X` and `Y`;
- subtract those values from every point;
- return the shifted points.

Tiny next implementation step:

1. Create a new slice, for example `normalized`.
2. Loop over `cells`.
3. Append a shifted `Point` where:
   - new `X` is old `X - minX`;
   - new `Y` is old `Y - minY`.
4. Return the new slice.
5. Then update `ParsePieces` to return `Piece{Cells: normalize(cells)}`.

After that, run:

```bash
go test -count=1 ./internal/parser
```

Expected result after the correct normalization change:

```txt
ok
```

## Important Upcoming Work

After normalization passes:

1. Add support for multiple tetromino blocks separated by one blank line.
2. Reject missing or extra blank lines.
3. Reject empty files.
4. Reject more pieces than uppercase labels can represent clearly.
5. Add parser tests for official bad examples from `docs/golden_tests.md`.
6. Move on to `internal/solver` only after parser behavior is understood and tested.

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
