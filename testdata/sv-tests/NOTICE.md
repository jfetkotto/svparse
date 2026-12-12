# Vendored from chipsalliance/sv-tests

The `.sv` files under this directory are copied, unmodified, from
[chipsalliance/sv-tests](https://github.com/chipsalliance/sv-tests)
(ISC license), a test suite designed to check tool compliance with the
SystemVerilog standard.

- **Source commit:** `d8906a62b81b514f6c005242fe7d889e4d5ed9bc` (2026-12-05)
- **License:** ISC (see below) - each vendored file also carries its own
  copyright/license header, unmodified, satisfying the notice-preservation
  requirement per file.
- **Selection:** three tiers, all from the source commit.
  - *Declaration-grade core* (388 files): every single-file test under
    `tests/chapter-{5,6,7,8,13,22,23,24,25,26}/` (lexical conventions, data
    types, aggregate types, classes, tasks/functions, compiler directives,
    modules, programs, interfaces, packages). `parser/corpus_test.go` checks
    these against `testdata/sv-tests-baseline.txt` by exact error count.
  - *Full-front-end set*: every test under `tests/chapter-{9,10,11,12,14,15,16,18,20,21}/`
    (procedural code, operators and expressions, assertions, randomization,
    system tasks and functions) and `tests/generic/`, vendored as the
    conformance target for growing svparse into a full front end (see
    `docs/roadmap.md`). The source commit has no other chapter directories.
    These are exercised by the conformance harness, not by the count baseline.
  - *Generated* (554 files, under `generated/`): the output, unmodified, of
    upstream's `generators/template_generator` run over
    `conf/generators/templates/*.json` at the source commit (keywords,
    operators, nets, encapsulation, ...). Upstream generates these at build
    time rather than committing them; the generated files carry no header of
    their own and are covered by the ISC licence below. The `uvm_classes_*`
    outputs are left out, since they need the UVM library. Also exercised by
    the conformance harness.

  The multi-file `uvm`/`testbenches` directories and the top-level
  `sanity.sv` are not vendored. This is a one-time snapshot, not fetched at
  build/test time.

The core tier is used by `svparse/parser`'s corpus tests
(`corpus_test.go`) to validate the parser against real, spec-representative
SystemVerilog, as a complement to its existing fuzz testing.

## sv-tests license (ISC)

```
Copyright (C) 2020 The Symbiflow Authors

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```
