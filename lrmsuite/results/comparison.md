# LRM suite: comparison of the tools

The suite is 1,988 hand-written tests covering all 984 applicable clauses of
IEEE 1800-2023, each with at least one dedicated test (one that cites at most
two clauses). Each test says whether a conforming tool must accept it
(`expect: pass`) or report an error (`expect: error`, on the line named by
`error-line:`). Run on svparse `devel` at 23429ce with slang 12.2.0, Verilator
5.052, svlint 0.9.5 and the v0/v1 parser (svparse0). Per-test verdicts are in
`results/<tool>.tsv`, the per-chapter table is `results/matrix.md`.

## Totals

| Tool | Agrees with the LRM | Rate | False-reject | False-accept | Wrong error | Crash |
|---|---:|---:|---:|---:|---:|---:|
| svparse2 | 1,988 | 100.0% | 0 | 0 | 0 | 0 |
| slang | 1,971 | 99.1% | 8 | 9 | 0 | 0 |
| verilator | 1,598 | 80.4% | 212 | 171 | 6 | 1 |
| svlint | 1,412 | 71.0% | 34 | 542 | 0 | 0 |
| svparse0 | 784 | 39.4% | 286 | 626 | 292 | 0 |

False-reject: the tool reports an error on legal code. False-accept: it
accepts code the LRM says is illegal. Wrong error: it rejects an illegal file,
but on none of the lines where the error is (so for some other reason); only
svparse2 and slang report every error with a line, and a tool that gives none
is not held to it. Crash includes a timeout.

## What the numbers mean

- **svparse2** passes every test and has an empty baseline. It was fixed
  against this suite, so it is the measure it was tuned to; the suite does not
  show how it fares on code outside it. That is covered separately by the 13
  real designs, whose output is unchanged by every fix. 91 of its passes rest
  on elaboration-time checks that were each confirmed to fail when negated.
- **slang** is the closest. Every disagreement has a ruling against the LRM
  text in `baseline/slang.txt`. Its false-rejects are:
  - 7.9.4 to 7.9.7, the associative array traversal methods in a constant
    function, which 13.4.3 allows for any built-in method on the function's
    own variables;
  - 7.11 and 7.4.5, a constant index or dimension out of range, which the LRM
    makes a read of the default value, not an error;
  - 36.3 and 36.5, user-defined system tasks and functions (PLI).

  Its nine false-accepts are lenient checks (an alias of a single net, an
  unsized constant in a concatenation, an empty randcase, too many foreach
  variables, a bins count that is not constant, `define with no name, ifnone
  on an edge path, a decimal x with digits, a trireg strength over 250).
- **verilator** is a simulator, so it rejects a good deal of valid code it does
  not support (212 false-rejects: chapter 6 and 16 25 each, Annex A 23,
  chapter 7 21, Annex D 13) and accepts 171 illegal cases (chapters 6, 23, 9, 8
  and 11 most). One test, 8.13 (an `extends` cycle), hits the timeout.
- **svlint** is a style linter with a parser, not a checker, so it accepts most
  semantic errors (542 false-accepts, 80 in chapter 6, 57 in chapter 8, 52 in
  chapter 23, 43 in chapter 7). Its parse errors are right: 34 false-rejects.
- **svparse0** (the v0/v1 parser) is syntax only. Its 626 false-accepts are
  the semantic tests it cannot see, and its 286 false-rejects are grammar it
  does not cover (chapter 6 73, chapter 11 37, chapter 7 31). Most of its
  wrong errors (208) are in Annex B: it rejects a keyword used as an
  identifier, but not on that line.

## By chapter

Tests each tool agrees with the LRM on. Chapters where a tool is not at the
chapter total are marked in the full table in `matrix.md`; the largest gaps:

| Chapter | Tests | svparse2 | slang | verilator | svlint | svparse0 |
|---|---:|---:|---:|---:|---:|---:|
| 6 Data types | 199 | 199 | 199 | 157 | 115 | 38 |
| 7 Aggregate data types | 109 | 109 | 103 | 78 | 64 | 33 |
| 8 Classes | 114 | 114 | 114 | 94 | 57 | 47 |
| 23 Modules and hierarchy | 97 | 97 | 97 | 73 | 45 | 35 |
| 16 Assertions | 90 | 90 | 90 | 65 | 70 | 54 |
| 18 Constrained random | 88 | 88 | 86 | 76 | 54 | 40 |
| 15 Interprocess communication | 33 | 33 | 33 | 18 | 19 | 20 |
| A Formal syntax | 84 | 84 | 84 | 61 | 81 | 62 |
| Total | 1,988 | 1,988 | 1,971 | 1,598 | 1,412 | 784 |

## Caveats

- The expected verdicts are a reading of the LRM, checked against slang and
  Verilator while writing each test. Where the LRM and slang disagree the test
  follows the LRM, and the disagreement has a ruling in `baseline/slang.txt`.
- One test per behaviour is a coverage measure, not a weighting of how common
  each construct is in real code.
- Many checks of runtime behaviour (mailboxes, semaphores, events) sit in
  `initial` blocks, which only a simulator runs; for the other tools those
  tests show only that the code is accepted.
- svparse2 stays lenient on one point on purpose: `'0` and `'1` in a
  concatenation are a warning (11.4.12), because real designs use them.
- Unknown `$` system tasks are not errors in svparse2 (PLI, 36.3), which is
  what slang rejects.
