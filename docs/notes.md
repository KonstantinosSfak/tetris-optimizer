# Notes — tetris-optimizer

## 1. Core Idea

Read tetrominoes from a file, validate each one, label them in order, and place them into the smallest square possible. If anything is invalid, print `ERROR`.

## 2. Important Concepts

- A tetromino is made of exactly four connected `#` cells.
- Each input piece is written in a 4 by 4 grid.
- Empty cells are `.`.
- Pieces are labeled by input order: `A`, `B`, `C`, and so on.
- The solver should try a square size, search for a placement, and grow the square when needed.

## 3. Input Rules

Valid example:

```txt
#...
#...
#...
#...

....
....
..##
..##
```

Each tetromino block:

- has exactly four lines;
- each line has exactly four characters;
- uses only `.` and `#`;
- contains exactly four `#`;
- has connected `#` cells.

## 4. Parsing Rules

- Preserve input order.
- Split blocks carefully by blank lines.
- Do not silently accept extra malformed lines.
- Validate before solving.
- Normalize each piece so its top-left occupied coordinate becomes the origin for that piece.

## 5. Core Logic Rules

- Calculate the smallest possible starting square size from total occupied cells.
- Try to place pieces in order.
- If a piece cannot be placed, backtrack.
- If no arrangement works for the current square size, increase the size and try again.
- Do not hardcode sample answers.
- The audit checks dot counts for official examples, but the solver must still prove a valid placement of every tetromino.
- Keep placement checks efficient enough for the hard audit example.

## 6. Required Formulas

The task does not provide mathematical formulas, but the solver needs one simple lower-bound calculation:

```txt
minimum area = number of tetrominoes * 4
starting square size = smallest integer size where size * size >= minimum area
```

This is not enough to guarantee a solution, but it avoids trying impossibly small boards.

## 7. Output Formatting Rules

Success output:

- one board row per line;
- uppercase letters for placed pieces;
- `.` for empty cells;
- no extra debug text;
- final newline should be consistent with normal CLI output.
- no spaces or prompts;
- each tetromino appears as exactly four cells with one unique uppercase letter;
- different tetrominoes use different uppercase letters.

Error output:

```txt
ERROR
```

## 8. Decimal Precision Rules

This project does not use decimal output.

## 9. Edge Cases

- Missing argument.
- Too many arguments.
- File cannot be opened.
- Empty file.
- Missing blank line between blocks.
- Extra blank line inside a block.
- Row has wrong length.
- Invalid character.
- Wrong number of `#` cells.
- Disconnected shape.
- Valid pieces that require empty spaces in the final square.
- Output has extra spaces or missing newlines.

## 10. Common Mistakes

- Putting all logic in `main.go`.
- Treating any four `#` cells as valid without checking connectedness.
- Losing input order when labeling pieces.
- Passing the dot-count audit while accidentally losing or merging tetrominoes.
- Printing debug output during successful runs.
- Accepting malformed files too loosely.
- Returning a square that works but is not the smallest.
- Forgetting tests for invalid inputs.
- Using external packages when the audit allows only standard Go packages.
- Making the recursive search much slower than needed by copying too much board state or retrying impossible placements.

## 11. Implementation Reminders

- Keep file reading separate from parsing.
- Keep parsing separate from solving.
- Keep solver output separate from formatting.
- Use errors for expected invalid states.
- Prefer small helper functions.
- Comment exported or non-obvious functions.
- Test with exact string comparisons for output.

## 12. Official Audit Reminders

The task subject does not mention an official audit comparator, but the audit session includes official example cases from the 01-edu public repository. Prepare for manual audit by having clear tests, clear package boundaries, and simple commands.

Expected audit results:

| Case | Expected result |
| --- | --- |
| `badexample00` | `ERROR` |
| `badexample01` | `ERROR` |
| `badexample02` | `ERROR` |
| `badexample03` | `ERROR` |
| `badexample04` | `ERROR` |
| `badformat` | `ERROR` |
| `goodexample00` | `0` dots |
| `goodexample01` | `9` dots |
| `goodexample02` | `4` dots |
| `goodexample03` | `5` dots |
| `hardexam` | `1` dot |

Audit review questions to prepare for:

- Are only standard Go packages used?
- Are all tetrominoes from the test file present in the output?
- Do different characters correspond to different tetrominoes?
- Does one tetromino use only one character?
- Does the program run quickly and effectively?
- Are there test files?
- Do tests check valid examples, bad examples, parser errors, solver behavior, and output formatting?
- Does the code obey Go good practices?

Do not commit local binaries, zip files, temporary samples, or downloaded audit assets.

Recommended `.gitignore` patterns:

```txt
bin/
tmp/
*.zip
sample.txt
```

Only add a `.gitignore` if requested or when starting implementation.

## 13. Review Checklist

- Does the root folder stay clean?
- Are all detailed docs inside `docs/`?
- Does every `.go` file have a matching `_test.go` file where appropriate?
- Do package tests cover `docs/golden_tests.md`?
- Does parsing preserve input order?
- Are invalid inputs handled safely?
- Do all official bad examples print `ERROR`?
- Do official good examples match their expected dot counts?
- Does each tetromino appear exactly once as one unique label?
- Are only standard Go packages used?
- Does the hard example run within a reasonable audit time?
- Does successful output contain exactly what the subject requires?
- Are downloaded/generated audit assets absent from the final project?
- Does `README.md` explain how to test the program?
