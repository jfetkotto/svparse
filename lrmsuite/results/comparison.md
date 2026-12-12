# LRM suite: comparison of the tools

The suite is 1,713 hand-written tests, one or more per clause of IEEE 1800-2023
(all 984 clauses are covered). Each test says whether a conforming tool must
accept it (`expect: pass`) or report an error (`expect: error`). Run on svparse
`devel` at 2a4f111 with slang 12.2.0, Verilator 5.052, svlint 0.9.5 and the
v0/v1 parser (svparse0). Per-test verdicts are in `results/<tool>.tsv`, the
per-chapter table is `results/matrix.md`.

## Totals

| Tool | Agrees with the LRM | Rate | False-reject | False-accept | Crash |
|---|---:|---:|---:|---:|---:|
| svparse2 | 1,713 | 100.0% | 0 | 0 | 0 |
| slang | 1,696 | 99.0% | 4 | 13 | 0 |
| verilator | 1,419 | 82.8% | 124 | 169 | 1 |
| svlint | 1,145 | 66.8% | 22 | 546 | 0 |
| svparse0 | 886 | 51.7% | 199 | 628 | 0 |

False-reject: the tool reports an error on legal code. False-accept: it
accepts code the LRM says is illegal. Crash includes a timeout.

## What the numbers mean

- **svparse2** passes every test and has an empty baseline. It was fixed
  against this suite, so it is the measure it was tuned to; the suite does not
  show how it fares on code outside it. That is covered separately by the 13
  real designs, whose output is unchanged by every fix.
- **slang** is the closest. Its false-accepts are mostly chapter 18 (3), and
  it treats a few things as warnings that the LRM calls errors. Its four
  false-rejects are:
  - 23.5 an `extern module` with `.*`;
  - 36.3 a user-defined system task (PLI);
  - 7.11 and 7.4.5 a constant index out of range, which the LRM makes a read
    of `x` or a no-op write (7.4.6), not an error.
- **verilator** is a simulator, so it rejects a good deal of valid code it does
  not support (124 false-rejects: chapter 16 assertions 19, Annex A 14,
  chapter 6 14, chapter 28 6) and accepts 169 illegal cases (chapter 6, 23, 8
  and 18 most). One test, 8.13 (an `extends` cycle), hits the timeout.
- **svlint** is a style linter with a parser, not a checker, so it accepts most
  semantic errors (546 false-accepts, 80 in chapter 6, 57 in chapter 8, 52 in
  chapter 23, 43 in chapter 7). Its parse errors are right: 22 false-rejects.
- **svparse0** (the v0/v1 parser) is syntax only. Its 628 false-accepts are
  the semantic tests it cannot see, and its 199 false-rejects are grammar it
  does not cover (chapter 6 52, chapter 11 29, chapter 5 19).

## By chapter

Tests each tool agrees with the LRM on. Chapters where a tool is not at the
chapter total are marked in the full table in `matrix.md`; the largest gaps:

| Chapter | Tests | svparse2 | slang | verilator | svlint | svparse0 |
|---|---:|---:|---:|---:|---:|---:|
| 6 Data types | 179 | 179 | 179 | 148 | 98 | 51 |
| 8 Classes | 109 | 109 | 109 | 92 | 52 | 46 |
| 23 Modules and hierarchy | 93 | 93 | 92 | 72 | 41 | 36 |
| 7 Aggregate data types | 95 | 95 | 93 | 82 | 50 | 45 |
| 18 Constrained random | 77 | 77 | 74 | 64 | 42 | 32 |
| 16 Assertions | 77 | 77 | 76 | 58 | 56 | 41 |
| 15 Interprocess communication | 21 | 21 | 21 | 10 | 7 | 9 |
| 13 Tasks and functions | 56 | 56 | 56 | 54 | 26 | 21 |
| Total | 1,713 | 1,713 | 1,696 | 1,419 | 1,145 | 886 |

## Caveats

- The expected verdicts are my reading of the LRM, checked against slang and
  Verilator while writing each test. Where the LRM and slang disagree (the
  out-of-range index) the test follows the LRM.
- One test per behaviour is a coverage measure, not a weighting of how common
  each construct is in real code.
- svparse2 stays lenient on one point on purpose: `'0` and `'1` in a
  concatenation are a warning (11.4.12), because real designs use them.
- Unknown `$` system tasks are not errors in svparse2 (PLI, 36.3), which
  is the test slang rejects.
