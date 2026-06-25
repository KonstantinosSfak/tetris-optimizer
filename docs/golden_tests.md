# Golden Tests — tetris-optimizer

## 1. Golden Tests Overview

Golden tests describe the important behavior the implementation must prove. Some outputs are exact, especially for errors and simple known examples. For larger valid inputs, compare that the board is valid, uses the right labels, preserves all pieces, and has the smallest possible size.

The audit checklist includes official examples from the 01-edu public repository. These examples should be copied into local temporary files during testing or represented as test fixtures in Go tests. Do not commit downloaded audit folders or temporary files unless they are intentionally curated as project testdata.

## 2. Package Boundary Tests

| Area | Edge case | Expected behavior | Test file |
| --- | --- | --- | --- |
| Main CLI | Missing argument | Program stops safely and prints `ERROR` | `main_test.go` |
| Main CLI | Too many arguments | Program stops safely and prints `ERROR` | `main_test.go` |
| Input | Invalid path | Reader returns an error | `internal/input/reader_test.go` |
| Parser | Valid single vertical piece | Parser returns one normalized piece | `internal/parser/parser_test.go` |
| Parser | Invalid character | Parser returns an error | `internal/parser/parser_test.go` |
| Parser | Disconnected shape | Parser returns an error | `internal/parser/parser_test.go` |
| Solver | One square piece | Solver returns a 2 by 2 board | `internal/solver/solver_test.go` |
| Output | Known board | Formatter returns exact expected string | `internal/output/formatter_test.go` |

## 3. CLI Tests

| Case | Command | Expected behavior |
| --- | --- | --- |
| Missing argument | `go run .` | Prints `ERROR` |
| Too many arguments | `go run . a.txt b.txt` | Prints `ERROR` |
| Bad path | `go run . missing.txt` | Prints `ERROR` |
| Valid file | `go run . sample.txt` | Prints only the solved board |

## 3.1 Official Audit CLI Cases

| Audit case | Expected behavior | Extra check |
| --- | --- | --- |
| `badexample00` | Prints exactly `ERROR` | Rejects invalid tetromino shape |
| `badexample01` | Prints exactly `ERROR` | Rejects disconnected diagonal cells |
| `badexample02` | Prints exactly `ERROR` | Rejects disconnected cells |
| `badexample03` | Prints exactly `ERROR` | Rejects block with zero `#` cells |
| `badexample04` | Prints exactly `ERROR` | Rejects separated pairs |
| `badformat` | Prints exactly `ERROR` | Rejects malformed file separation |
| `goodexample00` | Prints a valid board | Output contains `0` dots |
| `goodexample01` | Prints a valid board | Output contains `9` dots |
| `goodexample02` | Prints a valid board | Output contains `4` dots and runs within the expected audit time |
| `goodexample03` | Prints a valid board | Output contains `5` dots and runs within the expected audit time |
| `hardexam` | Prints a valid board | Output contains `1` dot and runs within the expected audit time |

The exact board layout may differ when multiple smallest solutions exist. The important checks are board validity, dot count, piece identity, and smallest-square size.

## 4. Parser/Input Tests

Test valid input:

```txt
#...
#...
#...
#...
```

Test invalid row length:

```txt
#...
#...
#...
#..
```

Test invalid character:

```txt
#...
#...
#...
x...
```

Test disconnected cells:

```txt
#..#
....
....
#..#
```

Expected behavior for invalid parser cases: return an error that causes CLI output to become `ERROR`.

## 5. Core Logic Tests

| Area | Edge case | Expected behavior | Test file |
| --- | --- | --- | --- |
| Board | Piece outside board | Placement is rejected | `internal/solver/board_test.go` |
| Board | Piece overlaps existing cell | Placement is rejected | `internal/solver/board_test.go` |
| Board | Piece fits empty area | Placement succeeds | `internal/solver/board_test.go` |
| Solver | Current square too small | Solver tries larger square | `internal/solver/solver_test.go` |
| Solver | Multiple pieces | Solver preserves labels and piece order | `internal/solver/solver_test.go` |

