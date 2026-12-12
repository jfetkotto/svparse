# Roadmap: full SystemVerilog front end

svparse is growing from a declaration-grade parser into a full front end:
complete grammar, semantic model, hierarchy elaboration, and lint. Each
checkbox is one branch. Take the next unchecked item, tick it when it merges,
and record the conformance mismatch count where relevant. If a session stops
partway through an item, leave a short "Status:" note under it.

The v2 front end lives in `v2/` (module `github.com/jfetkotto/svparse/v2`);
paths below such as `parser/` or `testdata/` are relative to it. Work merges
into `devel`; `main` holds the released v0.1.x line until a `v2.0.0` release.

## M0: Setup

- [x] sigilsv2 checkout at `~/proj/sigilsv2` building against this tree via a
      local, uncommitted `go.work`
- [x] `AGENTS.md`, `CLAUDE.md`, this roadmap
- [x] `chore/vendor-full-sv-tests`: vendor remaining sv-tests chapters at the
      NOTICE.md commit; update NOTICE.md. Only chapters 9-12, 14-16, 18, 20,
      21 and `generic` exist upstream at that commit (627 files, 1014 total).
      `parser/corpus_test.go` stays scoped to the original 387 via
      `declarationGradeChapters`.
- [x] `feature/conformance-harness`: `internal/conformance` honouring sv-tests
      metadata (`:type:`, `:should_fail_because:`, `:top_module:`,
      `:defines:`, `:incdirs:`), with `testdata/conformance-baseline.txt`.
      Raise `conformance.MaxImplemented` when a new stage lands, then fix or
      explain the entries that appear. Open question: 89 baseline entries
      only need the UVM library (tests tagged `uvm`; a git submodule upstream,
      not vendored). Vendoring it would let those files be judged for real.
- [x] `feature/ast-walk-dump`: `ast.Walk`/`ast.Inspect` and `ast.Dump`.
      New nodes must be added to `Walk` (walk.go) and `Dump` (dump.go,
      `describe`); the corpus tests in `ast/walk_corpus_test.go` fail if either
      misses one. `Node` is the wider interface (Decl plus Type, Instance, ...).

## M1: Expressions (LRM 11, Annex A.8)

- [x] `feature/expr-ast`: sealed `ast.Expr` node set incl. `BadExpr`, `TypeOrExpr`.
      37 node types in `ast/expr.go`, all in `Walk` and `Dump` (expressions dump
      inline, e.g. `(+ a (* b c))`). Only `ParamOverride.ValueExpr` exists so far;
      the other `*Expr` sibling fields arrive with `feature/expr-fields`.
      `TestEveryExprTypeIsExercised` fails if a new node lacks a test case.
      Note for the parser: operators are source text (`Op string`); `|->`,
      `|=>` and `->>` already lex.
- [x] `feature/expr-parser`: error-tolerant Pratt parser (`parser/expr.go`).
      `parser.ParseExpr(toks)` never returns nil; bad input becomes `BadExpr`.
      Also added: `ast.ExprString` (source printer), `token.Token.End()` (exact
      token end, replaces `Character+UTF16Len(Text)`), `<->` and the `8'(x)`
      size-cast tick in the lexer. Fuzzing found six real bugs (span nesting,
      CR width, raw dims, escaped identifiers, ...); the fuzz inputs live in
      `parser/testdata/fuzz` as regression seeds. Not parsed yet: `dist`
      (with `feature/constraints`), `randomize() with {...}`, `matches`/`&&&`
      (statements), SVA operators. Known limit: a chain of a million binary
      operators builds a left-nested tree that deep, so tree walks recurse
      that deeply; fine for real code.
- [x] `bugfix/lexer-spaced-based-literals`: `32 'd 1` and `'b 0` are one
      `IntLiteral` (Text keeps the spaces). Departs from LRM 5.7.1 on purpose in
      one case: a line break between the base and its digits is not joined, so a
      bare `'h` at the end of a line being typed cannot swallow the next line.
      The 11 spaced-literal spans left `knownRejectedSpans`.
- [x] `feature/expr-fields`: every raw expression span now has a parsed sibling
      (`InitialExpr`, `DefaultExpr`, `ValueExpr`, `ConnExpr`, `Dim.LeftExpr/
      RightExpr`, `Class.ExtendsArgExprs`); the raw spans stay populated. One
      pass, `fillExprs` (`parser/fill.go`), runs at the end of `Parse`.
      Expression errors are deliberately NOT reported yet (a bad span becomes a
      `BadExpr` over the whole span), so no baseline moved; surfacing them is a
      separate, deliberate change. `[*]` is `Dim.Wildcard`; a lone-name dim and a
      `parameter type` default are `TypeOrExpr`. Dimension arrays are cloned per
      owner so the tree stays a tree. `rawSpanSiblings` in `parser/fill_test.go`
      must list any new raw `[]preprocessor.Token` field. Still BadExpr in the
      corpus: `virtual x_if` type defaults (M2) and one undefined macro.
- [x] `feature/expr-diagnostics`: `Parse` now reports the errors found inside
      function and task bodies, procedural items, generate headers, SVA,
      constraints, covergroups and misc items (the former `parser.suppressed`),
      after the declaration errors and without duplicates. Real designs stay
      clean. Newly detected negatives: `11.3.6 assign_in_expr_inv`,
      `5.7.1 integers-unsized-illegal`, `5.7.2 real-constants-illegal`
      (conformance baseline entries removed). Newly baselined with reasons:
      `20.14 coverage` (tool-defined `SV_COV_*` macros) and `5.6.4 debug`
      (`__FILE__`/`__LINE__` not expanded: a preprocessor follow-up).
      Conformance 157 -> 156 (3 fixed, 2 added).
      An expression span filled by `fillExprs` that does not parse is reported
      too, after the declaration errors.

## M2: Types and declarations (Annex A.2)

- [x] `feature/inline-aggregate-types`: anonymous `struct`/`union`/`enum` as a
      variable, port, argument, return, parameter or member type. `ast.Type`
      gains `Inline` (Name is the keyword); `Union` gains `Tagged`. One shared
      body parser serves typedefs and inline use (`parseInlineAggregate`);
      `parseDataType` replaces the type+dims pairs. `ownTypes` gives each
      declarator its own copy of the aggregate and of `ParamOverrides` (it also
      fixed a latent double-visit for `cls #(8) c, d;`). Struct/enum bodies now
      stop at a missing `}` instead of swallowing the rest of the file.
      Conformance 201 -> 185: 20 fixed, 4 negatives that were only "detected"
      by the old syntax error are now honestly `undetected`.
      Known gaps: an enum member's repeat count (`C[3]`) is parsed and dropped;
      an inline aggregate is not accepted inside an expression (`$bits(struct
      ...)`); sigils hover prints only `struct name`.
- [x] `bugfix/subnode-spans`: `ParamOverride` and `PortConnection` (the only
      two affected; `Instance` and `ModportPort` were already right) now have
      real spans via `tokensSpan`. `TestEveryNodeSpanIsWellFormedAcrossTheCorpus`
      checks every node Walk reaches, not just declarations, which is how this
      escaped. Named forms stay positioned on the name alone (sigils relies on it).
- [x] `feature/class-parameterization`: `extends Base #(...)`, `extends
      pkg::Base #(...)`, `implements Pkg::I #(...)`, and an interface class's
      `extends a#(T), b#(T)` list, as `Class.ExtendsTypes`/`ImplementsTypes`
      (`[]Type`; the bare-name `Extends`/`Implements` stay for sigils). A
      parameterized class is also accepted as a port, argument, return and
      struct-member type (`parseClassTypeSuffix`), and `cls #(8)::inner_t` puts
      the class in `Type.PackageQualifier` with its overrides in the new
      `Type.QualifierOverrides`. Keyword types never take a list, so `wire
      #(5) w` is not mistaken for one. Unclosed `#(`/constructor-argument lists
      now stop at the statement's `;` (`parenGroupEnd`) instead of running on.
      Conformance 185 -> 175 (12 fixed, 2 negatives now honestly `undetected`).
      Not done: `type` parameters already worked; a chained `C#(1)::D#(2)::T`
      and an out-of-block method of a parameterized class are not handled.
- [x] `bugfix/aggregate-leftovers` (found after inline-aggregate-types):
      forward typedefs with a keyword (`typedef struct|union|enum Name;`, new
      `Typedef.ForwardKind`, now also set for `typedef class`) and `rand`/`randc`
      struct members. Conformance 175 -> 171.
- [x] `feature/nettype-interconnect-specparam`: `nettype` (new `ast.Nettype`,
      alias and `with` forms), `interconnect` nets, `specparam`
      (`Parameter.IsSpecparam`), `vectored`/`scalared`, drive/charge strengths,
      net delays (`Variable.NetQualifier`/`DriveStrength`/`Delay`), and the
      `type(expr)` data type (`Type.TypeRef`). The suffix after a net type is
      one small loop (`parseNetSuffix`) taking strength, qualifier, dimensions
      and delay in the orders LRM 6.7 allows; strength and delay are net-only,
      so `logic #5 x` stays an error. Shared delay and `type()` nodes are
      deep-copied per declarator (`cloneExpr`, reflection-based) to keep a tree.
      Conformance 171 -> 165 (8 fixed, 2 negatives now `undetected`).
      Not done: continuous-assignment delay/strength (`assign #5 ...`) is M3;
      sigils does not index `nettype` yet.
- [x] `feature/lexer-trivia`: comments are kept on request. `token.Comment`
      (text, position, `OwnLine`, `Body()`), `lexer.LexWithComments`,
      `preprocessor.PreprocessDetailed` / `Options.KeepComments` / `Result`, and
      `preprocessor.CommentIndex` (`Leading`, `Trailing`, `DocText`). A side
      list rather than a field on every token: `Token` stays small and
      untouched, and a fuzzer pins that keeping comments never changes tokens or
      errors. `OwnLine` is what separates a doc comment from a trailing one.
      Not done: parsing `// svparse: disable=<rule>` markers (that is the lint
      framework, M8), and sigils showing docs on hover (M9).

## M3: Statements and procedural code (LRM 9, 10, 12, 13)

- [x] `feature/stmt-ast`: `ast/stmt.go`, 34 node types (statements plus the
      procedural items `Initial`, `Final`, `Always`, `ContinuousAssign`, which
      are Decls). Consolidations from the plan: one `Assign` (nonblocking is
      `Op == "<="`), one `Block` for `begin` and `fork`, `Labeled` as a wrapper.
      `RawStmt` is for a construct recognised but not modeled yet (pattern
      matching `matches`, `randsequence`): tokens kept, never an error, so the
      parser can replace the skip helpers without regressing the baselines.
      `BadStmt` is a real failure. `TimingControl`/`EventTerm` model `#`, `##`,
      `@(...)`, `@*`, intra-assignment control. Walk, Dump and the
      `TestEveryStmtTypeIsExercised` guard are in. Block-local declarations and
      statements are kept in two lists (the LRM orders them), so a block that
      mixes them loses their relative order.
- [x] `feature/stmt-parser`: `parser.ParseStmt` (`parser/stmt.go`) and
      `ast.StmtString`. Not wired into function/task bodies or procedural blocks
      yet (the next two items); those still skip. A simple statement reads its
      left side at primary level, so `a <= b;` is a nonblocking assign, not a
      comparison. Block, if (else-if chains are iterative, not recursive), case,
      for (header parsed by a bounded sub-parser), foreach, loops, timing and
      event controls, wait, triggers, jumps, procedural assigns, immediate
      assertions, randcase, and block-local declarations all parse. `matches`
      patterns, `randsequence`, `expect` and concurrent assertions stay
      `RawStmt` (via the old skip helpers, errors discarded). Corpus check:
      708 of 715 `initial`/`always`/`final` blocks parse; the other 7 are four
      deliberate negative tests and three missing macros
      (`knownRejectedBlocks`). Also fixed along the way: `@(*)` lexed as an
      attribute opener; `q.find_first with (...)` without call parentheses;
      `virtual iface` as a type in an expression (new `Type.Virtual`, also set by
      the declaration parser); a pasted-macro span caveat is documented in the
      corpus test. Fuzzing found a panic at the depth limit, two printer
      disagreements, and a token-adjacency bug in `tokenSource`; all fixed with
      regression seeds.
- [x] `feature/function-task-bodies`: `Function`/`Task` gain `Decls` and `Stmts`.
      `skipBody` still finds where a body ends, so declaration boundaries and
      recovery did not move; the tokens in between are parsed by a bounded
      sub-parser (`parseSubroutineBody`), so it cannot read past `endfunction`.
      Old-style arguments declared in the body (`function f; input int a;`) become
      `Args`. Body errors are NOT reported yet: they are kept in
      `parser.suppressed` for `feature/expr-diagnostics`. Conformance unchanged
      (165). Corpus: all 377 bodies parse; the only suppressed errors are 240
      undefined `uvm_*` macros (UVM is not vendored). Added on the way: inline
      constraint blocks `randomize() with {...}` / `with (v) {...}` as an unparsed
      `ast.ConstraintBlock` (replaced when `feature/constraints` lands), and a
      `for` initialisation with several typed declarations
      (`for (int i = 0, bit c = 1; ...)`). sigils gains argument lists for
      old-style subroutines in hover and outline (see `demosv/rtl/old_style.sv`).
- [x] `feature/procedural-blocks`: `initial`, `final`, `always*` and `assign` now
      become `Initial`, `Final`, `Always`, `ContinuousAssign` nodes in
      `Container.Body` (`parser/procedural.go`). Extents still come from
      `skipProceduralConstruct`; the consumed tokens are parsed by a bounded
      sub-parser and its errors go to `parser.suppressed`. Conformance stays
      165. Concurrent assertions are still skipped (M5).

## M4: Hierarchy-level constructs (LRM 23, 25, 27, 28, 29)

- [x] `feature/generate`: `generate` regions, blocks, `if`/`else if`, `for` and
      `case` are `GenerateRegion`, `GenerateBlock`, `GenerateIf`, `GenerateFor`,
      `GenerateCase` nodes (`parser/generate.go`) instead of being flattened.
      Conditions and headers are parsed with errors suppressed; an `else`
      the skip swallowed after a bare `assign`/`always` is handed back
      (`giveBackElse`). Nesting is capped at 256. Consumers must now descend
      into these nodes: sigilsv2 branch `feature/generate-nodes` does, and
      sigils pinned to v0.1.9 is unaffected until it bumps.
- [x] `feature/primitives`: gate and switch instantiations become
      `GateInstantiation`/`GateInstance` (strength, delay, optional names,
      arrays, terminals as expressions) and `primitive ... endprimitive`
      becomes `UDP` with `UDPRow` table entries (`parser/primitives.go`).
      UDPs used to produce a cascade of syntax errors; they now parse clean.
      The vendored sv-tests has no chapter 28/29 files, so coverage is
      hand-written tests only.
- [x] `feature/misc-items`: `TimeUnit`, `Defparam`, `Bind`, `Let`, `Alias`,
      `Export`, `DPIExport`, `DefaultClocking`, `DefaultDisable`, `Clocking`
      (items with directions, skews and signals; global and default forms) and
      `Config` (design cells and rules as text) in `parser/misc.go`,
      `clocking.go`, `config.go`. Values are parsed with errors suppressed;
      a missing `;` stops before the next declaration. Property, sequence
      and let items inside a clocking block are still skipped (M5). Fixed
      conformance entry chapter-14/14.3--default-clocking-block.sv.

