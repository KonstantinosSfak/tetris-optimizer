# Progress Log — tetris-optimizer

Last updated: 2026-07-01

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
- `README.md`
- `.gitignore`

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
- `main.go` now connects the full flow:
  - read file;
  - parse pieces;
  - solve board;
  - format board;
  - print the solved board or `ERROR`.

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

### Output Package Added

`internal/output/formatter.go` currently defines:

- `FormatBoard(board solver.Board) string`

Current implementation status:

- `FormatBoard` has the correct basic signature.
- `FormatBoard` walks the solved board row by row.
- It appends each rune cell to the result string.
- It appends `"\n"` after each board row.

`internal/output/formatter_test.go` currently tests:

- a known 2 by 2 board containing `A` cells should format as exactly `"AA\nAA\n"`.
- a mixed 3 by 3 board preserves labels and dots exactly.

### CLI Tests Added

`main_test.go` currently tests:

- missing argument prints `ERROR`;
- too many arguments prints `ERROR`;
- missing file path prints `ERROR`;
- a valid one-piece file prints exactly `"AA\nAA\n"`;
- an invalid disconnected tetromino file prints exactly `"ERROR\n"`.

### Manual Golden Checks Run

Manual checks run with temporary files under `tmp/`:

- `go run . tmp/subject_sample.txt` printed the subject sample board:

```txt
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

- Dot count check passed for the subject sample:

```bash
go run . tmp/subject_sample.txt | tr -cd '.' | wc -c
```

Result:

```txt
4
```

- `go run . tmp/badexample01.txt` printed `ERROR`.


### Documentation And Audit Prep Added

- `README.md` was created at the project root with:
  - project goal and behavior;
  - input and output format;
  - package responsibilities;
  - parser, normalization, and backtracking reasoning;
  - run and test commands;
  - audit expectations.
- `.gitignore` was created with:

```txt
tmp/
```

- The official audit link was checked:

```txt
https://github.com/01-edu/public/tree/master/subjects/tetris-optimizer/audit
```

- The audit directory contains `README.md`; the actual examples are sibling directories under:

```txt
https://github.com/01-edu/public/tree/master/subjects/tetris-optimizer
```

- `docs/polish.md` was added to track optional final polish work before submission.

### Recent Local Audit Notes

- Running `go run . sample.txt` printed `ERROR` when `sample.txt` did not exist. That was correct behavior for an invalid file path.
- A later `sample.txt` contained official `badexample00`, which also correctly printed `ERROR`.
- The current observed `sample.txt` content matched the official `hardexam` shape set with 12 tetrominoes:
  - total filled cells: `12 * 4 = 48`;
  - minimum square size: `7 * 7 = 49`;
  - expected dot count: `1`.
- The hard example can take time because the solver uses recursive backtracking and must search many placements.
- To verify output piece identity, build and count labels:

```bash
go build -o tmp/tetris-optimizer .
./tmp/tetris-optimizer sample.txt > tmp/out.txt
grep -o '[A-Z]' tmp/out.txt | sort | uniq -c
```

For `hardexam`, labels `A` through `L` should each appear exactly four times.

## Current Status

Parser work is complete enough for the current stage.

Solver board helpers and the first recursive solver are implemented and tested.

Output formatting is implemented and tested.

`main.go` is connected through input, parser, solver, and output packages.

Root CLI tests cover argument errors, missing file errors, one valid solved file, and one invalid tetromino file.

Project documentation now includes `README.md` and `docs/polish.md`.

`.gitignore` now ignores `tmp/`.

Last verified with:

```bash
go test -count=1 ./...
```

Current result:

```txt
ok  	tetris-optimizer
ok  	tetris-optimizer/internal/input
ok  	tetris-optimizer/internal/output
ok  	tetris-optimizer/internal/parser
ok  	tetris-optimizer/internal/solver
```

## Current Blocking Point

Final audit polish and cleanup:

- verify parser behavior with valid files that end in one normal final newline;
- add tests for final newline behavior before changing parser behavior;
- decide whether local `sample.txt` should be ignored or removed before submission;
- run final tests;
- run official bad examples and good example dot-count checks;
- verify hard example label counts;
- prepare audit explanation.

## Important Upcoming Work

1. Read `docs/polish.md`.
2. Test valid one-piece and multi-piece inputs with one normal final newline.
3. If needed, update parser behavior carefully and keep strict rejection for extra blank lines.
4. Add parser and CLI tests for final newline behavior.
5. Consider adding `sample.txt` to `.gitignore` if it remains local test data.
6. Run package tests.
7. Run golden manual tests from `docs/golden_tests.md`.
8. Run official audit bad examples and dot-count checks.
9. Verify hard example label counts.
10. Refactor only after tests pass.
11. Keep temporary audit/sample assets out of the final submission.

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
