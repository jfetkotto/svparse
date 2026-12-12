# LRM test suite

Hand-written tests, one file per idea, each tied to the clause of IEEE
1800-2023 it checks, run through every parser we can reach: svparse
(`svparse2`), slang, Verilator and svlint.
The aim is to cover everything the LRM says about what source text is legal
and what it means at elaboration time. `clauses.txt` lists every clause
(about 1,700, from the headings); `lrmsuite coverage` shows which have a test,
and which have a dedicated one: a test that cites at most two clauses, so its
verdict is about them. A clause cited only by a test listing many is just shown
to be writable alongside the others, so each clause gets a dedicated test, and
`coverage -shared` lists the ones still without.

The tests are original. They are not copied from the LRM.

## A test

`tests/ch<N>/<clause>-<slug>.sv`, named for a clause it cites or a parent of one,
starting with comment lines:

```
// lrm: 5.7.1 5.7      clauses checked (at least one, from clauses.txt)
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

## Running

From this directory (it is its own Go module, so the two svparse modules can
be used side by side):

```
go run ./cmd/lrmsuite lint                  check every header
go run ./cmd/lrmsuite run [-tool t] [-chapter N] [-v]
                                            run; writes results/<tool>.tsv
go run ./cmd/lrmsuite check -tool svparse2,slang
                                            fail if a tool differs from baseline/<tool>.txt
go run ./cmd/lrmsuite coverage [-missing|-shared]
                                            clauses cited and with a dedicated test
go run ./cmd/lrmsuite matrix                results/matrix.md
go run ./cmd/lrmsuite clauses [-v]          the clause svparse cites for each negative
                                            test against its lrm: header
```

A tool that is not installed is skipped. A verdict is `ok`, `false-reject`
(a legal file is rejected), `false-accept` (an illegal one is accepted),
`wrong-error` (an illegal file is rejected, but on none of its `error-line:`
lines) or `crash` (killed, panicked or timed out). Verilator runs with
`-Wno-fatal`, which demotes an elaboration `$error` to the USERERROR warning;
the runner counts that warning as a rejection.

## Baselines

`baseline/clauses-cited.txt` lists where the clause svparse cites for a
negative test is not one the test names (nor a clause or subclause of one),
each with why the cited one stands.

`baseline/svparse2.txt` lists where svparse2 still differs from the LRM, each
with its reason. It may only get shorter: a fix removes its line, and a test
found to be wrong is corrected and its svparse2 gap listed here, never bent to
match svparse2.

`baseline/slang.txt` lists every test slang disagrees with, each with a ruling
against the LRM text ("slang lenient", "slang strict"). slang is the
independent check on the tests: a new disagreement fails `check -tool slang`
until it has a ruling or the test is fixed. The other tools are reported on in
`results/` and are not held to a baseline.