## M5: Verification constructs (LRM 16, 18, 19)

- [x] `feature/sva`: property and sequence expressions (`parser/sva.go`:
      `SeqDelay`, `SeqRepeat`, `PropPrefix`, `PropIf`, `PropCase`, `ClockedProp`,
      `DisableIff`, `SeqMatch`, plus `Binary` for the infix operators, with the
      LRM 16 table 16-1 precedence), `PropertyDecl`/`SequenceDecl`,
      `ConcurrentAssert` (assert, assume, cover, cover sequence, restrict,
      expect) as a statement and `AssertionItem` at module scope. Extents still
      come from the old skips, errors are suppressed, and no lexer change was
      needed (`#-#` and `#=#` are read as three tokens). Not covered: `dist`
      in properties (constraints item), `checker` bodies, and property/sequence
      items inside clocking blocks (skipped). Corpus: 6 properties, 21
      sequences, 39 assertions, no BadExpr.
- [x] `feature/constraints`: constraint blocks are parsed into
      `ConstraintItem` nodes (`ConstraintExpr` with optional `soft` and `dist`,
      `ConstraintImplies`, `ConstraintIf`, `ConstraintForeach`,
      `ConstraintSolve`, `ConstraintDisableSoft`, `ConstraintUnique`,
      `ConstraintSet`, `ConstraintRaw` for the unparseable) in
      `Constraint.Items` and in the inline `with { }` `ConstraintBlock.Items`,
      which keeps its `Tokens`. Errors are suppressed; extents still come from
      `skipBracedBlock`. Corpus: 125 constraints, 13 inline blocks, 5 dist,
      no BadExpr or ConstraintRaw. Fuzzing found a panic on a constraint at
      the end of input (seed `constraint A`), fixed with a regression seed.
- [x] `feature/covergroups`: `Covergroup` (ports, sampling event, `with function
      sample`, `extends`), `CoverOption`, `CoverPoint` (label, type, `iff`),
      `CoverBin` (values, `with`, set, transitions, default, default sequence,
      wildcard, arrays, cross selections), `TransSet`/`TransStep`, `CoverCross`
      in `parser/coverage.go`. Cross select expressions reuse `Binary`
      (`intersect`, `with`, `matches`), `Unary` and a `binsof` `Call`.
      Extents still come from `skipToKeyword("endgroup")`; errors are
      suppressed. `@@(begin f)` is flagged but its contents are not modeled.
      The vendored sv-tests has no covergroup file, so tests are hand-written.

## M6: Semantic model

- [x] `diag/` unified diagnostics with stable codes: `Diagnostic`, `Severity`,
      `Related`, the `Known` code registry (kebab-case enforced), `Sort`, a
      deduplicating `Set`, and `FromParser`/`FromPreprocessor` adapters. sigils
      can adopt it in M9 in place of its own conversion.
- [x] `svint/` 4-state arbitrary-width values: `Value` (two bit planes, width up
      to `MaxWidth`, invalid zero value that propagates), `ParseLiteral` (LRM
      5.7.1 incl. x/z/? digits, extension rules, unbased unsized via `Fill`),
      all LRM 11.4 operators (bitwise, reduction, logical, arithmetic with
      big.Int, `**` rules, shifts, relational, `==`/`===`/`==?`, `?:` merge),
      concat/replicate/slice/index, `$clog2`, real and string conversion.
      Tested against uint64/int64/big.Int references and 4-state truth tables.
- [x] `sema/types.go`: the type model (`Integral` with reg/logic folding and
      packed range, `Real`, `String`/`Chandle`/`Event`/`Void`/`Null`/`Invalid`
      singletons, `Alias`, packed/unpacked/dynamic/queue/assoc arrays,
      `Struct`, `Union`, `Enum`, `Class`, `VirtualInterface`), classification,
      `Bits` ($bits), and the LRM 6.22 relations `Matches`, `Equivalent`,
      `Assignment` (Assignable/CastRequired/Incompatible) and `Castable`.
      Building these from `ast.Type` waits for scopes and lookup.
- [x] `sema/compilation.go`: `Compilation` over many files (`AddFile` replaces
      by path, `RemoveFile`), `Definitions`, `Lookup`/`Package`/`Config` in
      their separate name spaces (LRM 3.13), per-file or shared (`SingleUnit`,
      -mfcu) `$unit` scopes with enum constants, `Tops`, and
      `duplicate-definition`/`duplicate-declaration` diagnostics with the
      original as related location. Needed `Function`/`Task`/`Constraint`
      `Scope` (the class of an out-of-block `C::m`) so those are not taken for
      free subroutines.
- [x] `sema/scope.go`, `lookup.go`: `Compilation.Model()` builds the scope tree
      (`Scope`, `Symbol`, 30 `SymKind`s): $unit, packages, modules and nested
      modules, classes, subroutines (out-of-block `C::m` nested in the class),
      named and unnamed blocks, for/foreach scopes, generate blocks (with
      genblkN naming and loop genvars), covergroups, properties, sequences,
      clocking blocks; duplicate-declaration diagnostics inside scopes (a port
      re-declared as a variable is folded). `Scope.Lookup` follows LRM 23.9
      (own, explicit imports, wildcard imports with ambiguity, inherited class
      members, then outward). `LookupQualified` (`pkg::`, `Class::`, `$unit::`,
      nested, exports incl. `*::*`), `LookupPath` (hierarchical through
      instances, blocks, `$root`) and `ClassifyName` (the TypeOrExpr
      ambiguity). Not yet: position-to-scope (`ScopeAt`), type parameters of
      parameterized classes, interface ports and modport members.
- [x] `sema/bind.go` (LRM 11.6/11.8 width and sign propagation): `Model.Bind`
      and `BindAssign` produce a typed `BoundExpr` tree (`bound.go`, `WalkBound`);
      `resolve.go` turns `ast.Type` into `sema.Type` (typedefs, enums with
      values, structs, unions, classes with base, arrays, type parameters,
      interface ports, built-in std classes) and gives `TypeOf` for every value
      symbol. Operators size their operands per LRM 11.8 (arithmetic, bitwise,
      ?:, shifts, relational pairs), assignment context widens them, real
      promotes, calls resolve to user functions, class methods or built-in
      methods and system functions; diagnostics `undeclared-identifier`,
      `incompatible-types`, `cast-required`, `invalid-type`.
- [x] `sema/consteval.go` (with constant functions in `constfunc.go`): `Eval`, `EvalAssign`, `ParamValue`, `Env` (parameter
      overrides, step budget, circular-parameter detection) evaluate bound
      expressions with `svint`: literals, parameters, enum constants, all
      operators, selects, casts, inside, and the system functions ($clog2,
      $bits, $size/$left/..., math, $signed, $countones, ...). Corpus: 90% of
      declarations typed, 89% of parameters evaluate (the rest need UVM).
      Constant functions (LRM 13.4.3) run through a small statement
      interpreter (locals, whole/bit/part assignment, compound ops, ++/--,
      if, case/casez/casex/inside, for/while/do/repeat/forever, break,
      continue, return, recursion to depth 200, default and named arguments)
      under the same step budget; anything that reads simulation state is
      `not-constant`. Still to do at elaboration: per-instance types
      (dimensions follow default parameter values until then).
- [x] `sema/stmt.go`: `Model.CheckStatements` applies the LRM statement rules
      to every process, subroutine and continuous assignment: assignable
      targets (`invalid-lvalue`, `assign-to-input`, `assign-to-constant`,
      `procedural-assign-to-net`), `break`/`continue` outside loops, `return`
      with or without a value (`return-value-in-void`, `missing-return-value`,
      `return-outside-subroutine`), `timing-in-function`, and variable drivers
      (`multiple-drivers`: a whole variable driven by a continuous assignment
      or always_comb/latch/ff has no other driver; an initial block may still
      set an always_* variable). On the corpus it flags exactly the five
      deliberately illegal files (6.5 x2, 10.3, 13.4.1, 14.3) and nothing
      else; wiring these into the conformance harness comes with M7.
      Also fixed a parser extent bug it exposed: a procedural `assign` inside
      an if/else was split off the always block (conformance 164 to 163).

## M7: Elaboration

- [x] `feature/elab-instances`: `elab.Elaborate(ctx, comp, opts)` builds the
      instance tree: tops (explicit or uninstantiated), per-instance
      parameters from positional and named `#()` overrides, `defparam`
      (relative, forwarded below, beats `#()`), defaults and dependent
      localparams, type-parameter overrides, instance arrays (multi-dim,
      either direction), generate if/else-if/case/for with `genblkN` naming
      (numbered per construct, LRM 27.6), genvar-dependent block parameters,
      recursion and depth/instance/iteration limits, cancellation, and the
      diagnostics `unknown-module`, `unknown-parameter`, `too-many-parameters`,
      `local-parameter-override`, `recursive-instantiation`,
      `instantiation-depth`, `instance-limit`, `generate-limit`,
      `unknown-top`, `no-top`. Corpus: all 1014 files elaborate; two gaps
      remain (`$isunbounded`, aggregate parameters).
- [x] `feature/elab-ports`: `PortBinding`s on every instance (`Node.Ports`):
      positional, named, `.name`, `.*` and `.p()` connections; unknown,
      too many, duplicate and mixed connections; output/inout drivability,
      type compatibility, and width mismatch (a warning) checked against the
      instance's own port types (`TypeOfIn`/`BindIn` resolve array bounds with
      the instance's parameters); interface ports bound to interface
      instances and modports, including pass-through and generic `interface`
      ports; implicit nets from port connections and continuous assignments
      (`Options.DefaultNettype`, "none" makes them errors; the preprocessor
      does not carry `default_nettype`, so it is one setting per design);
      `bind` directives (by module, by hierarchical instance, or `bind m : a`)
      elaborated into their targets; `Node.ResolveHier` / `Design.ResolveHier`
      for hierarchical names with upward search and `$root`.
- [x] `feature/elab-conformance`: `conformance.MaxImplemented` is now
      `StageElaboration`: a test that exercises elaboration (or simulation, which
      is judged on elaboration) also runs the duplicate-name checks, the
      statement rules and `elab.Elaborate` (the named `:top_module:`, else every
      uninstantiated module); errors reject, warnings do not. Six negative tests
      are now detected (6.5 x3, 10.3 bad, 13.4.1 bad, 14.3 error). Two valid
      files it wrongly rejected were fixed in sema: `parameter int i = $` with
      `$isunbounded` (`ConstUnbounded`) and aggregate parameters (assignment
      patterns for arrays and structs, `ConstArray`, indexing and member
      selects of constant aggregates). Baseline 163 to 157; the 61 remaining
      "undetected" negatives each need a rule of their own (real bit-select,
      enum type checking, undeclared names in expressions, class rules, ...).

## M8: Lint

- [x] `lint/` rule framework and config: `Rule` (kebab-case name = diagnostic
      code, registered in `diag.Known`), `Register` in package `init`, `Run(ctx,
      Input{Comp, Design, Comments}, Config)`; JSON `Config` (per-rule
      `error|warning|info|hint|off`, `ignore` globs with `*`, `**`, `?`,
      validated so a typo is an error); suppression comments (`// svparse:
      disable=rule`, `disable-line`, `disable-next-line`, `disable-file`, `all`);
      panic isolation (a failing rule becomes `internal-error`); a testdata
      harness that requires every rule to have a positive and a negative file
      under `lint/testdata/<rule>/` (`// want` marks expected lines). First
      rule: `implicit-net`.
- [x] `feature/lint-unused`: `lint.Usage` (reads and writes of every symbol,
      from expressions, assignment targets, instance connections by port
      direction, call output arguments, hierarchical and package references;
      errs towards "used") and the rules `unused-signal` (never used, or
      assigned but never read), `undriven-signal`, `unused-port`,
      `undriven-port`, `unused-parameter`. Names starting with `_`, `unused` or
      `dummy` are skipped; interfaces, packages and classes are not checked.
      On Chipview's SoC it reports five real findings and no false ones.
- [x] `feature/lint-procedural`: `blocking-in-sequential`,
      `nonblocking-in-combinational`, `case-no-default` (plain case/casez/casex
      only; unique and priority are accepted), `latch-inferred` (a per-signal
      definite-assignment analysis of combinational blocks: if/else and case
      joins, `for` bodies assumed to run, `while`/`forever` not, part-selects
      count as the signal, block locals ignored) and `incomplete-sensitivity`
      (explicit `always @(list)` only), over a new always-procedure
      classifier (`lint/procs.go`). Corpus: 11 blocking-in-sequential, 6
      latches, 2 sensitivity findings; Chipview reports one `case-no-default`.
- [x] `feature/lint-width`: `width-truncation` (warning) and `width-extension`
      (info) for assignments, continuous assignments and initializers, checked
      per elaborated instance and generate block so parameterised widths are the
      instance's own. A right side counts as the bits it needs, not its
      declared width: a literal by its value, a constant expression by its
      value, a right shift by a constant minus the shift, `&` with a constant
      mask by the narrower side. Carry and product widening, compound
      assignments, reals and non-integral values are not reported. Port
      connection widths remain the elaborator's `port-width-mismatch` warning.
- [x] Hygiene rules (`feature/lint-hygiene`): `unreachable-code` (statements
      after return/break/continue/disable), `shadowed-declaration` (a
      declaration hiding one in an enclosing scope), `sign-mixing` (signed and
      unsigned operands of one operator, LRM 11.8.1; literals and 1-bit
      operands are exempt).
- [x] `overlapping-drivers` (`feature/lint-multidriver`): partial writes to
      one variable whose constant bit, element or member selects overlap, where
      one driver is a continuous assignment or always_comb/latch/ff. Evaluated
      per instance and generate iteration; non-constant selects are skipped.
      Whole-variable conflicts stay with sema's `multiple-drivers` error. M8 is
      complete.
- [x] `cmd/svparse` CLI: `check`, `lint`, `elab`, `dump-ast` over
      `internal/driver` (preprocess, parse, semantic checks, elaboration, lint)
      with `-I`, `-D`, `--top`, `-f`, `--config` (default `.svparse.json`),
      `--format text|json`, `--werror`, `--mfcu`, `--default-nettype`,
      `--list-rules`; exit 0/1/2. Tried on real designs: found and fixed a false
      port-width warning for instance arrays (an 8-bit bus to `u[7:0]` of 1-bit
      ports). README rewritten for the current capabilities.

## Follow-ups

- [x] Backports to v0.1.x (`v0.1.10`, tagged locally on `main`, not pushed):
      size-cast lexing (`16'(a)`), real spans for `ParamOverride` and
      `PortConnection` (they ended at 0:0), and a procedural `assign` inside an
      `if`/`else` staying in its `always` block. Not backported: the features
      that fixed the other false errors on valid code (`nettype`, strengths,
      parameterized `extends`, inline aggregates), which need new AST nodes.
      The released sigils shows three false errors on `casts.sv`; sigils `main`
      built against `v0.1.10` shows none, and its tests pass.
      Pending `v0.1.11` (merged into `main`, untagged and unpushed): an
      immediate assertion (`assert`, `assume`, `cover`, `restrict`) after an
      event control or `if`/`else` staying in its `always` block.
