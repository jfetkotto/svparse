# Agent instructions

These rules apply to every coding agent and contributor working in this
repository. What is left to do is tracked in
[docs/roadmap.md](docs/roadmap.md): read it at the start of every session, take
the next unchecked item, and tick it off when it merges.

## Git commits

Never add a `Co-Authored-By: Claude ...` trailer (or any other AI-attribution
line, such as "Generated with ...") to commit messages or pull request
descriptions. End the commit message after its last content line.

## Commit messages

Keep commit messages short: a concise, accurate subject line plus at most
1-3 sentences in the body stating what changed. Do not include root-cause
narratives, symptom walkthroughs, or alternatives-considered discussion.

## Branches

Never commit directly to `main` or `devel`. Do each change on its own branch
cut from `devel` and named for the kind of change (`feature/<slug>`,
`bugfix/<slug>`, `perf/<slug>`, `ci/<slug>`, `chore/<slug>`), then merge it
into `devel` with a merge commit (`git merge --no-ff`) once it is ready. One
roadmap item per branch. `main` holds released code only: it receives merges
from `devel` at a release, which is then tagged.

## Module

The repository is one Go module, `github.com/jfetkotto/svparse/v2`, at the
root; `lrmsuite/` is a separate module that tests it. Releases are tagged
`v2.x.y`.

Packages that other modules import sit at the top level and everything else
goes under `internal/`, as the Go module layout guidance has it; there is no
`pkg/`.

## Writing style

Never use the em-dash character in any output: prose, docs, commit messages,
code comments, all of it. Use a comma, colon, parentheses, or split into two
sentences instead.

Doc comments explain why, not just what, and cite the IEEE 1800-2023 clause
(e.g. "LRM 23.2.2.3") a construct comes from. Annex A's BNF is the grammar
reference for every parser change.

## Invariants (never regress these)

- No public entry point panics, on any input. Every new entry point gets a
  fuzz test in the style of `parser.FuzzParseNeverPanics`.
- Error tolerance: a malformed construct is recorded as an error and
  recovery happens at the smallest enclosing unit (expression, statement,
  item, declaration). An unclosed block must not swallow the rest of the
  file, and a missing `;` must not eat the next declaration.
  sigils parses files while they are being typed. `parser/recovery_test.go`
  counts how often damage spreads; its limits may only go down. A new
  construct that scans for a closing token must stop at the next unit, and
  its unfinished forms belong in that test.
- Positions are UTF-16 columns; a declaration with no body spans its name
  (`namePosition`/`endOfName` in `parser/parser.go`), never a zero-width or
  backwards range.
- Every diagnostic states the IEEE 1800-2023 clause of its rule, for a reader
  to look up: the `Clause` field (or `lint.Rule.Clause`), never the message
  text. Cite the clause that states the rule, read from the LRM, and leave it
  empty only for a limit of this tool. `diag.TestEveryDiagnosticCitesAClause`
  holds the form of this and `lrmsuite clauses` the choice.
- Compatibility: sigils consumes `ast`/`parser`/`preprocessor`. Evolve in
  place: add new fields and node types beside existing ones.

## Concurrent Model

sigils answers requests from the same `sema.Model` its diagnostics pass is
using, so a Model is safe to read from several goroutines once
`Compilation.Model` has returned it (the contract is in
`sema/concurrent.go`). Not safe: `Compilation.AddFile` while the Model is
in use, and sharing an `Instance` or `Env`. Results already worked out are
read in parallel; a missing one is computed by one goroutine at a time and
published only when everything it needs is complete.

Every change to `sema`, and to anything that reads a Model, must keep to this:

- A lazily filled map in `typeCache` is read with `cached`, and written only
  as: `defer b.claim(tc)()`, look again, then `keep`. A new map also goes in
  `publish` and gets a selector. `keep` panics without a claim; a direct map
  write is a data race that nothing catches until `-race` sees it.
- Cycle detection uses `tc.working()`, never `tc.busy` directly.
- Lazy state outside `typeCache` has its own lock or is a `sync.Map` (see
  `pkgParams`, `iterMu`, `madeMu`, `upMu`). Never save, swap and restore a
  field of Model.
- What is published is immutable: do not change a Type, Scope or bound
  expression after the claim that made it ends.
- The claim is not reentrant. A binder made during resolution copies
  `building` and `quiet`, and nothing holding a claim calls an exported Model
  method. Claim no more than the cache needs (see `bindActuals`).
- Several goroutines binding under one elaborated design's environments each
  use their own `sema.EnvForks` (as the lint lanes do), never the nodes'
  `Env`s themselves: a fork reads its original's cache and writes only its
  own, so an original must no longer be written by anyone once forked.
- Code that only asks (hover, navigation, lint) uses `Query`, `QueryAssign`
  or `Instance.Query`, never `Bind` or `BindAssign`: those record upward
  references, which would make what is reported depend on what was asked.
- A diagnostic raised while filling the cache reaches only the caller that
  filled it. A check must find what it reports by looking itself.

Test with `go test -race ./internal/driver -run 'SharedModel|QueriesBefore'
-count=20`, and add whatever new lazy state a change introduces to the source
that `TestSharedModel` builds, or the race detector never reaches it.

## Baselines

`testdata/sv-tests-baseline.txt` (and the conformance baseline once it
exists) only change on purpose. Every entry carries a reason; removing one
means a fix landed with its own tests. Never regenerate a baseline wholesale.

`testdata/slang-tests-baseline.txt` lists every line where svparse and slang
disagree on the snippets from slang's unit tests (see
`testdata/slang-tests/README.md`). A fix removes its entries.

`testdata/invariants-baseline.txt` lists where the corpus still shows a
token dropped from the tree or skipped without a diagnostic
(`parser.TestInvariants`). It may only get shorter.

A parsing change also needs its tree checked, not only the absence of errors:
add a case to `testdata/grammar/`, run `go test ./parser -run GrammarTrees
-update-grammar`, and read the difference in the `.tree` file before
committing it. Pair every newly accepted form with the broken forms that must
still be reported (`parser/negative_test.go`).

## LRM suite

`lrmsuite/` holds hand-written tests tied to LRM clauses, run through every
parser we can reach. A change that fixes a case in `lrmsuite/baseline/svparse2.txt`
removes its line; `cd lrmsuite && go run ./cmd/lrmsuite check -tool svparse2,slang`
must pass before merging. A new construct gets a test there too, with its
clause cited and, for a negative test, the `error-line:` of its error. A test
is never changed to match svparse2: when svparse2 and the LRM disagree, the
test follows the LRM text and the gap goes in the svparse2 baseline. A new
slang disagreement is a prompt to re-read the clause, and gets a ruling in
`baseline/slang.txt`. `go run ./cmd/lrmsuite clauses` must pass too: it
compares the clause svparse cites on each negative test's `error-line` with
the test's `lrm:` header. Fix the cited clause, or list the difference in
`baseline/clauses-cited.txt` with why the cited one stands.

## Before merging

Run what CI runs:

```sh
go build ./... && go vet ./... && go mod tidy -diff && go test ./... -race && test -z "$(gofmt -l .)"
```

Also run the sibling sigils checkout's tests against this tree (it uses a
local `go.work` pointing here) to catch API breaks early.
