# Proposal: one compliance folder and one tool

Status: proposed. Nothing has moved yet.

## What there is now

| Corpus | Cases | Checked by | Expectation written as | Known differences in |
|---|---:|---|---|---|
| `lrmsuite/tests` | 2,012 | `lrmsuite check`, `lrmsuite clauses` | a `// expect:` header | `lrmsuite/baseline/*.txt` (3 files) |
| `testdata/sv-tests` | 1,569 | `internal/conformance` | sv-tests `:key:` header | `testdata/conformance-baseline.txt` |
| the same, 10 chapters | | `parser/corpus_test.go` | zero parse errors | `testdata/sv-tests-baseline.txt` (error counts) |
| the same, all | | `parser/invariants_test.go` | no token dropped | `testdata/invariants-baseline.txt` |
| `testdata/slang-tests` | 2,370 | `internal/conformance` | `expected.txt` (error lines) | `testdata/slang-tests-baseline.txt` |
| `testdata/grammar` | 6 files | `parser/grammar_test.go`, `recovery_test.go` | `.tree` files | none |
| full sv-tests checkout | opt-in | `internal/conformance` and an environment variable | sv-tests header | `testdata/external-baseline.txt` |

Seven other tests also walk `testdata/sv-tests` as sample code (one in `ast`,
two in `elab`, four in `sema`).

Problems:

- **CI does not run lrmsuite.** It is a separate module, so `go test ./...` at
  the root skips it. Only the instruction in `AGENTS.md` enforces it.
- Eight baseline files in several formats, each with its own rules.
- sv-tests is judged twice, by two baselines that can disagree.
- Robustness checks (no panic, no dropped token, stable elaboration) run over
  sv-tests only, not over the other 4,400 files.
- Corpus management is split between `scripts/slangtests.py`,
  `fetch-external.sh` and hand-written `NOTICE` files.

## Proposal

### One folder

```
compliance/
  go.mod                 module github.com/jfetkotto/svparse/v2/compliance
  README.md              how to run, how to add a test, the baseline rules
  main.go, ...           the tool
  lrm/
    clauses.txt  notapplicable.txt
  suites/
    lrm/ch9/...          our tests (today lrmsuite/tests)
    sv-tests/...         vendored, unmodified
    slang/...            vendored, with expected.txt
    grammar/...          sources and .tree files
  baseline/
    svparse.txt          every difference from every suite
    slang.txt            rulings where slang differs from the lrm suite
    clauses-cited.txt
```

### One tool

Run from `compliance/`:

```
go run . check               everything; non-zero exit on any difference from the baseline
go run . check lrm slang     only these suites
go run . run -tool slang,verilator,svlint    compare other tools
go run . explain <case>      one case: expected, got, baseline entry
go run . prune               drop baseline lines that now pass (never adds)
go run . lint                headers, clause numbers, a reason on every baseline line
go run . coverage|clauses|matrix             as lrmsuite has them
go run . update slang <checkout>             re-import slang's snippets
go run . fetch sv-tests <dir>                the full checkout, for `check sv-tests-full`
```

CI and "Before merging" become the unit tests plus one line:

```sh
go test ./... -race
(cd compliance && go run -race . check)
```

### One model

Each suite keeps its native format and gets a small loader that turns it into
the same thing:

- a **case**: files, top, defines, include directories, libraries;
- an **expectation**: accept, or reject (optionally on given lines), and
  optionally a tree;
- **clauses**, where the suite knows them.

The vendored files stay byte for byte as upstream has them.

Every case gets a verdict from one list: `ok`, `false-reject`, `false-accept`,
`wrong-line`, `wrong-tree`, `dropped-token`, `crash`. One baseline line form:

```
suite/path<TAB>verdict[ lines]<TAB>reason
```

For slang the lines are what the baseline records today (`missing=5 extra=9`).
For sv-tests, `false-reject` carries the lines too, which is stricter than the
error count it replaces.

`crash` can never be baselined. Every case of every suite is checked for panics
and timeouts. The dropped-token and determinism checks are properties that run
over any suite; the dropped-token one is slow, so it starts on the suites it
covers today.

svparse runs in process (through `internal/driver`, as `svparse check` does), so
`-race` sees it. Other tools run as subprocesses, as lrmsuite does now.

### What does not move

Unit tests and their fixtures stay beside their packages: the lint rule fixtures
in `lint/testdata`, `elab/testdata`, and the fuzz corpora (Go requires
`testdata/fuzz`). The benchmark and design comparison scripts (`bench.py`,
`cmp.py`, `tools.py`) are not compliance tests and stay in `scripts/`.

The root tests that only use sv-tests as sample code either become properties in
the tool (`ast` walk, elaboration determinism, parser never panics) or read
`../compliance/suites` (the `sema` statistics tests).

## Migration

Each step is a commit, and CI passes after each.

0. Record today's verdict for every case under every current mechanism. Every
   later step is compared with this file: a verdict may not change without a
   reason written down.
1. Create `compliance/` with the `lrm` suite (`git mv`, so history follows) and
   the ported tool. Add it to CI.
2. Move sv-tests in; merge its two baselines.
3. Move slang in; port the importer to Go.
4. Move grammar and the corpus properties in; delete the tests they replace.
5. Delete `lrmsuite/`, `internal/conformance` and the old baselines; update
   `AGENTS.md`, `README.md` and the roadmap. The issue notes that name
   `testdata/slang-tests/...` paths need the same rename.

## Decisions for you

1. **A nested module** (recommended) or a directory of the main module. Nested
   keeps the corpora out of the released module (the module zip goes from about
   3.0 MB to 1.2 MB) and can still use `internal/` packages (checked). The cost
   is that `go test ./...` at the root does not run compliance, so CI needs the
   second line above, which is the gap lrmsuite fell through.
2. **Generated results** (`lrmsuite/results/*.tsv`, `matrix.md`, 780 KB):
   recommend no longer committing them. `run` prints or writes them on demand.
   `comparison.md` is prose and moves to `docs/`.
3. **Other tools.** Recommend they stay as they are: only slang has a baseline,
   and only for the lrm suite.
4. **Overlapping cases** between suites: recommend leaving them. Removing
   duplicates would mean editing vendored corpora.