- [ ] Backports to v0.1.x of the v2 parser and preprocessor fixes that apply
      to the root module, each a `bugfix/` branch from `main` with a test
      that fails on the previous tag: `bugfix/stringize-spacing` (macro
      `` `" `` keeps the body's spacing) and `bugfix/trailing-comma-lists`
      (an empty list entry reported at its comma). Needs a release and a
      push, so it waits for approval.

- [x] Lint performance (`perf/instance-binder`, `perf/shared-width-analysis`,
      `perf/specialization-dedupe`, `perf/parallel-parse`): on the 954k-line
      demosoc `svparse lint` went from 9.3 s to 4.1 s and `check` from 2.6 s to
      1.75 s, with identical findings. `sema.Instance` shares one type cache
      across the expressions of an instance (it was a fresh cache per
      `BindIn`); the two width rules share one analysis; nodes with the same
      declaration and parameter values are analysed once; files are parsed by
      a worker pool. The lint stage is 7.0 s -> 2.3 s; what is left is mostly
      `width-*` (1.0 s), `overlapping-drivers` (0.5 s) and about 0.1 s for each
      other rule. `lint/bench_test.go` has a synthetic benchmark.

- [x] Quadratic checks (`perf/quadratic-drivers`, `perf/lint-driver-sweep`,
      `perf/propagate-once`, `perf/diag-set-key`): found by timing 27 generated
      shapes at n = 1000 to 8000. The sema driver check compared every pair of
      writes to a variable (8000 `always` blocks driving one variable: 14.1 s,
      now 0.04 s); the `overlapping-drivers` rule did the same per statement
      (8000 bit-assigns: 4.6 s, now 51 ms); type propagation re-walked the
      subtree at every level of an operator chain; `diag.Set` formatted a string
      per diagnostic. A write that conflicts with an earlier one is now
      reported once, against the earliest one it conflicts with, instead of
      once per pair. Each fix has a randomized test against the old algorithm
      and a scaling test. Findings on blackparrot, cva6 and demosoc are
      identical. Left alone: member lookup in a struct (3 ms at 250 members,
      only bends past 2000).

- [x] `feature/lint-unconnected-port`, `feature/lint-unconnected-by-direction`:
      two rules for ports an instance does not connect. `unconnected-input`
      (error) fires for an input left out of the connection list or written
      `.d()`, since it floats. `unconnected-output` (warning) fires for an
      output left out; `.q()` leaves one open on purpose and is not reported.
      `.*` and `.p` count as connected. `elab.PortBinding.Omitted` tells a
      port never mentioned from one written empty. Found a real omission in
      demosoc.

- [x] `feature/lint-unconnected-input-forms`: every unconnected input is
      reported, each saying what the port holds. `unconnected-input` (error):
      left out with no default, floats. `unconnected-input-explicit`
      (warning): written `.d()`, floats, and a default is not used (LRM
      23.3.2.2). `unconnected-input-default` (info): left out, takes its
      default (LRM 23.2.2.4), which the rule previously reported as floating.
      Blackparrot's four `.d()` errors are now warnings.

- [x] `feature/unconnected-drive`: `` `unconnected_drive `` (LRM 22.9) is
      carried like `` `default_nettype ``: through `Macros` from file to file,
      onto `Token.Drive` and `ast.Container.UnconnectedDrive`, and ended by
      `` `nounconnected_drive `` and `` `resetall ``. An input of a pulled
      module that an instance leaves out is info, not an error, and `.d()`
      says what it is pulled to.

- [x] `feature/undeclared-names`: `Model.CheckNames` binds every expression of
      modules, interfaces, programs and packages and reports undeclared names
      (class bodies, constraints, randsequences, properties, sequences,
      assertions, covergroups and clocking blocks were added later in
      `feature/class-body-names`; primitives are still not looked into; a
      class whose base is not found is skipped, since it inherits members that
      cannot be seen). Implicit nets (LRM 6.10) from continuous
      assignment targets, instance connections and gate terminals count as
      declared; escaped identifiers match their plain spelling (LRM 5.6.1); a
      design element's own name is a valid hierarchical root; the std classes
      (`process`, `mailbox`, `semaphore`) are opaque. Wired into `svparse
      check` and the conformance elaboration stage. Conformance 156 -> 155.

- [x] Wider sv-tests coverage. `chore/sv-tests-refresh` (done): the snapshot
      moved to upstream `d8906a6` (one new test, nine with corrected metadata
      or oracles) and the template-generated tests are vendored under
      `testdata/sv-tests/generated/`. They found one gap: LRM 8.18 `local` and
      `protected` access was not checked (5 baseline entries).
      `feature/class-member-visibility` (done): `ast.Variable`, `ast.Function`
      and `ast.Task` record `Access`, and `CheckNames` reports a hidden
      member (`class-rule`). `feature/conformance-external` (done): an
      opt-in run (`SVPARSE_SVTESTS_EXTERNAL`, `fetch-external.sh`) over the
      chapter tests with the UVM library and the generated tests of eleven
      real cores, fetched rather than vendored, as one compilation unit per
      test. It found nearly fifty gaps, each fixed on its own branch
      with a test: among them UVM's classes and macros, macros carried
      between the files of a unit, nested macro uses in arguments, pasted
      comments, type parameter ports and `$bits(T)` per instance, interface
      port typedefs and interface array slices, packed patterns and
      conditional patterns as constants, conditional generate drivers,
      upward names, and types resolved per evaluation environment (with
      package parameters evaluated once, which took black-parrot from minutes
      to seconds). The five remaining failures are upstream (file order, a
      wrong top name, mismatched versions, undeclared names, a duplicate
      module) and are listed in `testdata/external-baseline.txt`.

## Speed against slang

`scripts/bench.py` is the yardstick (7.7x slower than slang 12.2 on blackparrot
and cva6 at the start). Every step keeps LRM 1800-2023 conformance, keeps
sigils (the language server) responsive after an edit, and keeps the elaborated
tree exact for schematic consumers: sharing is internal storage only, and each
step is proven by elaborating the whole corpus the old way and the new way and
requiring identical `svparse elab` output and diagnostics.

- [x] `perf/elab-specialization-sharing`: the body of an instance is built once
      for each distinct (definition, parameter values, type parameters) and
      copied to the other instances with the same (`elab/share.go`). blackparrot
      `check` went from 2.26 s to 0.98 s (elaboration 2.03 s to 0.76 s, 1.6 GB
      to 0.92 GB), 7.7x slower than slang to 3.3x. The design is the same:
      `elab.Dump` (every field of every node, ports, environments, diagnostics)
      is identical with and without sharing on the whole corpus, on 400 random
      hierarchies (some under tight depth and instance limits), on 24 hand-written
      feature cases and on blackparrot, cva6 and demosoc (361 MB of dump for
      blackparrot); `svparse check`, `lint` and `elab` output is byte-identical
      on all three. Not shared, and built as before: an instance given a defparam
      from above, any definition with an interface port, an interface instance or
      anything that points at another node, and any body whose build met
      recursion, the depth limit, the instance limit or a stop. A copy is also
      refused when it would meet a limit or an ancestor is the same instance as
      one below. Keys are exact (`sema.Const.Identical`; types by text and
      fingerprint). `Options.DisableSharing` stays as the way to compare.
      Little gain where definitions are instantiated once with distinct values
      (cva6: 29 of 146 bodies reused; demosoc: 912 definitions have interface
      ports): that cost is per distinct specialization (next item).
- [x] `perf/elab-incremental`: keep what elaboration built across edits so sigils
      re-elaborates only what an edit changed. Route chosen: stable identity.
      Done so far:
      - [x] `sema.NewCompilationFrom(prev, opts)` keeps the Definitions and
        Scopes (so Symbols) of every file that did not change, when the files
        that changed, appeared or went away declare only modules, interfaces,
        programs and unit-level declarations (parameters, types, classes,
        subroutines, variables, nettypes, covergroups, lets, properties,
        sequences, imports); a package, bind, extern module, checker, config or
        `SingleUnit` starts again. Scopes are looked up through
        a `modelRef` that names the newest model of the line. Tests: the model
        and its diagnostics equal a from-scratch model after 11 kinds of edit,
        kept scopes are the same objects, a race test builds the next model while
        the last is read. Nothing uses it yet: sigils must call it
        (`semantic.go:249`) once elaboration can keep its work.
      - [x] A node copied from a template has its `SpecializationKey` already:
        keying 197k instances cost more than building them. blackparrot `check`
        0.98 s to 0.73 s (2.4x slang), sigils edit to diagnostics 814 ms to
        706 ms.
      Each step needs the differential harness: elaborate the edited design
      incrementally and from scratch, `elab.Dump` and diagnostics identical.
      - [x] Post-passes (about 250 ms of 507 ms on blackparrot:
        `checkPartSelects`, `checkAssignments`, which bind every distinct body)
        cache their findings per specialization key across generations (`elab/
        passcache.go`), valid while the definitions the body read are the same
        objects. They also note upward references in the new model as they
        bind; a cached finding notes them again, or `checkUpward` would miss
        them.
      - [x] `Options.Previous *Design`: build the next instance tree reusing the
        nodes of the last one. A new instance whose position, definition, inputs,
        interface connections and inherited genvars equal the old node's, whose
        definitions (and so the names it looked up, misses included) are the same
        objects, and whose ancestors have the same (definition, parameters), takes
        over the old node and everything below it (re-parented and given the new
        declaration and ports at the end, so a cancelled run leaves the previous
        design intact; the previous design is consumed by a completed run).
        Diagnostics the subtree's build raised are replayed. A design with binds
        is not reused, since binds are applied to the finished tree.
      - [x] sigils: `NewCompilationFrom(s.comp, ...)` and `Options.Previous`
        (sigils e3aedb6, `internal/semantic/semantic.go`).
- [x] `perf/alloc-evalparams`: fewer allocations per specialization (`newEnv`,
      `evalParams`, bound literals and binaries; a node copy is about 720 bytes,
      the Node and Env structs are most of it). cva6 (0.2 s for 8,557 nodes) and
      demosoc (1.1 s for 69k nodes, 15k distinct bodies) are bound by this.
      - [x] An integer literal with a size or base is bound once per model
        (`Model.literals`), not for every instance and query: cva6 `check`
        345 ms to 325 ms and 539 MB to 477 MB allocated, blackparrot 1,785 MB
        to 1,704 MB; output identical.
      - [x] An instance inherits only its own definition's genvars (those a
        recursive definition has around its instances), not every enclosing
        loop's: its body cannot name them and its key ignored them, but they
        were copied into every instance and block below. 82% of the entries
        cloning copied on blackparrot. A generate block with no loop value of
        its own shares its parent's map, which `withValues` no longer writes
        into. blackparrot `check` 0.61 s to 0.56 s, 1,706 MB to 1,579 MB
        allocated, peak memory 828 MB to 707 MB; cva6 unchanged; output
        identical on all 13 designs.
      - [x] The specialization key is appended with `strconv`, not formatted
        with `fmt` per value (same text): blackparrot `check` 0.56 s to
        0.52 s, 1,582 MB to 1,543 MB.
      - [x] `perf/genvar-chain`: genvar values moved from `Env.Vars` (now a
        constant function's locals only) to `Env.Genvars`, a chain each loop
        iteration extends by one link and nested blocks share, where every
        block used to copy its parent's map (a map of `Const` costs about
        1.5 KB even with one entry). blackparrot `check` 0.44 s to 0.41 s,
        1605 MB to 1541 MB allocated, peak 663 MB to 626 MB; output
        identical on 13 designs. sigils does not read either field.
      - Not pursued: the Node (352 bytes) and Env (184 bytes) of each of
        about 175,000 copies on blackparrot. Moving the rarely set Node
        fields behind a pointer would save about 20 MB of 1541 MB, about 1%.
        On cva6 type resolution is 88 MB of 475 MB allocated before the
        parallel check, most of it during the build.
      - Tried and dropped: sharing a loop block's map with the block it is
        copied from when their parents' values match. It broke the sharing and
        incremental equivalence tests and almost never applied.
- [x] `perf/elab-share-interface-ports`: a definition with interface ports is
      looked up once its ports are connected, and a body is copied when each port
      is connected to an instance of the same interface with the same overrides
      and type parameters, through the same modport, in the same aliasing
      pattern. The copy points at its own connections and at its own copies of
      the interfaces the body declares. Identical `elab.Dump` with and without
      sharing on 24 + 12 hand-written cases (AXI-like parameters, modports,
      array ports, forwarding, bodies that declare interfaces, wrong and missing
      connections), 300 random interface designs and the real designs. A
      generated bus fabric (11k nodes) elaborates 3.3x faster with 2.6x less
      memory. demosoc is unchanged: its 912 interface-port definitions are each
      instantiated once, so there is nothing to copy there.
- [x] `perf/preprocessor-include-cache`: a header's `define`s are read
      again for every file that includes it, and each body was copied. A
      body on one line is now a capped subslice of the cached tokens, and one
      that spans lines is collected once per cached file (`lexedFile.bodies`);
      an expansion with no `` `" `` is not copied by `mergeStringize`.
      blackparrot: `define` handling 436 MB to 73 MB, all allocation 2,254 MB
      to 1,787 MB, parse 157 ms to 108 ms; cva6, uvm, axi a little less; `lint`
      output identical. What is left is output tokens and expansions at each
      use; caching a header's whole effect would depend on the macros in force
      where it is included.
- [x] `perf/param-default-cache`: a module parameter's default was evaluated
      again for every expression `CheckNames` binds, since each `Model.Bind`
      starts a fresh `Env` (cva6: 7,930 constant-function calls, `build_config`
      147 times from one call site). A default evaluated in an environment that
      sets nothing (`Env.plain`) is now kept for the model in `defaultParams`,
      as package parameters are in `pkgParams`. cva6 `check` 417 ms to 295 ms
      (names 166 ms to 46 ms), blackparrot names 84 ms to 65 ms; `check` and
      `lint` output byte-identical on both.
- [x] `perf/lint-drivers-dedupe`: `overlapping-drivers` evaluated every select
      index in every elaborated node (618 MB, 13.7M allocations, 500 ms of the
      750 ms lint stage on blackparrot). An instance and its generate blocks
      are now analysed once per specialization key (unless a hierarchical name
      was read), as slang records drivers once per canonical body. The rule
      alone 512 ms to 30 ms; blackparrot `lint` 1.46 s to 0.98 s (lint stage
      748 ms to 278 ms, 1,166 MB to 908 MB); output identical on blackparrot
      and cva6.
- [x] `chore/lint-specializations`: `Context.eachSpecialization`
      (`lint/specialization.go`) visits each instance with its generate blocks
      once per specialization key, again where a hierarchical name was read,
      each node with its body and `sema.Instance`. The width rules (which still
      skip a generate block seen before) and `overlapping-drivers` use it; the
      latter now evaluates selects with `Query` and `EvalBound`, not `Eval`, so
      it records no upward references. `lint` output identical on blackparrot
      and cva6, times unchanged.
- [x] Serial `CheckStatements`/`CheckNames` on a worker pool; parallel
      elaboration of independent specializations.
      - [x] `perf/parallel-checks`: `Analyze` runs `CheckStatements`,
        `CheckNames` and elaboration at once on the shared model; findings are
        identical (13 designs, 10 runs each; `TestAnalyzeStagesMatchOneByOne`
        compares with running them in turn). `check` wall time: blackparrot
        0.71 s to 0.62 s, cva6 0.32 s to 0.23 s, uvm 0.23 s to 0.18 s. The
        checks now finish inside elaboration, so splitting them by file would
        not shorten the run; elaboration is what is left.
      - [x] `perf/parallel-elaboration`: the assignment check, the largest
        pass after the tree is built (blackparrot 114 ms, cva6 100 ms of
        elaboration), checks the distinct specializations on a pool of
        goroutines. Each has copies of every environment it reaches
        (`elab/isolate.go`): checkers on the same interface instance raced on
        its `Env` without them. Nodes of a key are taken in rounds, so the
        ones checked and the merged findings and class specializations are
        those of checking in turn (`TestParallelAssignmentCheckMatchesSerial`,
        which races without the copies). `check`: cva6 0.23 s to 0.18 s,
        blackparrot 0.54 s to 0.51 s; output identical on 13 designs.
        Left: building the instance tree itself (blackparrot 286 ms), whose
        templates, limits and diagnostics capture are shared.
      - Tried and dropped: the part-select check on the same pool. It was 10
        to 20 ms slower on blackparrot and no faster on cva6: that pass
        evaluated in the nodes' own environments, whose parameter caches the
        build had filled, and the worker's copies start empty.
      - Not taken: building the instance tree in parallel. slang 12.2 does
        not either: its `-j` parallelises parsing, and its `AnalysisManager`
        runs on a thread pool only over a frozen compilation, once per
        canonical instance body, which is what svparse's specialization keys
        and parallel checks already do. svparse parses on a pool too.
      - [x] `perf/lean-node-checks`: the parallel assignment check makes its
        per-node state only for the nodes it checks, not for every node, and
        each worker keeps its copies of the environments for all its nodes,
        so their type caches are filled once (as the shared ones were before
        the check ran in parallel). Allocated: blackparrot 1639 MB to 1605
        MB, cva6 537 MB to 496 MB; times unchanged, output identical.
      - [x] `perf/cli-gc-percent`: the `svparse` command sets the collector's
        target to 200 unless `GOGC` is set (a library caller, such as sigils,
        is unaffected). `check`: blackparrot 0.49 s to 0.44 s (peak 646 MB to
        705 MB), cva6 0.17 s to 0.16 s (195 MB to 222 MB), uvm 0.18 s to
        0.17 s (239 MB to 286 MB).

- [ ] `perf/cva6`: cva6 is the largest gap left (`check` 0.17 s against
      slang's 0.06 s, 2.7x; blackparrot is 1.4x). Elaboration is the longest
      stage (132 ms) and runs beside `CheckNames` (73 ms) and
      `CheckStatements` (50 ms), so it sets the wall time.
      - [x] `perf/fingerprint-memo`: a struct, union or enum keeps its
        `sema.Fingerprint` (atomically: it is published), and an aggregate
        inside another type is hashed as its own kept value. Specialization
        keys asked for 137 types 12,543 times on cva6 (191 types 231,433
        times on blackparrot), walking wide configuration structs through
        `fmt` each time. cva6 `check` 0.16 s to 0.11 s (elaboration 132 ms to
        88 ms); others unchanged; output identical on 13 designs.
      - Where cva6 stands after it (wall about 0.11 s, 0.37 s of work on
        one thread): parse 20 ms, then at once `CheckStatements` 50 ms,
        `CheckNames` 77 ms and elaboration 88 ms (build 55 ms, assignment
        check 27 ms on the pool, part-selects 6 ms). Waiting on claims is
        about 3 ms in all, so the stages do not hold each other up. The
        build allocates 51 MB of the run's 482 MB, preprocessing 131 MB (the
        lexer's rune copy and token buffer are 36 MB of it, each file lexed
        once). No collector setting beats GOGC=200 (400, and off up to a
        1 GiB limit, were tried).
      - [x] `perf/cva6-build`: a typedef of a package or of the compilation
        unit is resolved in the model's shared cache, not again in each
        instance's private one (nothing an environment gives can reach it).
        Every generate condition naming `CVA6Cfg` used to rebuild
        `cva6_cfg_t`. Struct, union and enum types are now also keyed by
        compilation unit as well as position: a header included by two
        separately compiled files declares two types (LRM 3.12.1, 6.22),
        which the shared cache had merged. cva6 elaboration 88 ms to 62 ms;
        output identical on 13 designs. `CheckNames` (80 ms) is now the
        longest stage, so the wall time is unchanged until it is shorter.
      - Tried and dropped: `CheckNames` on a pool of files, one checker each,
        seeded with the unit-level variables of the files before it (the only
        state `checkOrder` carries across files). Output was identical on 13
        designs over 10 runs, but cva6 went 0.11 s to 0.10 s while uvm went
        0.17 s to 0.18 s, even with two workers: on this machine's two
        performance cores, more goroutines filling the model's cache (one
        build lock) slow the elaboration that is uvm's critical path.
      - What is left is the total work (0.37 s on one thread against slang's
        0.06 s), not how it is spread: `CheckNames` 80 ms, `CheckStatements`
        50 ms and elaboration 62 ms each bind much of the same code.

