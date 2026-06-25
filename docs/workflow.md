# Workflow — tetris-optimizer

## 1. Workflow Overview

Build the project in small stages. Each stage should add one responsibility and matching tests where appropriate.

## 2. Step-by-Step Development

### Step 1 — Prepare the project

Files involved:

- `go.mod`
- `main.go`
- `main_test.go`

Checkpoint:

```bash
go test ./...
```

### Step 2 — Create package folders

Files involved:

- `internal/input/`
- `internal/parser/`
- `internal/solver/`
- `internal/output/`

Checkpoint: folder names match `docs/architecture.md`.

### Step 3 — Handle command-line arguments

Files involved:

- `main.go`
- `main_test.go`

Checkpoint: missing or extra arguments produce `ERROR`.

### Step 4 — Read input

Files involved:

- `internal/input/reader.go`
- `internal/input/reader_test.go`

Checkpoint: valid file content is returned; invalid path returns an error.

### Step 5 — Parse tetromino blocks

Files involved:

- `internal/parser/parser.go`
- `internal/parser/parser_test.go`

Checkpoint: valid 4 by 4 blocks are accepted; malformed blocks are rejected.

### Step 6 — Validate tetromino shape

Files involved:

- `internal/parser/parser.go`
- `internal/parser/parser_test.go`

Checkpoint: each piece has exactly four connected `#` cells.

### Step 7 — Normalize pieces

Files involved:

- `internal/parser/parser.go`
- `internal/parser/parser_test.go`

Checkpoint: equivalent shapes in different positions become comparable coordinate sets.

### Step 8 — Build board helpers

Files involved:

- `internal/solver/board.go`
- `internal/solver/board_test.go`

Checkpoint: tests prove pieces can be placed, rejected, and removed safely.

### Step 9 — Implement solver search

Files involved:

- `internal/solver/solver.go`
- `internal/solver/solver_test.go`

Checkpoint: simple one-piece and two-piece inputs solve correctly.

### Step 10 — Format output

Files involved:

- `internal/output/formatter.go`
- `internal/output/formatter_test.go`

Checkpoint: exact output string matches expected rows and newlines.

### Step 11 — Connect everything

Files involved:

- `main.go`
- `main_test.go`

Checkpoint: `go run . sample.txt` prints only solution output or `ERROR`.

### Step 12 — Final review

Files involved:

- all Go files;
- `README.md`;
- docs.

Checkpoint: project is clean and ready for audit.

## 3. Checkpoints After Each Step

Run:

```bash
go fmt ./...
```

Run:

```bash
go test ./...
```

Only continue after the current step is understood and tested.

## 4. Manual Testing Steps

Create local sample files while testing. Do not commit temporary samples unless intentionally placed under a testdata strategy.

Run:

```bash
go run . sample.txt
```

Run:

```bash
go run .
```

Run:

```bash
go run . sample.txt extra.txt
```

Both invalid command examples should print `ERROR`.

## 5. Package Testing Steps

Run all tests:

```bash
go test ./...
```

Run one package while focusing:

```bash
go test ./internal/parser
```

Run verbose tests when debugging:

```bash
go test -v ./...
```

## 6. Full CLI Testing

Test:

- one valid tetromino;
- several valid tetrominoes;
- invalid file path;
- malformed blocks;
- disconnected shapes;
- sample from the subject.

Successful CLI output should contain no debug text.

## 7. Audit/Comparator Testing

The subject does not specify an official comparator. If an audit tool becomes available, run it only after the implementation passes local tests. Remove downloaded or generated audit assets before submission.

## 8. Final Review Checklist

- Root folder is clean.
- `go fmt ./...` has been run.
- Every `.go` file has a matching `_test.go` file where appropriate.
- `go test ./...` passes.
- Package tests cover `docs/golden_tests.md`.
- Successful output matches the task exactly.
- Error cases do not panic.
- README stays short and practical.
- README explains how to run and test the program.
- Official audit/generated assets are not included in the submitted project.
