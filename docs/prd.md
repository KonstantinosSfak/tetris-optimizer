# PRD — tetris-optimizer

## 1. Project Overview

`tetris-optimizer` is a Go CLI program. It receives one argument: a path to a text file containing tetrominoes. It validates the file, then assembles the tetrominoes in input order into the smallest possible square.

Project type:

- CLI program
- file parser
- algorithm exercise
- text formatter

## 2. Project Goal

Create a program that:

- compiles successfully;
- reads tetrominoes from a file path argument;
- rejects bad file or tetromino formats by printing `ERROR`;
- finds the smallest square that can contain all pieces;
- prints the solved board using uppercase Latin letters in input order.

## 3. Non-Goals

- Do not build a graphical Tetris game.
- Do not read from standard input unless the subject is later changed.
- Do not use external libraries.
- Do not print explanations, debug logs, or timing information during normal output.
- Do not implement unrelated Tetris rules such as rotation during gameplay.

## 4. User Story

As a Zone01 evaluator, I can run:

```bash
go run . sample.txt
```

and receive either the smallest valid square solution or exactly:

```txt
ERROR
```

for invalid usage or invalid input.

## 5. Project Structure Requirements

Target structure:

```txt
tetris-optimizer/
├── AGENTS.md
├── main.go
├── main_test.go
├── README.md
├── go.mod
├── internal/
│   ├── input/
│   │   ├── reader.go
│   │   └── reader_test.go
│   ├── parser/
│   │   ├── parser.go
│   │   └── parser_test.go
│   ├── solver/
│   │   ├── board.go
│   │   ├── board_test.go
│   │   ├── solver.go
│   │   └── solver_test.go
│   └── output/
│       ├── formatter.go
│       └── formatter_test.go
└── docs/
    ├── prd.md
    ├── architecture.md
    ├── workflow.md
    ├── notes.md
    └── golden_tests.md
```

This is a recommended structure, not solved code.

## 6. Root Folder Rules

- Root folder contains only essential project entry files.
- `main.go` coordinates argument checking, package calls, and final printing.
- `main_test.go` tests root-level CLI coordination where appropriate.
- `README.md` explains how to run and test the project.
- `go.mod` defines the Go module.
- `AGENTS.md` gives mentoring/collaboration instructions.
- `internal/` contains Go package logic.
- `docs/` contains detailed markdown documentation.
- No extra `.go` files should be placed in the root besides `main.go` and matching root tests.

## 7. Internal Folder Rules

Recommended internal packages:

### `internal/input/`

Responsibility:

- Read the file path provided by `main.go`.
- Return raw file content or an error.

Expected files:

- `reader.go`
- `reader_test.go`

Should not:

- Parse tetrominoes.
- Solve the board.
- Print output.

### `internal/parser/`

Responsibility:

- Split raw file content into tetromino blocks.
- Validate line counts, row lengths, allowed characters, number of `#` cells, and connectedness.
- Preserve input order.
- Normalize each piece to coordinates.

Expected files:

- `parser.go`
- `parser_test.go`

Should not:

- Read files directly.
- Perform board solving.
- Print the final board.

### `internal/solver/`

Responsibility:

- Represent board state.
- Place and remove pieces.
- Search for the smallest square using backtracking.

Expected files:

- `board.go`
- `board_test.go`
- `solver.go`
- `solver_test.go`

Should not:

- Read files.
- Parse text blocks.
- Print directly to stdout.

### `internal/output/`

Responsibility:

- Convert a solved board into the exact output string.
- Preserve rows, dots for empty cells, letters for pieces, and final newline behavior.

Expected files:

- `formatter.go`
- `formatter_test.go`

Should not:

- Decide whether a piece is valid.
- Run the solving algorithm.

## 8. Docs Folder Rules

- `docs/prd.md` contains product requirements.
- `docs/architecture.md` explains packages, responsibilities, and data flow.
- `docs/workflow.md` explains the development order.
- `docs/notes.md` stores reminders, edge cases, and review notes.
- `docs/golden_tests.md` stores expected tests, edge cases, and audit examples.

## 9. File Responsibilities

- `main.go`: checks argument count, calls reader/parser/solver/formatter, prints result or `ERROR`.
- `main_test.go`: checks CLI-level behavior.
- `internal/input/reader.go`: owns file reading.
- `internal/parser/parser.go`: owns tetromino parsing and validation.
- `internal/solver/board.go`: owns board state helpers.
- `internal/solver/solver.go`: owns smallest-square search.
- `internal/output/formatter.go`: owns final board string formatting.

## 10. Input Requirements

- Program receives exactly one argument: the file path.
- File contains at least one tetromino.
- Each tetromino is a 4 by 4 block.
- Each block uses only `.` and `#`.
- Each block contains exactly four `#` cells.
- The four `#` cells must form one connected tetromino.
- Tetromino blocks are separated by one blank line.

## 11. Output Requirements

On success:

- Print the smallest square solution.
- Use uppercase Latin letters in input order: first piece `A`, second `B`, and so on.
- Use `.` for empty cells.
- Print only the board and normal newlines.

On failure:

```txt
ERROR
```

No debug text should appear.

## 12. Functional Requirements

- Validate program argument count.
- Read the file safely.
- Validate file format strictly.
- Reject malformed pieces.
- Preserve tetromino input order for labels.
- Start from the smallest mathematically possible square size based on total occupied cells.
- Increase square size until a solution is found.
- Use backtracking or equivalent complete search.
- Produce deterministic output for a given input.

## 13. Technical Requirements