- [x] `perf/lint-bind-once`: bind each specialization's body once for all the
      lint rules, as slang binds each expression once and lets its analyses
      visit the bound tree (`ContinuousAssignSymbol::getAssignment` keeps its
      expression; `AnalysisManager` hands each analysed procedure to every
      listener). `lint` is 0.32 s on cva6 against slang `-Weverything`'s
      0.06 s, and 0.93 s on blackparrot; the lint stage alone is 216 ms and
      518 ms. Every memo lives only as long as one lint run, so sigils keeps
      no more memory between edits and its hover never waits on one.
      - [x] `feature/lint-rule-timings`: `lint -timings` prints each rule's
        time under the lint stage, slowest first (`lint.Input.RuleTime`). A
        fact several rules share counts in the first rule's time. cva6:
        `implicit-conv` 43 ms (the conversions of both conversion rules),
        `width-extension` 30 ms (both width rules), the four operand rules
        (`sign-mixing`, `arith-op-mismatch`, `sign-compare`,
        `bitwise-op-mismatch`) 51 ms, `latch-inferred` 14 ms,
        `overlapping-drivers` 10 ms. blackparrot: conversions 93 ms, widths
        59 ms, operand rules 176 ms. Each binds every specialization's body
        with fresh Instances.
      - [x] `perf/instance-query-memo`: `sema.Instance` remembers what its
        `Query` and `EvalBound` returned, keyed by scope and expression (only
        pointers key it). Only those entry points read it: binding never
        reuses a remembered tree inside a larger one, where `propagate` would
        widen it (`TestInstanceQueryMemoUnchangedByContext`, which fails when
        the tree is widened). `FuzzInstanceQueryMemo` compares with a fresh
        Instance. No change on its own: each rule still makes its own.
      - [x] `perf/lint-shared-specializations`: a lint run keeps one Instance
        per elaborated node, and one for default values, for all its rules,
        so a rule finds what an earlier one bound. Lint stage: cva6 213 ms
        to 199 ms (`lint` 0.33 s to 0.30 s), blackparrot 518 ms to 474 ms
        (0.94 s to 0.89 s); `width-extension` 30 ms to 13 ms on cva6.
      - Tried and dropped: gathering each instance's nodes for
        `eachSpecialization` once per run instead of once per rule. The
        profile blamed that gathering for much of the zeroing in the operand
        rules, but `lint` was no faster over 15 runs (blackparrot 0.89 s to
        0.90 s, cva6 and taxi unchanged).
      - [x] `perf/lint-operand-walk`: the four operand rules are worked out
        in one walk, by the first to run, with the union of their operators:
        each expression is bound once at its outermost such operator and
        every operator in it goes to the rules that check it, each keeping
        its own reported sites and findings (`registerOperandRule`). Rules
        the configuration turns off are left out. Driving four walkers in
        step through one traversal was tried first and gained nothing: each
        still bound its own outermost expressions. The operand rules on
        blackparrot went 167 ms to 98 ms; `lint` 0.87 s to 0.79 s
        (cva6 0.29 s to 0.27 s, uvm 0.30 s to 0.28 s, taxi 0.83 s to
        0.79 s, rsd 0.13 s to 0.12 s). Output identical on 13 designs, and
        on 24,000 random expressions mixing widths, signs, constants and
        conditionals (binding inside a larger expression could in principle
        change an operand's effective width; it did not).
      - Result: `lint` 0.33 s to 0.27 s on cva6 and 0.94 s to 0.79 s on
        blackparrot; the lint stage 213 ms to 167 ms and 518 ms to 409 ms.
        Within lint each expression is now bound about once per
        specialization: `implicit-conv` (84 ms on blackparrot, 54 ms of it
        binding 38,673 assignments) runs before the width rules, which reuse
        its trees, and likewise the two case rules. What is left is binding
        that elaboration's assignment check has already done, on its own
        goroutines with copied environments; sharing those trees with lint
        (as slang's `ContinuousAssignSymbol` keeps its bound assignment) is a
        design change of its own, to be planned with `perf/cva6`'s remaining
        work, where `CheckNames`, `CheckStatements` and elaboration also bind
        much of the same code.

- [x] `perf/lint-parallel-rules`: the lint stage ran on one core with the
      rest idle (cva6 198 ms on one thread against 160 ms on all; blackparrot
      380 ms either way), while slang's `AnalysisManager` runs its analyses on
      a thread pool. The rules that only ask the Model (20 of 32, listed in
      `lint.modelOnly`) now run on goroutines of their own beside the rules
      that bind with elaborated environments, which stay one task in order
      (an Env and an Instance are for one goroutine). A listed rule that
      reaches for an environment panics, which Run reports as that rule's
      internal error, so a wrong listing cannot race; a rule registered from
      outside the package runs with the binding ones. Shared facts (usage,
      elaborated usage, checked definitions) have a lock each, findings are
      gathered in rule order, and `RuleTime` is called afterwards from Run's
      goroutine. `lint`: cva6 0.27 s to 0.22 s, blackparrot 0.79 s to 0.70 s,
      uvm 0.28 s to 0.22 s, taxi 0.78 s to 0.74 s, rsd 0.12 s to 0.10 s;
      output identical on 13 designs over 5 runs.
      - Tried and dropped: skipping a generate block in the operand walk when
        one with its specialization key was walked already (as the width
        rules do). Working out the keys cost more than the skipping saved
        (blackparrot lint stage 385 ms to 440 ms).

- [x] `perf/lint-lanes`: the rules that bind with elaborated environments
      run in four lanes beside each other and the model-only rules (operand
      rules; conversion and width rules; case rules; driver and latch rules,
      `lint.lanes`), each lane with its own Instances under
      `sema.EnvForks`: a fork of an environment has its values and reads the
      types its original worked out (`typeCache.base`), but keeps what it
      works out itself, so the originals, which nothing writes once
      elaboration is done, are read by every lane and written by none (slang
      likewise analyses a frozen compilation from a thread pool).
      `TestEnvForksConcurrent` reports 40 races without forks; the
      shared-model race test now has an interface port and a generate loop
      for the lanes to bind through. `lint`: cva6 0.22 s to 0.18 s (lint
      stage 115 ms to 68 ms), blackparrot 0.70 s to 0.56 s (293 ms to
      168 ms), uvm 0.22 s to 0.20 s, taxi 0.75 s to 0.67 s, rsd 0.10 s to
      0.08 s; peak memory unchanged; output identical on 13 designs over 5
      runs.
      - [x] `perf/elab-check-forks`: elaboration's assignment-check workers
        bind under forks of the finished build's environments in place of
        `elab/isolate.go`'s copies, which started with empty caches; the
        isolation code is gone. Output identical on 13 designs; wall time
        and memory unchanged (cva6 allocation 429 MB to 426 MB), since the
        workers were not on the critical path. The elab race test reports
        19 races when the workers bind with the nodes' own environments.

- [x] `perf/width-skip-calls`: the width rules counted a right side of
      constants as its value, so taxi's `wire [N-1:0] mask = lfsr_mask()`
      ran the LFSR's constant function in each of 13 specializations (424 ms
      of `width-extension`'s 454 ms). Such a side is only ever reported as
      cut, and a call's value has no more bits than its type, so a call no
      wider than its target is not run. taxi `lint` 0.66 s to 0.24 s; output
      identical on 13 designs; testdata covers a call whose value is cut, one
      whose value fits a narrower target, and one no wider than its target.

- [x] `perf/mfcu-parse-pipeline`: with `-mfcu` the files were read,
      preprocessed and parsed one after another, as each file's preprocessing
      starts from the macros the one before left (LRM 3.12.1). Only
      preprocessing needs that order: each file is now parsed on a goroutine
      of its own while the next is preprocessed. soomrv `check` 58 ms to
      47 ms (slang 0.02 s); output identical. `TestSingleUnitPipelineMatchesSequential`
      compares with handling the files in turn, under `-race`, with macros
      redefined and undefined while earlier files' expansions are parsed and
      an unreadable file part way.
      - Tried and dropped: a per-run cache of include reads, missing files
        included (blackparrot makes 2,588 includes and 7,285 failed opens,
        124 ms over the parse workers). `check` went 399 ms to 395 ms on
        blackparrot and was unchanged on uvm, whose `uvm_pkg.sv` reads each
        include once: too little for the code. uvm's parse stage is that one
        file, preprocessed (76 ms) then parsed (27 ms) on one goroutine.

- [ ] `perf/binder`: binding itself, now that little is bound twice. On one
      thread (a benchmark that runs `CheckNames` on fresh compilations of
      cva6's parsed files) `CheckNames` took 78 ms, 66 MB and 1.17 million
      allocations per run, `CheckStatements` 48 ms; `CheckNames` is the
      longest stage of cva6 `check`. The bound trees themselves (`BName`,
      `BBinary`) and a binder per `Bind` are most of what it allocates.
      - [x] `perf/names-type-base`: `CheckNames` resolved each declaration's
        type with its packed ranges to look for undeclared names, evaluating
        "[CVA6Cfg.XLEN-1:0]" again each time, though the walk binds the
        names in the ranges itself. It now resolves the type without them.
        `CheckNames` 86 ms to 79 ms on cva6; the names test covers names in
        ranges of named types, second ranges, arguments and enum bases, each
        reported once.
      - [x] `perf/svint-small-decimal`: a decimal of up to 18 digits is read
        without `big.Int`, and without copying it when it has no "_".
        `CheckNames` allocations 1.11 million to 994,000 per run on cva6; cva6
        `check` 110 ms to 105 ms with the change before it. `FuzzSmallDecimal`
        compares with the `big.Int` reading.
      - [x] `perf/unit-lookup`: a lookup that reaches `$unit` from a later
        declaration filtered the unit by building a copy of it (a Scope and a
        map) for each name; it now skips what comes later in place
        (`Scope.lookupIn`). `CheckNames` 78 ms to 75.5 ms and 62 MB to 60 MB
        per run on cva6; output identical.
      - [x] `perf/names-binder-reuse`: `CheckNames` binds every expression
        with one binder, reset for each, not a new one per `Model.Bind`.
        `CheckNames` 75.5 ms to 71.5 ms and 60 MB to 53 MB per run on cva6;
        output identical.
      - Tried and dropped: making an `Env`'s parameter maps when first
        written (14,000 fewer allocations per run, no measurable time).
      - Where it stands: cva6 `check` 112 ms to 105 ms over these changes,
        `CheckNames` 86 ms to 76 ms on one thread; blackparrot and uvm
        unchanged (elaboration and preprocessing set theirs). The flat
        profile has no hot spot left (the collector's marking first, then
        `bitsAt` at 2%); what remains is the allocation of bound trees that
        `CheckNames` only reads for diagnostics.
      - Dropped: a binding mode that checks names without building the tree.
        With the collector off `CheckNames` falls from 72 ms to 53 ms on
        cva6, and tree nodes are about 20% of what it allocates, so the mode
        would save about 5 ms of it (2 to 3 ms of `check`). It would be a
        second path through the binder for nearly every expression, with
        diagnostics kept in step with `Bind`'s, and would still build trees
        wherever a constant is evaluated.

- [ ] `perf/elab-build`: building the instance tree, which sets blackparrot's
      wall time. Of its elaboration (about 310 ms with all threads), the
      build is 220 ms on one goroutine, the assignment check 60 ms on the pool
      and part-selects 24 ms; uvm's elaboration is almost all assignment check
      (87 ms). On one thread the build, with the model, takes 386 ms, 478 MB
      and 5.1 million allocations per run, most of its time allocating and
      collecting.
      - [x] `perf/fingerprint-encoder`: `sema.Fingerprint` wrote each part of a
        type through `fmt.Fprintf` into the hash; only aggregates keep theirs,
        so every scalar or array parameter of every node was formatted again.
        It now writes tags, fixed-width numbers and length-prefixed strings to
        FNV-1a itself. Build 386 ms to 351 ms on one thread (600,000 fewer
        allocations); blackparrot `check` 391 ms to 362 ms; output identical
        on 13 designs.
      - [x] `perf/elab-key-binary`: a specialization key was hex text built in
        one buffer and copied into a string, with its values in a slice of
        their own. It is now bytes (each part tagged and of known length)
        written once into the string's own buffer, with up to 32 values on
        the stack. Build 354 ms to 328 ms and 472 MB to 430 MB on one thread;
        blackparrot `check` 364 ms to 345 ms; output identical on 13 designs.
      - Tried and dropped: argument groups (`SplitBalancedArgs`) as capped
        slices of the tokens they came from rather than copies, as the
        parser keeps them in the tree (33 MB held at exit on blackparrot).
        The heap at exit grew from 344 MB to 378 MB instead: a group kept
        alive the whole token array of a sub-parser or expansion it was cut
        from, which would otherwise be freed.
      - Where it stands: blackparrot `check` 0.35 s against slang's 0.30 s
        (1.2x). With the collector off the build takes 218 ms instead of
        328 ms on one thread; what it keeps is mostly the nodes themselves
        (96 MB at exit). uvm's elaboration is the assignment check outside
        the design (`checkOutsideDesign`, about half) and of class
        specializations, both on one goroutine, but spreading them would
        not help: after parsing uvm has about 185 ms of work for this
        machine's two performance cores, and elaboration already ends at
        about 90 ms. As on cva6, what is left is that `CheckNames` and the
        assignment check bind the same package code under default
        parameters.
      - Not taken for now: a memo shared by `CheckNames` and the assignment
        check outside the design. On uvm 99% of the expression nodes that
        check binds are bound by `CheckNames` too, but only 62% of its calls
        are on a root `CheckNames` also binds, and those take about 27 ms of
        one thread (10 to 13 ms of wall time on two cores); nothing on cva6
        or blackparrot. It would need a memo per `Analyze` run shared by two
        goroutines, options on `CheckNames` and `Elaborate`, and `Model.Bind`
        and `Instance.Bind` to give the same trees and diagnostics.

- [ ] `perf/uvm-parse`: uvm's parse stage is 71 ms of its 0.18 s (slang
      0.11 s), nearly all of it `uvm_pkg.sv`, which includes the whole
      library: on one thread, preprocessing it takes 56 ms and 247 MB for
      278,000 tokens, parsing them 31 ms and 32 MB.
      - [x] `perf/preprocessor-out-growth`: the output starts with room for
        the top file's own tokens and grew by the quarter `append` adds to a
        large slice, copying 278,000 tokens of 88 bytes about five times
        over. It now doubles. Preprocessing `uvm_pkg.sv` 56 ms to 47 ms and
        247 MB to 204 MB; uvm `check` 175 ms to 172 ms; peak memory within
        its run-to-run spread; output identical on 13 designs. Copying the
        result to its exact size afterwards cost 2 ms and changed no peak.
      - [x] `perf/preprocessor-out-chunks`: doubling still allocated room for
        about a million tokens to hold 278,000. A file that fills its first
        buffer (room for its own tokens, all most files make) now goes on in
        chunks of 16,384 tokens joined once at the end, at its exact size.
        Preprocessing `uvm_pkg.sv` 39 ms to 35.5 ms and 204 MB to 161 MB
        (GOGC=200, as the command runs); uvm `check` 172 ms to 170 ms; others
        and peak memory unchanged; output identical on 13 designs.
      - Include lookups are 2.3 ms of it (166 of them): the CPU profile's
        system calls there are the macOS profiler's skew.

## Diagnostics against slang

`scripts/cmp.py` pairs svparse `check` and `lint` with slang 12.2's defaults
and `-Weverything` on blackparrot and cva6, by source site and rule
(`docs/todo.md` has the findings). Each item adds its rule pair to `RULES` and
a case to `scripts/testdata/cmp`, and states the change in matched, slang-only
and svparse-only sites. A difference of policy is kept and written down, not
"fixed": svparse lints every definition, not only what is elaborated.

- [x] `feature/unsized-concat`: an unsized integer constant operand of a
      concatenation or of a replication's elements (LRM 11.4.12) is a `check`
      warning, `unsized-concat`, once per concatenation as slang reports it.
      Not counted: a replication's count, braces assigned to an unpacked array,
      dynamic array or queue (LRM 10.10), and value range lists in a
      covergroup. blackparrot: the 5 slang sites match by line; 2 more are in
      CCE modules slang does not elaborate.
- [x] `bugfix/latch-constant-conditions`: `latch-inferred` runs per
      specialization (`eachSpecialization`); an `if` whose condition the
      parameters make constant takes only the branch that runs, `&&`, `||` and
      `!` are decided by a constant side (`run && CVA6Cfg.RVH`), a plain `case`
      with a constant selector takes its matching item, and a plain `case` whose
      constant items name every value of a selector of up to 16 bits is
      complete (slang's `adjustConditionalState` and `CaseDecisionDag`). Blocks
      no instance reaches are still checked, folding default parameter values.
      cva6: 111 svparse-only sites to 8 (all in `macro_decoder` and
      `zcmt_decoder`, under a generate branch cva6 does not take), 9 matched
      by line; other rules' output unchanged. Left: a `casez` whose wildcard
      items cover every value (`bp_be_int_unbox.sv:34`).
- [x] `feature/hierarchical-constant`: the bounds of a part-select and the
      width of an indexed one are constant expressions (LRM 11.5.1, 11.2.1).
      `check` now reports a variable, net, port, loop variable, function or
      task argument, or name into another module instance there
      (`v[cfg.N+3:cfg.N]`, `v[k+3:k]`), as slang does; parameters, genvars, the
      base of an indexed part-select, type queries, sequence formals and
      interface paths are accepted. Ports, loop variables and subroutine
      arguments are also reported in dimensions now. blackparrot and cva6
      still have no errors.
- [x] `feature/macro-use-site`: a lint finding inside a macro expansion is
      reported at the use, with each body as related information ("expanded
      from macro"), as slang does. `ast.Position.Expansion` names the use a
      node's first token came from (shared by every node of one use), and
      `Position.Outermost` follows nested uses out; File/Line/Character keep
      the body, so hover and navigation are unchanged. The unused-declaration
      rules group one use's findings into one. On blackparrot, case-type now
      matches slang at all 298 sites (was 76), unused-parameter at 195 (was
      64 plus 107 by name), sign-compare at 62 (was 50). sigils should show
      `Related` as LSP relatedInformation.
- [x] `feature/lint-gaps`: the differences left after macro-use-site.
      arith-op-mismatch and bitwise-op-mismatch count signedness as slang
      does, leaving to sign-mixing (fixed to read the operands' own types) a
      signed and an unsigned operand that both vary; genvar operands are
      exempt. The operand walker reads module header parameters and ports and
      skips overridden defaults. A size cast sized by a member select or call
      now binds (sema), and a cast operand keeps its width in width-extension.
      The unused-* rules look only into what slang does. arith-op-mismatch,
      bitwise-op-mismatch and sign-compare now match slang at every site of
      both designs; unused-parameter has no svparse-only site left.
- [x] `feature/lint-sign-compare`: a comparison of operands of different
      signedness (LRM 11.8.1), as slang `sign-compare`: a constant that fits
      either sign matches both; genvars and enums are exempt. Checked once per
      specialization, so an untyped parameter has its instance's type, and
      generate conditions are checked too. `sign-mixing` keeps the arithmetic
      and bitwise operators. cva6 matches slang at all 58 sites; blackparrot
      at 50, with the other 24 all at macro uses (`feature/macro-use-site`).
- [x] `feature/lint-arith-op-mismatch`: operands of an arithmetic or bitwise
      operator with different types (slang `arith-op-mismatch`,
      `bitwise-op-mismatch`), at hint severity, compound assignments
      included. As slang, a side whose value fits the other's width, or a
      constant, does not count; unlike slang, a difference of sign alone is
      left to `sign-mixing`, which exempts constants. Every site svparse
      reports, slang reports too; what slang alone reports is a sign
      difference or at a macro use (blackparrot: arith 33 matched, 305
      slang-only, 225 of them macro uses; bitwise 45 and 9; cva6: arith 61
      and 28, bitwise 9 and 13). Operators are reported at the operator
      (`ast.Binary.OpPos`), and each expression is bound once, its operands'
      own types kept in `BBinary.XSelf`/`YSelf` (44 ms on blackparrot, from
      320 ms binding each operator apart). A zero replication in a
      concatenation is now ignored (LRM 11.4.12.1) instead of leaving the
      concatenation untyped.
- [x] `feature/lint-case-type`: a case or inside item whose type differs
      from the expression it is compared with (slang `case-type`, the same
      test as `arith-op-mismatch` with signedness counting), and a unique or
      priority case with a default item (slang `case-redundant-default`,
      which is that and not a test of coverage). case-redundant-default
      matches slang at all 48 blackparrot and 112 cva6 sites. case-type
      matches at 76 and 59; what differs is at macro uses
      (`feature/macro-use-site`), but for 5 cva6 items in a method of a
      parameterized class: class specializations are not elaborated, so
      types that depend on a class parameter are unknown there.
- [x] `feature/lint-packed-array-conv`: an implicit conversion between packed
      arrays of different shape (slang `packed-array-conv`), and between
      unrelated enums, packed structs and unions (`implicit-conv`), in
      assignments, initial values, typed parameters and port connections. A
      conditional of one type keeps that type, as in slang. blackparrot
      matches at 269 and 121 sites, with 1 slang-only each; cva6 at 17, with 8
      slang-only. What slang alone reports are members of an assignment
      pattern and a comparison operand, which are not checked; function
      arguments and return values are not either. The two rules share one
      analysis (108 ms on blackparrot).
- [x] `feature/lint-unused-decls`: definitions never instantiated (slang
      `unused-def`), typedefs in modules, interfaces and programs
      (`unused-typedef`), package parameters (`unused-package-parameter`) and
      wildcard imports nothing is found through (`unused-wildcard-import`).
      As slang, uses count only in elaborated code and in the bodies of
      definitions nothing instantiates, not in what those instantiate.
      unused-def, unused-package-parameter and unused-wildcard-import match
      slang at every site of both designs (175, 73, 73; 3, 131, 23); the
      typedefs differ only where they are declared by a macro
      (`feature/macro-use-site`). Usage now also records type names and the
      imports lookups go through.

## Bugs from the wider corpus

Found by running `scripts/cmp.py` and `tools/try.sh` on the ten designs added
to `~/proj/sigilsbench` (cv32e40p, ibex, scr1, cvw, SoomRV, rsd, pulp axi,
taxi, projf, uvm-core with tvip-axi; see its README). slang 12.2 compiles all
of them; svparse reports false errors on six. Each item is one branch with a
reduced test (from the scratch repros noted in the item), the
`grammar/` tree and `negative_test.go` cases a parsing change needs, and the
before and after counts from `tools/try.sh` and `cmp.py` on the designs it
names. Ordered by how much ordinary code each breaks.

False errors (`check` rejects code slang and the LRM accept):

- [x] `bugfix/port-direction-inherit`: an ANSI port that writes a port kind
      or data type but no direction inherits the previous port's direction
      (LRM 23.2.2.3); only its kind and type default. `inheritedPort` now
      copies the direction alone in that case, and all three only for a bare
      port. An interface port (`bus_if b`, `bus_if.mp b`, `interface b`) has
      no direction and takes none (LRM 25.5). `portDefault` reads the
      inherited port. rsd: 63 false undriven-signal and undriven-port
      findings gone, 3 real unused findings they hid now reported; no other
      design changes.
- [x] `bugfix/net-with-data-type`: a net declared with a data type
      (`wire logic n`, `output wire logic o`, `tri logic`, LRM 6.7.1) is a
      net: `declare` gave it the kind of a variable because it read only the
      type name. `isNet` now reads the net type too, as do `isNetSymbol`,
      `inputIsNet` and lint's `isVariable`. Two continuous assignments to one
      are accepted, a procedural assignment to one is now reported, and a
      `uwire` keeps its single driver (LRM 6.6.2), which was not checked
      before. taxi: the false multiple-drivers error at
      `taxi_gt_rx_reset.sv:157` is gone; no other design changes.
- [x] `bugfix/instance-array-connections`: in an array of instances, an
      unpacked array whose outer dimensions have the instance array's sizes
      gives each instance one element (LRM 23.3.3.5); the whole connection
      still goes to every instance when it fits the port. `PortBinding.
      ExprType` is then the element's type. Inout and ref ports are not
      split. cvw: 6 false errors gone (0 left); SoomRV: 7 gone; no other
      design changes.
- [x] `bugfix/out-of-block-return-variable`: in an out-of-block method body
      (`function int c::f(int n); f = n; endfunction`) the method's name is
      its return variable (LRM 13.4.1, 8.24); `within` now recognises the
      body of the method a name resolves to. Inside another method's body
      the name is still a call that needs arguments. uvm: 55 false
      argument-count errors gone (69 to 14); no other design changes.
- [x] `feature/virtual-interface-everywhere`: a virtual interface type is a
      data type wherever one is written (LRM 25.9, A.2.2.1): `parseDataType`
      reads `virtual [interface] name [#(...)] [.modport]` through one
      `parseVirtualInterfaceType`, so typedefs, subroutine formals and
      results parse as class properties and type operands did (the operand
      form now takes parameters too). sema reports a virtual type that names
      no interface, except inside a parameterized class (slang checks those
      when specialized; sv-tests `class_test_17`). Recovery: an unclosed
      bracket in an item that has its own `;` is closed before that `;`
      rather than after it, a line starting `class` or `typedef` ends an
      unfinished item, and an empty declarator says what it found. axi: 25
      false errors gone (30 to 5); uvm: 10 gone (14 to 4).
- [x] `bugfix/class-assignment-checks`: the elaboration assignment check
      now covers class bodies, packages and the compilation unit (it only
      walked instances), and each parameterized class once per distinct
      specialization the design names, with its parameter values worked out
      where it is named (`elab/classspec.go`, at most 10000; uvm has 721).
      A member reached through another handle of a class being specialized
      has an unknown type, as a class is one type for all its
      specializations. Class types are kept in the shared cache, so a class
      given as a type parameter derives from the same classes everywhere.
      Fixed on the way: `==` between related class handles (LRM 8.4), `?:`
      over related handles and over a string literal and a string (LRM
      11.4.11), `rand_mode` on any random variable (LRM 18.8), and a typedef
      whose type cannot be worked out counts as unknown. Matches slang on
      every probe; no corpus change.
- [x] `bugfix/package-unit-reference`: a package that names a
      compilation-unit item is an error (LRM 26.2: shared among units, a
      package may not depend on one): types, typedefs, `extends`, values,
      calls and member access roots, also inside its classes and functions.
      Same 7 sites as slang on the probe; no corpus change.
- [x] `feature/virtual-interface-parameters`: a virtual interface type
      keeps the values of its `#(...)`, worked out where it is written (a
      class's parameters included), and a member reached through it has the
      type those values make (LRM 25.9): `vif.tv = 1` for a type parameter
      given an enum, and the width of `vif.w_user`, match slang. No corpus
      change (axi's `axi_driver` members are now typed and clean).
- [x] `bugfix/virtual-interface-assignment-parameters`: assigning an
      interface instance, or a virtual interface variable, to a virtual
      interface whose parameter values differ is an error (LRM 25.9). The
      elaborated instance gives its values; a virtual interface type's are
      its overrides with the defaults worked out from them. An interface
      port and an override that cannot be worked out are not compared. Same
      lines as slang on the test; no corpus change.
- [x] `bugfix/std-qualified-builtins`: `std::semaphore`, `std::mailbox`,
      `std::process` and `std::weak_reference` (LRM 15.3, 15.4, 9.7, 8.30)
      resolve through the `std` qualifier as the bare names do. axi: 3 false
      errors gone (5 to 2, the `$sformatf` overrides).
- [x] `bugfix/type-parameter-base-this`: a class whose base is one of its
      type parameters (`class wrap #(type BASE) extends BASE`, LRM 8.25) has
      `Class.OpenBase`: classes are one Type per declaration, not per
      specialization, so what it derives from is not known, and a handle of
      it or of a class derived from it is assignable to any class, as a type
      parameter is. Before, `Super` was simply nil and the result depended on
      which check ran. uvm: the last 4 errors gone (0 left). Checking such
      classes per specialization is part of `bugfix/class-assignment-checks`.
- [x] `bugfix/stringize-spacing`: `` `" `` ... `` `" `` in a macro body
      keeps the body's spacing (LRM 22.5.1): a token gets a space only where
      the body has white space before it, an argument taking the gap before
      its formal, so `` `include `"d/f`" `` looks for "base/x.svh", and an
      argument's own leading and trailing white space is dropped. A gap of
      several spaces still becomes one (slang keeps the width). uvm
      `files-nested.f`: 65 errors to 28; the rest come from the filelist,
      which slang cannot complete either (`tue_pkg`).
- [x] `bugfix/trailing-comma-lists`: an empty entry in a parameter override
      list, a named port connection list, a parameter port list or a port
      list of declarations is reported at its comma (LRM A.1.3, A.4.1.1,
      23.2.1), as slang does, and dropped where it would otherwise count, so
      `too-many-parameters` (at `:1:1`) and `mixed-port-connections` no
      longer follow from it. An empty ordered port connection stays (it is
      legal) and spans the `,` or `)` that ends it, so `too-many-ports` has a
      position. tiny-gpu: 27 errors to 23, all 7 syntax errors at the same
      place as slang's; the rest are integers assigned to unpacked arrays,
      which slang reports too.
- [x] `bugfix/instance-output-drivers`: an output or inout port connection
      drives what it connects to like a continuous assignment (LRM 6.5,
      23.3.3), so a variable on two instance outputs, or on one and an
      `assign`, `always_comb` or `initial`, is reported, at the places slang
      reports them. `.*` connections are not followed yet. A `$bits`-style
      type query in a select is constant (it was read as a variable).
- [x] `bugfix/interface-array-member`: `ifc_array.PARAM` on an unindexed
      interface-port array is one error, the member check's; elab no longer
      adds "parameter M_ID_W has no value" when the default binds to no type
      or has an error of its own (`defaultFails`, asked with `Query`). A
      parameter with no default is still reported. taxi: 2 errors to 1, the
      one slang reports too.
- [x] `feature/sformatf-constant`: `$sformatf` and `$psprintf` evaluate in
      constant expressions (`sema/sformat.go`): %d, %h/%x, %o, %b, %s, %c,
      %t, %e, %f, %g and %%, with field widths and the default widths of LRM
      21.2.1.3, each checked against slang's output. Too few or too many
      arguments, and %m/%v/%u/%z/%p/%l, are not constant. Noted under
      "Known differences" in `v2/README.md`. axi: the last 2 errors gone (0).

Missed errors (slang rejects, svparse is silent):

- [x] `feature/always-ff-exclusive`: what a continuous assignment or
      `always_comb`/`always_latch`/`always_ff` writes may be written by no
      other process, `initial` and `final` included (LRM 9.2.2.4), and
      `$readmemh`/`$readmemb` count as writes (LRM 21.4). A select by a
      non-constant index writes its longest static prefix (LRM 11.5.3), so
      `mem[a]` and `mem[b]` in two `always_ff` conflict; the select next to
      the variable decides. Matches slang on rsd (83 sites shared; svparse
      also reports each further write of a pair), taxi's and projf's RAMs;
      the soomrv and cva6 extras are in modules slang does not elaborate.
      Not yet: writes inside a called function (taxi `bin2gray`), and loops
      whose elements overlap: a for or foreach variable is taken as a
      constant part, where slang unrolls the loop (rsd `pipeReg`,
      `DCache.sv:954`).
- [x] `feature/static-init-automatic`: the initializer of a static variable
      may not read an automatic one (LRM 6.21). The AST now keeps lifetimes
      (`Variable.Automatic`, `Function`/`Task`/`Container.Lifetime`), and a
      variable takes its enclosing subroutine's or container's lifetime
      (class methods are automatic, LRM 8.6); loop variables are automatic
      (LRM 12.7.1, 12.7.3). Every finding matches one of slang's: SoomRV 50
      sites under `Top`, plus 4 in `CSR.sv`, which slang reports with CSR
      as top (it is in a generate branch `Top` does not take).
- [x] `feature/pattern-default-enum`: every item of an assignment pattern,
      `default:` included, is checked against its element's type (LRM
      10.9.2), in initializers, procedural and continuous assignments, so an
      integer into an enum member needs a cast (LRM 6.19.3). A key that names
      a type (`'{e_t: A}`) is a type key, no longer "no member". Skipped in a
      parameterized class (see `bugfix/class-assignment-checks`). SoomRV: all
      43 of slang's sites, plus 3 slang reports when their modules are tops.
- [x] `bugfix/pattern-key-simple-type`: a pattern type key with dimensions
      or a body (`'{logic [3:0]: 0}`) is reported where slang reports it (LRM
      A.6.7.1); signing stays allowed, as in slang. An unfinished pattern
      (`s_t q = '{x: 1,`) no longer takes the next declaration with it: a
      line that starts an item closes an open `'{` as it does `(` and `[`.
      Recovery limits lowered (`insert modport m (` and `insert specify (a[`
      3 to 2).
- [x] `bugfix/use-before-declaration`: a variable, net, parameter or enum
      member read above its declaration is an error (LRM 6.5: data is
      declared before it is used, apart from implicit nets; only task and
      function names refer forward, 3.12.1 and 13.7), as in slang. A later
      file of one compilation unit counts as later. SoomRV: 294 of slang's
      296 sites, plus 3 slang reports with other tops or once per line; the
      other 2 came with `bugfix/span-initializer-recovery`. taxi 2 and projf 1, matching slang.
- [x] `bugfix/span-initializer-recovery`: an error the parser reads past
      without losing anything (a unary operator after another, `!|(a)` for
      `!(|(a))`, LRM A.8.3; a pattern key with dimensions) is a soft error,
      and an expression parsed from its own span (a declaration initializer,
      a parameter value, a connection) keeps its tree when its only errors
      are soft, reporting each of them, as an assignment already did.
      SoomRV `InstrAligner.sv:30`: slang's last 2 use-before-declaration
      sites, so all 296 now match.
- [x] `bugfix/driver-wildcard-connections`: `.*` drives, from each output
      and inout port not connected by name, the signal of the port's name
      (LRM 23.3.2.4), so it counts as a driver like `.name`. Same 3 sites as
      slang on the probe; no corpus change.
- [x] `bugfix/driver-subroutine-writes`: what the functions an
      `always_comb`, `always_latch` or `always_ff` calls write, nested calls
      included, is written by that procedure, at the call (LRM 9.2.2.2,
      9.2.2.4); tasks are not followed, nor are `initial` or `always`. A
      static function's result and static locals are shared by all its
      callers (LRM 13.4.2), so two such procedures calling it conflict. taxi:
      `bin2gray` at slang's site (`taxi_axis_async_fifo.sv:654`); its
      `gray2bin[i]` waits for `bugfix/driver-loop-overlap`.
- [x] `bugfix/driver-loop-overlap`: writes of parts are compared by the
      elements, ranges and members they cover (LRM 11.5.3), a for or foreach
      variable taking every value its loop gives it, so two processes
      writing the same part conflict and disjoint parts do not. A process's
      writes of the same extent are one driver. rsd: the same 50
      file/variable pairs as slang (was 39); SoomRV and taxi: slang's sites
      (taxi `gray2bin` at `taxi_axis_async_fifo.sv:699`). Remaining
      differences are which end of a pair is reported (slang merges a
      process's adjacent parts) and SoomRV `ExternalAXISim.sv:261`, whose
      always_ff slang drops after a use-before-declaration error in it.

Lint false positives:

- [x] `bugfix/latch-casez-complete`: a `casez`/`casex` whose items cover
      every value of its selector is complete, its z/? (and for casex x)
      item bits matching either value (LRM 12.5.1); each item's matches are
      enumerated over its don't-care bits, for selectors of up to 16 bits.
      taxi: all 31 false `latch-inferred` gone.
- [x] `bugfix/unused-typedef-enum-members`: an enum typedef one of whose
      members is used is used, as slang counts it. taxi: all 50 svparse-only
      sites gone; ibex, cvw 1 each, soomrv 2.

From the six designs added for comparing tools (cvfpu, cv32e40s, zipcpu,
cva5, riscv-dv, tnoc; `scripts/tools.py`). cvfpu, cv32e40s and zipcpu are
clean in both tools. False errors:

- [x] `bugfix/class-qualifier-order`: `protected pure virtual function`
      (a class item qualifier before `pure virtual`) is illegal, the BNF
      putting `pure virtual` first (LRM A.1.9; slang: "'pure' must come
      first"), but it unsettled the rest of the class: 7 errors on tnoc
      (`env/common/tnoc_model_base.svh:103`). It is now reported once and
      parsed as the prototype it is, its qualifiers kept. tnoc 7 errors to
      3. Not checked yet, as slang does: `static` with `virtual`.
- [x] `bugfix/interface-slice-modport`: a slice of an interface array with
      a modport chosen, `bus[a:b].mp`, connected to an interface array port
      was `interface-port-mismatch` (tnoc `env/fabric/top.sv:68,80`). A
      modport may be chosen in the connection (LRM 25.5) and a slice may be
      connected (LRM 7.4.6, 23.3.3.5); both were accepted alone. The
      modport is checked as for a whole array. tnoc 3 errors to 1, the
      qualifier order above, which slang reports too.
- [x] `bugfix/top-interface-ports`: a top's interface port was reported
      only where it was passed to an instance, once per use, as "not an
      interface instance" (cva5 7). An interface port cannot be left
      unconnected (LRM 23.3.3.4), and nothing connects a top's: one error
      at the top now names them all, as slang has it, and the uses below
      are quiet. Tops nothing instantiates are reported too, as slang does
      them: axi 7 more (its `*_intf` wrappers), rsd 4. cva5 27 errors to 21.
      Of cva5's others, `dcache_inv.sv`'s use before declaration (LRM 6.5)
      is real, slang not elaborating that file; the `not-constant` index at
      `cva5.sv:624` and `cva5_config.sv:165` went with the next item.
      What is left of cva5 is real or elaboration-only: 17 errors, 10 of
      them `multiple-drivers` (see "Not a bug" below).
- [x] `bugfix/index-keyed-patterns`: an array pattern with index keys,
      `'{0: x, 2: y, default: z}`, was not bound: it was left alone and
      evaluated to an empty array, so a constant read from one was wrong
      with no diagnostic, and indexing it (`CONFIG.WB_GROUP[i][j]`, cva5)
      was `not-constant`. Index keys of a fixed-size array are now placed
      from its left bound, an index outside it or given twice is an error
      (LRM 10.9.1; slang agrees), and the items are bound as an assignment
      to the element. Not modelled still: type keys on an array, and a
      `default` value given to a packed subarray of a packed array (LRM
      10.9.1 applies it to each element in turn).
- [x] `bugfix/attributes-on-port-connections`: an attribute before a port
      connection, `(* async *) .port(sig)`, was a syntax error (common_cells
      `cdc_2phase_clearable`, core-v-mcu; 104 errors in common_cells). It is
      allowed before named and ordered connections (LRM A.4.1.1) and is
      dropped like one before a declaration. A comma inside an attribute no
      longer splits macro arguments or connections (LRM 22.5.1).
- [x] `bugfix/coverage-transition-repeat`: a coverage transition that is
      only a repetition, `bins b = (1 [*5]);` (also `[->n]`, `[=n]`), was
      taken for a parenthesised expression and was a syntax error (caliptra,
      opentitan). A transition set also no longer scans past `;` or into the
      next declaration, and a covergroup header stops at the next module or
      package; the truncation limit in `recovery_test.go` goes from 11 to 1.
      Still accepted, though illegal: `[*]` with no count in a transition.
- [x] `bugfix/sampled-function-clocking-event`: the optional clocking event
      of a sampled value function, `$changed(x, @clk)`, `$past(x, 2, ,
      @(posedge clk))`, was a syntax error (opentitan `prim_alert_rxtx`
      assertions). It is held as an `ast.ClockedProp` with no operand (LRM
      16.9.3). Not checked: that only a sampled value function takes one.
- [x] `bugfix/macro-stringify-escaped-quote`: `` `"\"%s\" == \"%s\"`" ``
      in a macro body (svunit's `FAIL_IF_STR_EQUAL`) lexed `\"%s\"`"` as one
      escaped identifier, which ran into the closing `` `" ``: the string
      never closed and the statement after the macro was lost. In a
      stringized text a backslash and a quote are an escaped quote (LRM
      22.5.1).

From the second corpus (`~/proj/sigilsbench/more`: PULP, opentitan, caliptra,
basejump, verilator's `test_regress`, ...). Checked against the BNF first:
verilator's tests include extensions that slang and the LRM reject, such as a
type reached through two instances (`typedef io.types.a_t t;`, LRM A.2.1.3
allows one hop) and a delay `#sub.delay`.

- [x] `bugfix/randomize-with-identifier-list`: `x.randomize() with (a, b) {
      ... }` and `with () { ... }` were syntax errors (LRM 18.7). The
      variables are in `ast.Call.WithVars`; a list of one stays in `With`.
- [x] `bugfix/class-typedef-qualifiers`: `local typedef` and `protected
      typedef` in a class were syntax errors, and `C #(T)::D::t` stopped at
      the second `::` (LRM A.1.9, A.2.2.1; verilator `t_class_*`). The
      qualifier is kept in `ast.Typedef.Access`; `static`/`rand` on a typedef
      is an error, as slang has it. Types named through `C #(X)::t` are the
      class's type parameter as declared (the overrides are not applied), so
      their arithmetic is no longer reported. Not done: the overrides
      themselves (a class is one type per declaration, see `Class`), and
      both `local` and `protected` on one declaration (LRM A.10 note 10).
- [x] `bugfix/anonymous-program-pathpulse`: `program; ... endprogram` (LRM
      24.6, A.1.11) and `specparam PATHPULSE$a$b = (reject, error);` (LRM
      30.9) were syntax errors. An anonymous program's items go to the
      enclosing scope; the error limit is in `ast.Parameter.ErrorLimit`.
      Still open from the verilator scan: `t_dpi_arg_inout_unpack.v` (a macro
      formal named `var`, not legal).
- [x] `bugfix/tagged-if-matches`: `a matches p &&& b matches q` (LRM 12.6,
      A.6.6) and non-ANSI interface ports, `ifc.mp name;` and `ifc name;`
      in the body (LRM 23.2.2.3, A.2.1.2), were errors; the second also made
      a duplicate-declaration error. The type is attached to the header port.
- [x] `bugfix/class-scope-param-override`: `Outer#(T)::Inner #(U) x;` was a
      syntax error; each class in a scope chain may be parameterized (LRM
      A.2.2.1). The last class's overrides are in `Type.ParamOverrides`; those
      between are not modelled. Not a bug, from the same scan:
      `t_constraint_dist_foreach_if.v` writes `(a dist {...})`, and `dist`
      is not allowed inside parentheses by A.1.10.
- [x] `bugfix/port-attributes-spaced-literal`: `(* attr *)` before an ANSI
      port (LRM A.1.3) was a syntax error (wb2axip), and `8 'hff` with white
      space between size and base (LRM 5.7.1) gave "invalid literal size".
      (`32'd` followed by a macro that gives the digits: see
      `bugfix/macro-supplied-digits` below.)
- [x] `bugfix/attribute-only-port`: `module m((* a *));` was accepted; an
      attribute with no port after it is an error (LRM A.1.3).

From the Surelog test corpus (`tests/*/dut.sv`, 1014 files, 9 differ from
slang; three of those are intended errors or a port missing from an empty
header):

- [x] `bugfix/macro-default-empty-call`: an empty actual, `` `D() `` or
      `` `D(, 3) ``, now takes the formal's default (LRM 22.5.1).
- [x] `bugfix/keyword-cast-pattern`: `parameter int A = int'{default: 1};`
      was a syntax error (a keyword type before `'{`, LRM A.8.4), and an
      integer atom was refused as a pattern target; it is a simple bit vector
      (LRM 6.11.1) of its width. A scalar `bit` or `logic` still is refused,
      as in slang.
- [x] `bugfix/matches-in-conditional`: `x matches p [&&& g] ? a : b` (LRM
      11.4.11) was a syntax error or kept raw in a statement. It is parsed,
      and a leftover `matches` in a statement is an error. Its entry left
      `invariants-baseline.txt` (13 stray cases). Left: the parenthesised
      `(x matches p) ? a : b`, which is not in the BNF and slang rejects.
- [x] `bugfix/event-expression-actual`: `p(a, posedge clk)`, `chk(@(posedge
      clk) a ##1 b)` and `.q(a |-> b)` as actual arguments were syntax errors
      (LRM 16.8.1, 17.3, A.2.5). Event expressions are held as a `ClockedProp`
      with no operand; a property or sequence is read again as one when an
      operator only those have follows the first expression.
- [x] `bugfix/property-prefix-actual`: an actual argument that starts with
      `not`, `##`, `nexttime`, `always`, `eventually`, `first_match`, `strong`
      and the like, `p(not a)` (LRM 16.8.1, A.2.10).
- [x] `bugfix/assert-after-bare-control`: `always @* assert (c);` (also
      `@name` and `#5`) stopped the block before the assertion (LRM 16.3, 9.4).
- [x] `bugfix/keyword-macro-name`: `` `define assert(c) ... `` (picorv32,
      Yosys) was "define not followed by a macro name". A keyword may name a
      macro, as in slang; a directive name is still an error.
- [x] `bugfix/delay-then-based-literal`: `dat = #1 'h10;` and `#100'b0` were
      read as a literal sized 1 or 100 (LRM A.2.2.3: a delay is an unsigned
      number). After `#` or `##` a number is not joined with the base.
- [x] `bugfix/macro-supplied-digits`: `3'h`N` and `8'b `N`, a base whose digits
      come from a macro (riscv, biriscv, or1200), were syntax errors. The
      parser joins them; LRM 22.5.1 substitutes text and 5.7.1 allows white
      space after the base. This replaces the earlier "not a bug" note:
      slang rejects it, the designs rely on it.
- [x] `bugfix/base-formal-argument`: `{4'h1, 8'h k8}` in a macro body, a formal
      as the digits of a based literal (verilator `t_sv_cpu_code`), reported
      "has no digits" before the formal was substituted.

From elaborating whole repos (`lint` over every file, `~/proj/sigilsbench/more`):

- [x] `bugfix/untaken-branch-checks`: the branch a constant `if` condition
      does not take was checked for what only evaluation shows wrong, such as
      a part-select that runs the other way (verilog-axi: 30 errors, all in
      the `else` of `if (SEGMENT_COUNT == 1)`). slang does not evaluate it
      either. Only the assignment check skips it; names are still checked.
- [x] `bugfix/size-cast-unknown-operand`: `W'(x)` with a constant `W` and an
      operand of unknown type said "W is a parameter, not a type" (opentitan
      `top_pkg::TL_AW'({dmi_req.addr, 2'b00})`). The operand is reported where
      it is; a known non-integral one gets its own message (LRM 6.24.1).
- [x] `bugfix/hierarchical-assign-lvalue`: `assign u.a.b = 1;` into an
      instance of an unknown module said "instance u cannot be assigned to"
      (opentitan's `ASSERT_*` macros); only the missing module is reported.
- [x] `feature/class-scope-overrides`: a type named through parameterized
      classes, `A #(4)::B #(byte)::t` (LRM 8.25), takes each class's overrides.
      The AST keeps every class's list (`Type.ScopeOverrides`, `QualifierSegment`)
      and sema resolves the typedef under an `Env` built from the chain, with
      un-overridden type parameters at their defaults. Before, the overrides
      were parsed and then ignored, even for one class.
- [x] `bugfix/embedded-covergroup-new`: `cg = new();` for a covergroup
      declared in a class was reported as assigning to a covergroup
      (`invalid-lvalue`); it is how the class's constructor makes it (LRM
      19.4). Now allowed in that constructor (in the class or out of it) and
      reported anywhere else, a derived class's constructor included, which
      the LRM excludes ("the new() method of the parent class") and slang
      allows. riscv-dv 296 errors to 12. Not caught, as before: assigning
      one through a handle (`c.cg = new` from outside the class).
- [x] `bugfix/queue-slice-bounds`: a queue's slice with variable bounds,
      `q[i:n-1]`, was `not-constant`; a queue's slice bounds may be any
      integral expressions (LRM 7.10.1). A fixed or dynamic array's slice is
      still a constant one, as slang has it. The type is worked out only for
      a select whose bound reads a variable. riscv-dv 12 errors to 0 (slang's
      7 are checks svparse does not make: `solve before` in a nested
      constraint, a string `inside` a byte set, a string in an integer
      concatenation).
- Not a bug: a variable given its first value in an `initial` block and
  written by an `always_ff` is `multiple-drivers` (cva5 `lfsr.sv:86`, 10 in
  all; rsd 94). No other process may write a variable an `always_ff` or
  `always_comb` writes, an `initial` included (LRM 9.2.2.2, 9.2.2.4), and
  slang reports it too unless given `--allow-dup-initial-drivers`. It looked
  slang-only because slang checks only what the top elaborates (cva5's
  `lfsr` is not instantiated under `cva5`) and because `tools.py` gave rsd
  `--error-limit=0` twice, which makes slang 12.2 print no errors. cva5's
  other svparse-only errors (7 `interface-port-mismatch`, 4
  `not-constant`, 5 `undeclared-identifier`) still need looking at.

## LRM suite (`lrmsuite/`)

Hand-written tests for every clause of IEEE 1800-2023, run through svparse v2,
the v0/v1 module, slang, Verilator and svlint (see `lrmsuite/README.md`).
`go run ./cmd/lrmsuite coverage` is the progress report. One branch per
chapter or annex; each ends by fixing or baselining what svparse2 gets wrong.

- [x] `feature/lrm-suite`: runner, clause index, baseline, chapter 5 (72 tests).
      svparse2 disagrees on 4 (zero-size literal, leading underscore, x mixed
      into decimal digits, backslash-newline in a string).
- [x] `bugfix/literal-digit-rules`: the four chapter 5 disagreements fixed in
      the lexer (zero size, leading underscore, x or z mixed into decimal
      digits) and in string decoding (backslash-newline, LRM 5.9). The
      baseline is empty.
- [x] `feature/lrm-suite-ch6`: chapter 6, data types (170 tests, 75 of 89
      clauses). slang agrees with all 170; svparse2 differs on 42, baselined
      with reasons (type() comparison, enum member checks, const, nettypes,
      strengths, string and enum method arguments).
- [x] `bugfix/type-reference-comparison`: `type(a) == type(b)` (and `!=`,
      `===`, `!==`) is a constant that is 1 when the types match (LRM 6.23);
      a vector ranged `[w-1:0]` matches the atom of that width (6.22.1 e);
      `parameter type T = type(x)`. LRM suite baseline 42 to 32.
- [x] `bugfix/enum-member-values`: an enum member's value must fit the base
      type, no two members share a value (increments and ranged members
      included), the base type is integral (LRM 6.19); string and enum
      built-in methods check their argument count (6.16, 6.19.5). LRM suite
      baseline 32 to 22.
- [x] `feature/lrm-suite-ch7`: chapter 7, aggregate data types (92 tests, 56
      of 60 clauses). slang agrees with 89; svparse2 differs on 27, baselined
      (packed struct and union member rules, queue and associative array
      method arguments, array shape checks).
- [x] `feature/lrm-suite-ch8`: chapter 8, classes (101 tests, 40 of 48 clauses). slang agrees with all; svparse2 differs on 31, baselined (virtual override signatures, abstract and interface class rules, extern definitions, constructor chaining).
- [x] `feature/lrm-suite-ch9`: chapter 9, processes (50 tests). slang agrees with all; svparse2 differs on 13, baselined (always_comb, always_ff and final restrictions, process::state).
- [x] `feature/lrm-suite-ch10`: chapter 10, assignments (42 tests). slang agrees with all but one syntax test; svparse2 differs on about 14, baselined.
- [x] `feature/lrm-suite-ch11`: chapter 11, operators and expressions (81 tests). slang agrees with all but one (unsized concatenation operand, a warning there); svparse2 differs on 26, baselined (real operand rules, replication and streaming checks, select checks, let checks, streaming constants).
- [x] `feature/lrm-suite-ch12`: chapter 12, procedural programming statements (45 tests). slang agrees with all; svparse2 differs on about 12, baselined (empty case, jump statement context, foreach rules, pattern variables in expressions).
- [x] `feature/lrm-suite-ch13`: chapter 13, tasks and functions (56 tests). slang agrees with all; svparse2 differs on about 13, baselined (function and constant function restrictions, argument binding and default rules, DPI export).
- [x] `feature/lrm-suite-ch14`: chapters 14 to 16, clocking blocks, interprocess communication and assertions (111 tests). slang agrees with all but two; svparse2 differs on about 50, baselined (clocking block rules, built-in class method arguments, event rules, sequence and property checks).
- [x] `feature/lrm-suite-ch17`: chapters 17 and 18, checkers and constrained random (94 tests). slang agrees with all but four, where it is lenient; svparse2 differs on about 40, baselined (checker restrictions, constraint rules, rand_mode and constraint_mode, randsequence checks).
- [x] `feature/lrm-suite-ch19`: chapters 19 to 22, coverage, system tasks, I/O and compiler directives (100 tests). slang agrees with all but a few lenient cases; svparse2 differs on about 30, baselined (coverage rules, system task arguments, constant system functions, preprocessor edge cases).
- [x] `feature/lrm-suite-ch23`: chapters 23 to 26, modules, programs, interfaces and packages (146 tests). slang agrees with all but two; svparse2 differs on about 50, baselined (port rules, nested modules, hierarchical constants, virtual interface assignment, package rules).
- [x] `feature/lrm-suite-ch27`: chapters 27 to 33, generate, primitives, UDPs, specify, timing checks, SDF and configurations (101 tests). slang agrees with all but two lenient cases; svparse2 differs on about 39, baselined (genvar and generate rules, gate and UDP checks, specify checks, config checks).
- [x] `feature/lrm-suite-ch34`: chapters 3, 4, 34 to 36 and Annexes A to E and G (about 330 tests, including one per reserved keyword). Chapters 1 and 2 and the C and VPI chapters and annexes are listed in lrmsuite/notapplicable.txt. slang agrees with all but a few lenient cases; svparse2 differs on the baselined entries.
- [x] `bugfix/lrm-false-rejects-1` and `-2`: all 24 false-rejects fixed (nested modules, process::state, pattern variables in ?:, constant streaming and $countbits, sign extension into unsigned parameters, signed packed structs, type keys in assignment patterns, virtual interface assignment, Annex E directives, protected envelopes, extern (.*) modules, user-defined nettype drivers, dist default, const cast, cg::get_coverage). svparse2 now differs only on the 331 false-accepts.
- [x] `bugfix/lrm-class-rules`: chapter 8 false-accepts (extends cycles and non-classes, static methods and this, super, constructor arguments and chaining, const properties, out-of-block signatures, interface class rules, class parameter counts); 28 of 31 fixed. Still open: distinct specializations of a parameterized class are one type, and a bare C:: on a parameterized class is accepted.
- [x] `bugfix/lrm-data-types`: chapter 7 false-accepts (packed and unpacked aggregate rules, packed dimensions, associative index and literal rules, built-in array method arguments, locator `with` clauses, system function arity, negative array sizes); all 26 fixed.
- [x] `bugfix/lrm-randomization`: chapter 18 false-accepts (rand and randc placement, constraint operands and calls, randomize and rand_mode arguments, randcase, randsequence arity); 25 fixed.
- [x] `bugfix/lrm-types-literals`: chapter 6 false-accepts (net data types and strengths, const, chandle, nettype, parameter kind overrides, `$cast`, real operands); 14 fixed.
- [x] `bugfix/lrm-assertions`: chapter 16 false-accepts (end labels, recursion, instance arguments, delay and repetition constants and ranges, temporal operator ranges, disable iff, missing clock, expect, sampled-value arguments); 22 fixed.
- [x] `bugfix/lrm-operators`: chapter 11 false-accepts (replication counts, empty inside, streaming operands, selects of expressions and scalars, real operands of `==?`, `++` in a continuous assignment, let recursion and arity); 14 fixed. An unsized operand of a concatenation stays a warning on purpose.
- [x] `bugfix/lrm-hierarchy`: chapter 23 false-accepts (non-ANSI port declarations, port defaults, inout and ref connection kinds, implicit named connections, repeated overrides, instance array widths, extern module ports); 12 fixed.
- [x] `bugfix/lrm-gates`: chapter 28 false-accepts (gate delay and terminal counts, strengths, duplicate instance names, instance array widths); 10 fixed.
- [x] `bugfix/lrm-sequential`: chapter 14 false-accepts (clocking blocks: defaults, events, skews, drives, clockvar names, cycle delays); 13 fixed.
- [x] `bugfix/lrm-procedural`: chapter 12 false-accepts (if conditions, qualifiers on else if, case items and defaults, matches patterns, foreach variables and dimensions, break in fork); 12 fixed.
- [x] `bugfix/lrm-misc-1`: chapter 9 and 13 false-accepts (procedure contents, end labels, disable targets, process class, ref and output actuals, static ref, const ref, parentheses of non-void calls, DPI exports); 21 fixed.
- [x] `bugfix/lrm-checkers-udps`: chapter 17, 29 and 19 false-accepts (checker ports, bodies and instances; primitive ports, tables and instances; covergroup options, bins, crosses and instance methods); 31 fixed.
- [x] `bugfix/lrm-misc-2`: chapter 10, 15 and 26 false-accepts (alias, procedural assign, compound real operators, interprocess classes, event operands, package imports, exports and contents).
- [x] `bugfix/lrm-misc-3`: chapter 3, 20, 22, 25, 27 and 30 false-accepts (time units, preprocessor directives, modports and virtual interfaces, path declarations, generate loops); 34 remain.
- [x] `bugfix/lrm-misc-4`: chapter 21, 24, 31, 32, 33, 35 and 36 false-accepts (DPI imports and exports, programs, configurations, timing checks, system call arity); 19 remain, each needing a larger design.
- [x] `bugfix/lrm-remaining-1`: forward typedef kinds, typedef use before declaration, automatic variables by hierarchical name, string argument defaults, bind name clashes; 14 false-accepts remain.
- [x] `chore/lrmsuite-coverage`: 135 more LRM suite tests and the descriptive clauses marked not applicable, so every clause is covered (984 / 984, 1,713 tests, svparse2 1,699 ok).
- [x] `bugfix/lrm-remaining-2`: class specializations are distinct types (8.25, typed mailboxes 15.4, bare `C::f()`), instance-owned struct types (6.22.2), array method comparisons in constraints (18.5.7), system tasks give no value (20.17); svparse2 1,708 ok, 5 false-accepts remain.
- [x] `bugfix/lrm-remaining-3`: generate block selects past the loop (27.6), defparams in a generate block that reach outside it (23.10.1), keywords left out by `begin_keywords` used as type names (22.14); svparse2 1,711 ok, 2 false-accepts remain (11.4.12 and 23.3, kept lenient on purpose).
- [x] `bugfix/lrm-remaining-4`: unsized numbers in a concatenation (11.4.12) and `.*` with no signal and no default (23.3.2.4) are errors; `'0` and `'1` in a concatenation stay a warning. svparse2 passes all 1,713 LRM suite tests, with an empty baseline.
- [x] Fix the svparse2 false-accepts in groups, each on its own bugfix branch, and cover the clauses that still have no test (lrmsuite coverage -missing).
- [x] `chore/lrmsuite-review`: the suite review's test and runner fixes. Four tests expected the wrong outcome (16.13.2, 18.5.5, 26.2, 23.5) and now follow the LRM; modport and ref port tests instantiate their module; unclear and duplicate tests removed; `error-line:` on every negative test and a `wrong-error` verdict; Verilator's elaboration `$error` counts; `baseline/slang.txt` rules on every slang disagreement. svparse2 1,700 of 1,712 ok, 12 baselined.
- [x] `bugfix/lrm-review-1`: multiclocked `|->` accepted (16.13.2), real constraint antecedents accepted (18.5.5), nets allowed in packages unless they carry an implicit continuous assignment (26.2), a wildcard import is not seen by references above it and a later declaration of a name it supplied is an error (26.3). LRM suite baseline 12 to 8.
- [x] `bugfix/lrm-review-2`: through a modport only the listed members are reachable (parameters and types excepted) and its inputs cannot be written (25.5); a ref port cannot be a net (23.2.2.3); `(.*)` with an ANSI extern declaration makes the header ANSI, so the body cannot declare those ports again (23.5). LRM suite baseline 8 to 4.
- [x] `bugfix/lrm-review-3`: errors placed on the construct at fault (an end label with no begin label, 9.3.4; a port default, 23.2.2.4; the second default of a case generate, 27.5); a recursive macro is reported at its use (22.5.1). svparse2 passes all 1,713 LRM suite tests with error lines checked, empty baseline.
- [x] `chore/lrm-clause-citations`: the 418 diagnostics that cite a clause were scored against the 1800-2023 text of the clause they name; 29 pointed at the wrong clause (alias 10.11, const properties 8.19, solve-before 18.5.9, soft constraints 18.5.13, timing check edges and notifiers 31.5 and 31.6, UDP initial values 29.3.3, gate terminals by gate kind, and others) and now cite the right one.
- [x] `feature/const-value-methods`: string and enum methods are evaluated as constant built-in method calls (LRM 11.2.1) and inside constant functions, including the string setters (LRM 13.4.3). lrmsuite 1715/1715.
- [x] `bugfix/automatic-nonblocking`: a nonblocking assignment to an automatic variable is an error (LRM 10.4.2, 13.3.2). lrmsuite 1716/1716.
- [x] `bugfix/cross-types`: a cross body declares CrossValType and CrossQueueType (LRM 19.6.1.3). lrmsuite 1717/1717.
- [x] `bugfix/typename-typedefs`: $typename resolves a typedef to the type it names, also inside arrays (LRM 20.6.1). lrmsuite 1718/1718.
- [x] `bugfix/modport-expression-ports`: a modport expression port, `.name(expr)`, is reached by its name through the modport (LRM 25.5.4). lrmsuite 1719/1719.
- [x] `bugfix/empty-always-final`: an always or final block whose statement is a lone `;` is an error (LRM A.6.2). lrmsuite 1721/1721.
- [x] `chore/lrmsuite-dedicated`: coverage counts clauses with a dedicated test (one citing at most two clauses), and all 984 have one; the omnibus tests are split, with elaboration checks where the answer can be computed; 69 misnamed tests renamed for the clause they cite, which lint now enforces. lrmsuite 1988/1988.

## M9: sigilsv2 adoption

- [x] After M1: bump svparse, no behaviour change (sigilsv2 imports the v2 module path; `chore/svparse-v2`)
- [x] After M3: semantic tokens, outline for procedural/generate blocks
      (sigilsv2 `feature/outline-procedural`, `feature/semantic-tokens`): the
      outline nests `always*`/`initial`/`final` (with their sensitivity) and
      generate constructs, merged with the declarations by range so
      `Declaration.Parent` and name resolution are untouched; semantic tokens
      colour every name the model resolves (legend of 11 types, declaration
      and readonly modifiers), from the same index as navigation, switchable
      with `semanticTokens`.
- [x] After M6: sema diagnostics, typed hover, sema-backed resolution
  - [x] Typed hover (sigilsv2 `feature/semantic-hover`, local `devel` only):
        hover keeps the index's declaration and adds the semantic reading of
        the position: resolved type, width, sign, constant value, and the
        width an assignment evaluates the enclosing expression at (LRM
        11.8.1). `sv.Index` now keeps each scanned file's tree
        (`Index.ASTs`); `internal/semantic` builds the sema model lazily per
        index generation (about 1.5 ms after an edit on the bench workspace).
        Indexing and didChange benchmarks unchanged.
  - [x] Sema diagnostics published alongside parse errors (sigilsv2
        `feature/sema-diagnostics`): sema, statement and elaboration
        diagnostics, grouped by file, debounced 400 ms after the index goes
        quiet, discarded if the index changed meanwhile, skipped for files
        that do not parse, switchable with `semanticDiagnostics` in
        `.sigils.yaml`. Gap found: undeclared names inside expressions are not
        reported by sema yet (also the largest group of undetected
        conformance negatives).
  - [x] Sema-backed definition and references (sigilsv2
        `feature/semantic-navigation`, flag `semanticNavigation`, default
        off): an index of every resolved name (identifiers, `pkg::name`,
        qualified and plain type names, module types, named port and
        parameter connections) plus declarations, built per generation. The
        handlers use it first and fall back to the lexical lookup. Compared
        against the lexical definition at every identifier: no disagreement
        on a sample workspace (68 positions) or on Chipview (949 positions);
        the model adds class members and declaration sites, and misses
        `import` lines and loop variables, which the fallback covers.
        References are checked to be a subset of the lexical ones. About
        11 ms to rebuild after an edit on the benchmark workspace.
- [x] After M7/M8: background elaboration, lint diagnostics (sigilsv2
      `feature/lint-diagnostics`): the debounced semantic pass elaborates the
      design and runs the lint rules on it, with suppression comments (the
      index keeps only `svparse:` comments), a `lint` section in
      `.sigils.yaml` (rules, ignore globs, enabled) validated against the rule
      names, and the same skip for files that do not parse. Indexing and
      didChange benchmarks unchanged.
- [x] Mark raw-span AST fields `Deprecated` (`chore/deprecate-raw-spans`):
      sigilsv2 first stopped reading them (`chore/parsed-expressions`: hover
      and completion text now print the parsed expressions with
      `ast.ExprString`, so `[W - 1:0]` rather than the token-joined `[W-1:0]`,
      which also mangled keyword operators). `Dim.Left/Right`,
      `Variable.Initial`, `Parameter/Port/Arg.Default`, `EnumMember.Value`,
      `ParamOverride.Value`, `PortConnection.Expr` and `Class.ExtendsArgs` are
      marked and stay populated.

## Conformance log

| Merged item | Conformance mismatches |
|-------------|------------------------|
| conformance-harness (parse stage; 1014 files) | 201 (59 undetected negatives, 53 parser gaps, 89 need UVM) |
| ast-walk-dump (no pipeline change) | 201 |
| expr-ast (no pipeline change) | 201 |
| expr-parser (parser not wired in yet) | 201 |
| lexer-spaced-based-literals | 201 |
| expr-fields (errors suppressed on purpose) | 201 |
| inline-aggregate-types | 185 (63 undetected negatives, 33 parser gaps, 89 need UVM) |
| subnode-spans (no pipeline change) | 185 |
| class-parameterization | 175 (65 undetected negatives, 21 parser gaps, 89 need UVM) |
| aggregate-leftovers | 171 (65 undetected negatives, 17 parser gaps, 89 need UVM) |
| nettype-interconnect-specparam | 165 (67 undetected negatives, 9 parser gaps, 89 need UVM) |
| lexer-trivia (no pipeline change) | 165 |
| stmt-ast (no pipeline change) | 165 |
| stmt-parser (not wired into declarations yet) | 165 |
| function-task-bodies (errors suppressed on purpose) | 165 |
| procedural-blocks (errors suppressed on purpose) | 165 |
| generate (structured nodes) | 165 |
| primitives (UDP syntax errors gone, none in corpus) | 165 |
| misc-items (default clocking test fixed) | 164 |
| sva (concurrent assertions as nodes) | 164 |
| constraints | 164 |
| covergroups (none in corpus) | 164 |
| sema-stmt (procedural assign extent fix) | 163 |
| elab-instances (no conformance stage yet) | 163 |
| elab-ports | 163 |
| elab-conformance (elaboration stage enabled) | 157 (61 undetected negatives, 7 parser gaps, 89 need UVM) |
| expr-diagnostics (body errors reported) | 156 (58 undetected negatives, 9 parser gaps, 89 need UVM) |
| undeclared-names (`CheckNames`) | 155 (57 undetected negatives, 9 parser gaps, 89 need UVM) |
| conformance-valid-rejects (escaped quote, `__FILE__`/`__LINE__`, macro `include`, `begin_keywords`, `SV_COV_*`, implicit constraints) | 146 (57 undetected negatives, 0 parser gaps, 89 need UVM) |
| conformance-directive-checks (`line, `timescale, `unconnected_drive, `pragma, `resetall, directive redefinition) | 133 (44 undetected negatives, 0 parser gaps, 89 need UVM) |
| enum-checks (member value width, x/z in 2-state, integer into enum, enum arithmetic) | 128 (39 undetected negatives, 0 parser gaps, 89 need UVM) |
| class-checks (abstract/interface new, pure members, unimplemented pure, extern constraint, built-in methods, randc rules) | 117 (28 undetected negatives, 0 parser gaps, 89 need UVM) |
| type-expr-checks (real select/edge, vectored, specparam in parameter, undefined typedef types, packed struct defaults, fork rules, stream width, `8'd-6`) | 105 (16 undetected negatives, 0 parser gaps, 89 need UVM) |
| randsequence-names (randsequence parsed into nodes; undeclared names and productions) | 101 (12 undetected negatives, 0 parser gaps, 89 need UVM) |
| init-pattern-and-class-scope (pattern initialisers checked; bare parameterised class scope) | 99 (10 undetected negatives, 0 parser gaps, 89 need UVM) |
| interface-class-rules (implements a type parameter, conflicting prototypes and type names, member type names in classes) | 94 (5 undetected negatives, 0 parser gaps, 89 need UVM) |
| last-negatives (zero-width part select per instance; simulation-only negatives deferred, not judged) | 89 (0 undetected negatives, 0 parser gaps, 89 need UVM) |
| sv-tests-refresh (upstream `d8906a6`; 1569 files, 554 of them template-generated) | 94 (5 undetected negatives, 0 parser gaps, 89 need UVM) |
| class-member-visibility (LRM 8.18 `local`/`protected` access) | 89 (0 undetected negatives, 0 parser gaps, 89 need UVM) |
| conformance-external and its fixes (default run unchanged; opt-in run of 1979 files with UVM and the cores) | 89 by default; 5 in the external run, all upstream |
