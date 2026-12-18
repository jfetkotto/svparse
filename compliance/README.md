# Compliance

Everything that checks svparse against IEEE 1800-2023 is here, run by one tool.
It is a module of its own, so the suites are not part of the released module and
`go test ./...` at the root does not run it.

Run from this directory:

```
go run . verify                 every suite; fails on any difference from the baselines
go run . verify lrm/ch9 slang   only these suites, directories or cases
go run . explain <case>         one case: what was expected and what was reported
go run . prune                  remove baseline lines of cases that now pass (never adds)
go run . lint                   check the headers of the lrm suite
go run . clauses [-v]           the clause svparse cites for each negative lrm test
go run . coverage [-missing|-shared]
                                LRM clauses cited and with a dedicated test
go run . run [-tool t] [-v]     compare svparse, slang, Verilator and svlint on lrm
go run . matrix                 results/matrix.md from the last run
go run . update grammar         rewrite the expected trees
go run . update slang <dir>     import a slang checkout's unit tests again
go run . fetch sv-tests <dir>   a full sv-tests checkout, with UVM and real cores
go run . verify -full <dir> sv-tests-full
go run . survey <dir>           name the tokens the parser drops in other sources
```

CI runs `go run -race . verify`. slang is checked when it is installed, which it
is not in CI, so run `verify` here before merging.

## Suites

| Suite | What it is | A case passes when |
|---|---|---|
| `lrm` | our tests, one idea a file, tied to LRM clauses | it does what its header says |
| `sv-tests` | [chipsalliance/sv-tests](https://github.com/chipsalliance/sv-tests), vendored unmodified (`NOTICE.md`) | it is accepted or rejected as its header says |
| `slang` | the sources in slang's unit tests (`README.md`) | errors are on the lines slang reports |
| `grammar` | forms from each part of Annex A | it parses and the tree matches `.tree` |

Every case is also analysed and linted in a worker process, so a panic or a hang
names the case. A case may elaborate at most 100,000 instances and generate
blocks (svparse allows a million): some `slang` cases are meant to run into the
limit, and at a million each costs 2 GB. Every declaration must end at or after its start. The `sv-tests`
files must also drop no token from the tree and skip none without an error, and
those of the declaration chapters are held to the number of errors lexing and
parsing report.

`lrm/clauses.txt` lists every clause (from the headings) and
`lrm/notapplicable.txt` those no source test can cover.

## Baselines

A baseline lists the known differences, one a line:

```
case<TAB>verdict[ detail]<TAB>reason
```

`#` starts a comment line. A verdict is `false-reject` (a legal source is
rejected), `false-accept` (an illegal one is accepted), `wrong-line` (rejected,
but not where expected), `parse-errors N` or `dropped-token`. `crash`,
`bad-span` and `wrong-tree` cannot be listed.

The check is exact in both directions: a difference that is not listed fails,
and so does a line that no longer describes one. A line goes only when a fix
lands with its own tests (`prune`), and none is added without a real reason.
Never regenerate a baseline wholesale.

- `baseline/svparse.txt`: where svparse differs, over every suite. For `slang`,
  `missing` lines only slang reports and `extra` lines only svparse reports; a
  difference is not always a svparse fault, as slang is stricter than the LRM in
  places and lenient in others.
- `baseline/slang.txt`: every `lrm` test slang disagrees with, each with a ruling
  against the LRM text. slang is the independent check on those tests.
- `baseline/clauses-cited.txt`: where the clause svparse cites for a negative
  test is not one the test names, each with why the cited one stands.

## Writing an lrm test

`suites/lrm/ch<N>/<clause>-<slug>.sv`, named for a clause it cites or a parent of one,
starting with comment lines:

```
// lrm: 5.7.1 5.7      clauses checked (at least one, from lrm/clauses.txt)
// expect: pass        a conforming tool accepts it and every check holds
// expect: error       a conforming tool rejects it
// kind: syntax        (error only) illegal grammar; or "semantic": legal
//                     grammar, illegal by the rules of the clause
// error-line: 7       (error only) the line or lines the error belongs on
// top: name           optional, the top module
// define: NAME=VALUE  optional, repeatable
```

Semantic expectations are written into the file as elaboration-time checks,
`if (A != 5) $error("...");` at module level (LRM 20.11), so a tool that
evaluates the design fails the test when its answer differs. Checks belong at
module level: one inside `initial` only runs in simulation, so the tools here
never evaluate it (say so in the test when there is no way around it). One
test is one conclusion: a negative test holds exactly one error, and
`error-line:` names where it is. A tool that rejects the file but reports no
error on those lines is rejecting it for some other reason. For an error only
found at the next token (a missing `endcase`), list that line too; for a rule
that ties two places together (a conflict between two declarations), list
both.

The suite targets 1800-2023, so tools run in that mode (`--std 1800-2023`,
`--language 1800-2023`). When the LRM and a tool disagree, the LRM wins; when
the LRM is unclear, say so in the test's comment and keep the case out.

The tests are original: they are not copied from the LRM. The aim is to cover
everything the LRM says about what source text is legal and what it means at
elaboration time. A clause cited only by a test listing many is just shown to be
writable alongside the others, so each clause gets a dedicated test: one that
cites at most two.

A test is never changed to match svparse: when svparse and the LRM disagree, the
test follows the LRM text and the gap goes in the baseline.

A verdict of another tool is judged the same way. Verilator runs with
`-Wno-fatal`, which demotes an elaboration `$error` to the USERERROR warning;
the runner counts that warning as a rejection.
