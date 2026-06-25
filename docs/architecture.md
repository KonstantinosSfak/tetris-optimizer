# Architecture — tetris-optimizer

## 1. Architecture Overview

The program should be a small CLI coordinator around internal packages. `main.go` should not contain parsing rules, board search, or formatting details. Those details belong in `internal/` so each responsibility can be tested separately.

## 2. Target Structure

```txt
tetris-optimizer/
├── main.go
├── main_test.go
├── internal/
│   ├── input/
│   ├── parser/
│   ├── solver/
│   └── output/
└── docs/
```

## 3. Root Package

The root package should:

- check `os.Args`;
- call the file reader;
- call the parser;
- call the solver;
- call the formatter;
- print either the solved board or `ERROR`.

The root should stay small because each internal step has its own rules and tests.

## 4. Internal Packages

- `internal/input`: reads file content.
- `internal/parser`: validates and converts text blocks into tetromino data.
- `internal/solver`: owns board state and the smallest-square search.
- `internal/output`: converts solved board state into the final printable string.

## 5. Package Responsibilities

### `input`

Owns file reading. It returns raw content and an error. It should not know what a tetromino is.

### `parser`

Owns format validation. It should reject malformed blocks and return normalized pieces in input order.

### `solver`

Owns algorithmic behavior. It should receive validated pieces and return a solved board.

### `output`

Owns final text formatting. It should be the only package that decides how a solved board becomes printed lines.

## 6. Data Flow

```txt
command-line args
    |
    v
main.go
    |
    v
internal/input
    |
    v
raw file content
    |
    v
internal/parser
    |
    v
validated normalized pieces
    |
    v
internal/solver
    |
    v
solved board
    |
    v
internal/output
    |
    v
stdout
```

## 7. Error Flow

Errors should move upward toward `main.go`.

Examples:

- missing arguments: detected by `main.go`;
- invalid file path: returned by `input`;
- invalid block shape: returned by `parser`;
- disconnected tetromino: returned by `parser`;
- invalid solver state: returned by `solver`;
- formatting risk: caught by `output` tests.

`main.go` should convert expected errors to:

```txt
ERROR
```

Successful output must remain clean and exact.

## 8. Testing Boundaries

- `input` tests should use temporary files and read errors.
- `parser` tests should focus on valid and invalid tetromino text.
- `solver` tests should focus on placement and smallest-size behavior.
- `output` tests should compare exact strings.
- `main_test.go` should cover CLI behavior at a high level.

## 9. Design Rules

- Keep parsing out of solver packages.
- Keep printing out of parser and solver packages.
- Keep formatting in one place.
- Keep algorithm details out of `main.go`.
- Use small functions.
- Use meaningful names.
- Test each package separately.
- Every `.go` file should have a matching `_test.go` file where appropriate.
- Avoid unnecessary complexity.
- Do not add concurrency.

## 10. What Should Not Go Inside `main.go`

`main.go` should not contain:

- tetromino validation loops;
- connectedness checking;
- board placement logic;
- recursive backtracking;
- output row-building details;
- test fixtures;
- debug prints.

`main.go` should act like a conductor: call the right package in the right order and handle success or error output.
