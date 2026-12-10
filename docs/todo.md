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

## Diagnostics on real designs

`scripts/cmp.py` compares svparse `check` with slang's default warnings and
`lint` with slang `-Weverything` on blackparrot and cva6, by source site and
by rule pair (the rule map is `RULES` in the script; `scripts/testdata/cmp`
checks it). Neither tool reports an error on either design. Measured against
slang 12.2 at v2.0.0-alpha.31:

- `latch-inferred` is wrong on cva6: 111 sites only svparse reports, nearly
  all a variable assigned under `if (CVA6Cfg.X)` and read only under the same
  constant condition (`alu.sv:330`, `branch_unit.sv:133`). The rule does not
  fold a condition that elaboration makes constant.
- Unsized constants in a concatenation (LRM 11.4.12) are not reported:
  `{'0, addr_i[...]}` in blackparrot (5 sites) and `{1, a}`. slang warns
  (`unsized-concat`); the `'0` there is one bit wide.
- A finding inside a macro is placed at the macro's definition, where slang
  places it at the use (`unused-parameter`: 107 sites agree only by name). The
  use is where an editor user can act on it.
- Policy, not bugs: svparse lints definitions that are never instantiated
  (cva6 `acc_dispatcher` ports) and reads drivers from source, while slang
  reports on the elaborated design (`unassigned-variable`: 29 blackparrot
  sites driven only in a generate branch not taken). svparse exempts names
  starting with `_`, `unused` or `dummy`; slang does not. svparse leaves
  sign mixing with a constant operand alone (slang `sign-compare`, 72 and 57
  sites, mostly loop bounds against parameters).
- slang checks svparse has no rule for, by sites: `arith-op-mismatch` (338,
  89), `case-type` (298, 64), `packed-array-conv` (270, 25), `unused-def`
  (175), `implicit-conv` (122), `unused-typedef`, `unused-wildcard-import`,
  `case-redundant-default`, `bitwise-op-mismatch`, `shift-count-overflow` (8,
  all in `BSG_COUNTONES_SYNTH`, harmless here).

### The wider corpus (ten more designs)

The designs added to `~/proj/sigilsbench` in December 2026 gave the bugs in
the roadmap's "Bugs from the wider corpus". What is left there is policy,
kept on purpose unless decided otherwise:

- svparse lints generate branches no instance takes (cvw: case-no-default and
  latch-inferred under `else if (P.FPSIZES == 4)`, which rv64gc does not
  take; ibex: an error for a type from a package the build leaves out, in a
  branch the configuration does not select).
- svparse exempts `unused_*` names (lowRISC convention); slang reports them
  (ibex: 154 unused-signal sites).
- slang reports unused parameters declared at `$unit` scope (scr1 includes
  `scr1_arch_description.svh` into every file: 257 sites); svparse does not.
  A candidate to follow, since a header of unused parameters is noise in
  every file that includes it either way.
- slang rejects `$get_initial_random_seed` (an extension, tvip-axi) and a
  public override of a protected virtual method (tue `tue_test.svh:22`);
  svparse accepts both. Check LRM 8.20 for the second.

## Speed

`scripts/bench.py` times `check` against slang's defaults and `lint` against
slang `-Weverything`; `--profile DIR` saves CPU and memory profiles (in
separate runs). At v2.0.0-alpha.31 on an M-series Mac:

| | check | lint |
|---|---|---|
| blackparrot | 0.73 s vs 0.30 s (2.5x), 824 MB vs 425 MB | 1.49 s vs 0.54 s (2.8x) |
| cva6 | 0.43 s vs 0.06 s (7.1x), 166 MB vs 128 MB | 0.60 s vs 0.07 s (9.2x) |

- `overlapping-drivers` takes 510 ms of the 750 ms lint stage on blackparrot,
  for 2 findings. The width rules take about 120 ms each there and 95 ms each
  on cva6 (each rule timed alone with `--config`).
- Constant functions are evaluated again for every call: cva6 runs 7,930
  (`build_config` 147 times from one call site, `maximum` 2,760); this is the
  224 MB of `svint` allocation and most of `CheckNames`. A constant function
  has no side effects (LRM 13.4.3), so results can be cached by arguments.
- The heap growing (`madvise`, 15 to 30% of CPU) costs more than collection:
  `GOGC=off` saves only 5 to 10%. Allocation volume is the lever; the
  preprocessor is 60% of blackparrot's 1.8 GB (`collectLogicalLine` 357 MB),
  `perf/preprocessor-include-cache` in the roadmap.