- Language: Go.
- Use only standard Go packages. The audit explicitly checks that no external packages are used.
- No unnecessary external libraries.
- Code must pass `go fmt ./...`.
- Code must pass `go test ./...`.
- Logic should live inside `internal/`, not in root.
- Package APIs should use errors instead of panics for expected invalid input.
- Successful output must be exact and quiet.
- The solver should run quickly enough for the official good and hard examples. Prefer a direct recursive/backtracking approach with efficient board checks instead of unnecessary data requests or excessive recomputation.

## 14. Code Comments Rule

Comments should be used as a good practice, especially when they clarify:

- exported functions;
- exported types;
- shared package APIs;
- non-obvious algorithm logic;
- important parsing decisions;
- audit-sensitive output formatting;
- edge-case handling.

Good comments explain why something exists or what responsibility it has:

```go
// ReadFile returns the raw contents of the input file path.
func ReadFile(path string) (string, error)
```

Avoid comments that repeat obvious code. Keep comments useful, short, and up to date.

## 15. Edge Cases

- Missing command-line argument.
- Too many command-line arguments.
- Invalid file path.
- Empty file.
- No valid tetromino blocks.
- Extra blank lines at the beginning or inside a block.
- Missing blank line between pieces.
- Row length not equal to four.
- Block has fewer or more than four rows.
- Invalid characters.
- Fewer or more than four `#` cells.
- Disconnected `#` cells.
- More pieces than can be represented clearly with uppercase Latin letters.
- Output missing final newline.
- Successful output includes extra logs.

## 16. Testing Plan

- Manual tests using sample files.
- Package tests for reading, parsing, validation, solving, and formatting.
- CLI tests for argument count and final behavior.
- Edge-case tests for bad formats.
- Output-format tests using exact string comparisons.
- Golden tests from `docs/golden_tests.md`.
- Audit-aligned tests for `badexample00` through `badexample04`, `badformat`, `goodexample00` through `goodexample03`, and `hardexam`.
- Dot-count checks for the official good and hard examples.
- Character-mapping checks proving each tetromino appears in the output, different tetrominoes use different characters, and each tetromino uses only one character.

## 17. Official Audit or Comparator Guidance

The task subject does not specify an official comparator tool, but the audit checklist gives official example files in the 01-edu public repository. The documentation and tests should prepare for those examples.

Audit expectations:

- `badexample00` prints `ERROR`.
- `badexample01` prints `ERROR`.
- `badexample02` prints `ERROR`.
- `badexample03` prints `ERROR`.
- `badexample04` prints `ERROR`.
- `badformat` prints `ERROR`.
- `goodexample00` output contains `0` dots.
- `goodexample01` output contains `9` dots.
- `goodexample02` output contains `4` dots.
- `goodexample03` output contains `5` dots.
- `hardexam` output contains `1` dot.
- All tetrominoes from the input are present in the output.
- Different tetrominoes correspond to different characters.
- One tetromino uses only one character.
- The project respects Go good practices and uses only standard packages.
- The project is not empty, incomplete, non-compiling, cheating, crashing, or leaking resources.

If an official audit tool is later downloaded or generated, keep it out of the final submission and do not commit temporary assets.

## 18. Acceptance Criteria

- Project has correct structure.
- Program compiles.
- Program accepts exactly one file path argument.
- Valid input produces the smallest square solution.
- Invalid input prints `ERROR`.
- Expected invalid inputs do not panic.
- Successful output contains no extra text.
- Only Go standard packages are used.
- The official bad examples print exactly `ERROR`.
- The official good and hard examples satisfy their expected dot counts.
- Output preserves tetromino identity: each input piece appears as exactly four cells with one unique uppercase letter.
- The solution is quick enough for the official good and hard examples.
- Tests pass with `go test ./...`.
- Test files exist and cover parser, solver, formatter, CLI, bad examples, and audit examples.
- README stays short and practical.
- Downloaded/generated audit files are not committed.

## 19. Implementation Milestones

### Milestone 1 — Project Setup

Create `go.mod`, `main.go`, package folders, and basic tests.

### Milestone 2 — Documentation Setup

Review docs before writing implementation.

### Milestone 3 — CLI Argument Handling

Require exactly one file path.

### Milestone 4 — File Reading

Read input with standard packages and return errors cleanly.

### Milestone 5 — Parsing and Validation

Validate block shape, characters, `#` count, and connectedness.

### Milestone 6 — Piece Representation

Store tetrominoes as normalized coordinates and preserve order.

### Milestone 7 — Board and Solver

Implement board placement and backtracking search.

### Milestone 8 — Output Formatting

Format final board exactly.

### Milestone 9 — Tests

Cover parser, solver, output, CLI behavior, bad examples, good examples, dot-count checks, and tetromino identity checks.

### Milestone 10 — Final Review

Run formatting, tests, official manual examples, performance checks, and cleanup.

## 20. Important Notes

- The task is algorithmic; do not hardcode sample answers.
- Search should be complete enough to find the smallest square.
- Dot-count checks are audit signals, not a replacement for validating the whole board.
- A valid audit output must preserve every tetromino and must not merge multiple pieces under one label.
- Formatting is audit-sensitive.
- Keep temporary sample files out of commits unless intentionally added as testdata.
- A `.gitignore` is recommended for binaries, temporary files, and local samples such as `bin/`, `tmp/`, `*.zip`, and `sample.txt`.

## 21. Definition of Done

The project is done when it compiles, passes tests, handles valid and invalid inputs correctly, prints exact output, keeps clean package boundaries, and can be explained during audit.
