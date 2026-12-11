# LRM test suite

Hand-written tests, one file per idea, each tied to the clause of IEEE
1800-2023 it checks, run through every parser we can reach: svparse v2
(`svparse2`), the v0/v1 module (`svparse0`), slang, Verilator and svlint.
The aim is to cover everything the LRM says about what source text is legal
and what it means at elaboration time. `clauses.txt` lists every clause
(about 1,700, from the headings); `lrmsuite coverage` shows which have a test.

The tests are original. They are not copied from the LRM.

## A test

`tests/ch<N>/<clause>-<slug>.sv`, starting with comment lines:

```
// lrm: 5.7.1 5.7      clauses checked (at least one, from clauses.txt)
// expect: pass        a conforming tool accepts it and every check holds
// expect: error       a conforming tool rejects it
// kind: syntax        (error only) illegal grammar; or "semantic": legal
//                     grammar, illegal by the rules of the clause
// top: name           optional, the top module
// define: NAME=VALUE  optional, repeatable
```

Semantic expectations are written into the file as elaboration-time checks,
`if (A != 5) $error("...");` at module level (LRM 20.11), so a tool that
evaluates the design fails the test when its answer differs. One test is
one conclusion: a negative test holds exactly one error.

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
go run ./cmd/lrmsuite check -tool svparse2  fail if it differs from baseline/svparse2.txt
go run ./cmd/lrmsuite coverage [-missing]   clause coverage
go run ./cmd/lrmsuite matrix                results/matrix.md
```

A tool that is not installed is skipped. A verdict is `ok`, `false-reject`
(a legal file is rejected), `false-accept` (an illegal one is accepted) or
`crash` (killed, panicked or timed out).

## Baselines

`baseline/svparse2.txt` lists where svparse2 still differs from the LRM, each
with its reason. It may only get shorter: a fix removes its line. The other
tools are reported on in `results/` and are not held to a baseline.
`svparse0` only reads declarations, so it rejects or ignores much of what the
suite checks; its column shows how much of the language it covers.
