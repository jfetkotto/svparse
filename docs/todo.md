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

`check` on blackparrot takes about 2.7s against slang's 0.3s. Most of it is
garbage collection during elaboration (`newEnv`, parameter evaluation, constant
values). A real gain needs elaboration to allocate less per instance.