## 6. Output Formatting Tests

Exact expected output for one square tetromino:

Input:

```txt
....
....
..##
..##
```

Expected solution may be normalized to:

```txt
AA
AA
```

The implementation should compare the exact formatted string, including newline policy.

Audit identity checks:

- Every input tetromino must be present in the output.
- Each tetromino must occupy exactly four cells.
- Different tetrominoes must use different uppercase letters.
- One tetromino must not be split across multiple letters.
- Empty cells must be represented only by `.`.
- Successful output must not contain spaces, debug text, prompts, or explanations.

## 7. Edge Case Tests

| Area | Edge case | Expected behavior | Test file |
| --- | --- | --- | --- |
| Parser | Empty file | Error | `internal/parser/parser_test.go` |
| Parser | Fewer than four rows | Error | `internal/parser/parser_test.go` |
| Parser | More than four rows in block | Error | `internal/parser/parser_test.go` |
| Parser | Fewer than four `#` | Error | `internal/parser/parser_test.go` |
| Parser | More than four `#` | Error | `internal/parser/parser_test.go` |
| Parser | Extra blank line inside piece | Error | `internal/parser/parser_test.go` |
| Output | Extra debug text | Test should fail | `main_test.go` |

## 8. Manual Test Inputs and Expected Outputs

Subject sample input:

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

Subject sample output:

```txt
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

Because some valid inputs may have more than one correct arrangement, tests for complex cases should verify:

- board size is minimal;
- dot count matches the official audit expectation;
- all pieces appear exactly four times;
- labels match input order;
- empty cells are `.` only;
- no invalid characters appear.

## 8.1 Official Bad Example Inputs

These examples should all produce exactly:

```txt
ERROR
```

`badexample00`:

```txt
####
...#
....
....
```

`badexample01`:

```txt
...#
..#.
.#..
#...
```

`badexample02`:

```txt
...#
...#
#...
#...
```

`badexample03`:

```txt
....
....
....
....
```

`badexample04`:

```txt
..##
....
....
##..
```

`badformat`:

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
```

## 8.2 Official Good Example Dot Counts

| Audit example | Expected dot count | Meaning |
| --- | --- | --- |
| `goodexample00` | `0` | One square tetromino should solve as a full 2 by 2 square |
| `goodexample01` | `9` | Four tetrominoes should fit in the smallest valid square with 9 empty cells |
| `goodexample02` | `4` | Eight tetrominoes should fit in the smallest valid square with 4 empty cells |
| `goodexample03` | `5` | Eleven tetrominoes should fit in the smallest valid square with 5 empty cells |
| `hardexam` | `1` | Twelve tetrominoes should fit in the smallest valid square with 1 empty cell |

These checks should be paired with validation that all tetrominoes are present and correctly labeled.

## 9. Official Audit Comparator

The task subject does not specify an official comparator. Use local tests, manual sample comparison, dot-count checks, and tetromino identity checks. If an official comparator appears later, document its command in this file and keep downloaded/generated assets out of the repository.

Performance should be checked on `goodexample02`, `goodexample03`, and `hardexam`. The solver should use a direct recursive/backtracking approach with efficient placement checks and should not rely on unnecessary file reads, network calls, sleeps, or brute-force work beyond what the search requires.

## 10. Test Coverage Rule

Every Go source file should have a matching test file in the same package where appropriate.

Examples:

```txt
main.go                       -> main_test.go
internal/input/reader.go      -> internal/input/reader_test.go
internal/parser/parser.go     -> internal/parser/parser_test.go
internal/solver/board.go      -> internal/solver/board_test.go
internal/solver/solver.go     -> internal/solver/solver_test.go
internal/output/formatter.go  -> internal/output/formatter_test.go
```
