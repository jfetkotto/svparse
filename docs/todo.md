# TODO: known gaps against slang

Found by comparing svparse with slang 12.2 on mutated and damaged files. Each
item is a real difference that has not been fixed. Cases where slang rejects
code the LRM allows are not listed here; see "Known differences" in
`v2/README.md`.

## Semantic checks not done

- Hierarchical names inside `$bits` and `$size`. slang rejects them; the LRM
  forbids them only in `type()` (6.23), which svparse now reports. Decide
  whether to follow slang.
- Nonblocking assignment to an element of a dynamic array held in an automatic
  variable (10.4.2). Needs variable lifetime, which is not tracked.
- Argument types of system functions beyond the numeric math and file
  functions.
- Argument types of built-in methods, for example `q.push_back(4)` on a queue
  of events, or `s.putc(null, ...)`.
- Member access on type names and `process` (`s.a` where `s` is a typedef,
  `p.zz` on a `process`), and `item.zz` in iterator `with` clauses.
- Unknown members of `std::` and of some other packages.
- Operand checks (`null`, `chandle`, `event`) outside assignments and
  conditions.

## Syntax misses

About 28 damaged-file cases still pass `svparse check` silently where slang
rejects them, for example `super.new( , default)`, `extends c(default)`, `new`
shallow copy with a type, and a missing `;` after `@(...) (valid, x = in) ##4`.
Rerun `cmp/mut.py` style comparisons before picking these up.

## Deliberately not changed

- Constant index out of bounds is not an LRM error, so it is accepted.
- A top-level module with a `ref` port is an error as in slang, which may be
  noisy in an editor holding a partial design. It could become a warning.

## Speed

`scripts/bench.py` compares `check` (or `lint`) with slang 12.2 on the
blackparrot and cva6 copies in `~/proj/sigilsbench`. On an M-series Mac svparse
is about 7.7x slower on both (blackparrot 2.3 s against 0.29 s, 1.6 GB against
0.42 GB; cva6 0.46 s against 0.06 s). `svparse check --timings` gives the stage
times and `--cpuprofile`/`--memprofile` the profiles.

Elaboration is the cost: 2.0 s of the 2.3 s on blackparrot, which builds 197,668
nodes from about 1,800 distinct (module, parameters) pairs, spending about 12 us
and 4 KB retained per node. Parsing is parallel and takes 0.1 s, as slang's
`--parse-only` does. Garbage collection is not the cause (`GOGC=off` changes the
wall time by under 10%); heap growth costs on macOS because the runtime calls
`madvise` for every new span, so cutting allocation helps there too. The fix is
to elaborate each distinct specialization once and to reuse it across edits, in
that order (see "Speed against slang" in the roadmap).
