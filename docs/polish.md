# Polish Checklist - tetris-optimizer

Last updated: 2026-07-01

This file tracks optional polish work before final audit submission. These items
should not add new features or change the subject requirements. The goal is to
make the existing project easier to audit, safer with real input files, and
cleaner to submit.

## Rules For Polish

- Do not add flags, prompts, colors, debug output, or auto-created input files.
- Do not use external packages.
- Do not change the expected CLI behavior.
- Keep `main.go` as a coordinator only.
- Keep temporary audit files out of submission.
- Run tests after every behavior change.

## 1. Verify Final Newline Handling

Many real text files end with a final newline. The parser should accept a valid
input file that ends immediately after the final row or with one normal final
newline.

Manual check:

```bash
printf '%s\n' '....' '.##.' '.##.' '....' > sample.txt
go run . sample.txt
```

Expected output:

```txt
AA
AA
```

If this prints `ERROR`, review `internal/parser.ParsePieces`. The parser should
not confuse one normal final newline with an extra blank tetromino block.

Keep strict rejection for truly malformed input:

- extra blank line after the final piece;
- extra blank line inside a piece;
- extra blank line between pieces;
- missing blank line between pieces.

## 2. Add Final Newline Tests

Add focused tests before changing parser behavior.

Suggested tests:

- valid one-piece input with final newline is accepted;
- valid multi-piece input with final newline is accepted;
- extra blank line after the final piece is still rejected;
- CLI valid file with final newline prints a solved board.

Run:

```bash
go test -count=1 ./internal/parser
```

Then:

```bash
go test -count=1 ./...
```

## 3. Clean Submission Files

Local audit files are useful but should not be submitted.

Current `.gitignore` should include:

```txt
tmp/
```

Consider adding `sample.txt` if it is only used for local testing:

```txt
sample.txt
```

Before submission, check:

```bash
git status --short
```

Do not commit copied audit examples, local binaries, zip files, or generated
audit assets.

## 4. Add Short Exported Comments

For audit readability, exported types and functions should have short comments.

Good candidates:

- `parser.Point`
- `parser.Piece`
- `parser.ParsePieces`
- `solver.Board`
- `solver.NewBoard`
- `solver.Solve`
- `output.FormatBoard`

Keep comments practical. Explain responsibility, not obvious code.

## 5. Confirm Hard Example Speed

The official audit uses the hard example and expects the program to finish
within the good-practices time limit.

Build once before timing:

```bash
go build -o tmp/tetris-optimizer .
time ./tmp/tetris-optimizer sample.txt
```

Then verify the hard example dot count:

```bash
./tmp/tetris-optimizer sample.txt | tr -cd '.' | wc -c
```

Expected result for `hardexam`:

```txt
1
```

If the hard example is slow, the first simple improvement is to avoid trying
obviously impossible offsets by using each piece's width and height. Do not
rewrite the full algorithm unless tests show the current search is too slow.

## 6. Final Audit Commands

Run formatting:

```bash
gofmt -w .
```

Run all tests:

```bash
go test -count=1 ./...
```

Check imports manually or with code review:

```bash
rg -n '^import|^\s+"[^"]+"' --glob '*.go'
```

Run official bad examples:

```bash
go run . tmp/audit/badexample00.txt
go run . tmp/audit/badexample01.txt
go run . tmp/audit/badexample02.txt
go run . tmp/audit/badexample03.txt
go run . tmp/audit/badexample04.txt
go run . tmp/audit/badformat.txt
```

Each must print:

```txt
ERROR
```

Run dot-count checks:

```bash
go run . tmp/audit/goodexample00.txt | tr -cd '.' | wc -c
go run . tmp/audit/goodexample01.txt | tr -cd '.' | wc -c
go run . tmp/audit/goodexample02.txt | tr -cd '.' | wc -c
go run . tmp/audit/goodexample03.txt | tr -cd '.' | wc -c
go run . tmp/audit/hardexam.txt | tr -cd '.' | wc -c
```

Expected:

```txt
goodexample00 -> 0
goodexample01 -> 9
goodexample02 -> 4
goodexample03 -> 5
hardexam      -> 1
```

Also verify label counts:

```bash
go build -o tmp/tetris-optimizer .
./tmp/tetris-optimizer tmp/audit/hardexam.txt > tmp/out.txt
grep -o '[A-Z]' tmp/out.txt | sort | uniq -c
```

For `hardexam`, each label `A` through `L` should appear exactly four times.
