# Roadmap

Each checkbox is one branch. Take the next unchecked item and tick it when it
merges. If a session stops partway through an item, leave a short "Status:"
note under it. The history of how v2.0.1 was built is in git.

## In v2.0.1

- A parser for the whole language (IEEE 1800-2023), error tolerant and fuzzed.
- A semantic model: types, scopes, name lookup, typed expressions, constant
  evaluation, statement and name checks.
- Elaboration: the instance hierarchy, parameters, generate, ports,
  interfaces and `bind`.
- Lint rules with configuration and suppression, and the `svparse` command.
- An LRM test suite (`compliance/suites/lrm`) that svparse passes, with a test of its own
  for every applicable clause.

## Next

- [x] `bugfix/bits-of-nested-class-default`: keep the explicit empty
      argument list in `A#(9)::C#()::V` so the default type of C uses the
      enclosing specialization of A when sizing a variable with `$bits`
      (LRM 8.23, 8.25.1, 20.6.2). Reject selected value defaults that
      read a class property, including through a localparam. Only the
      value of a struct pattern item reads a variable, even when a key
      has the same name (LRM 6.20.1, 6.20.4, 10.9.2, 11.2.1).

- [ ] `bugfix/nonstatic-property-in-unused-nested-default`: in a nested
      `class C #(int M=A#(3)::z)`, slang rejects access to the enclosing
      class's nonstatic property `z` even for `A#(9)::C#(5)::V`.
      svparse accepts that unused default, as on devel. Check which access
      rules apply before specialization (LRM 8.23, 8.25).

- [x] `bugfix/bits-of-inherited-class-typedef`: resolve a typedef selected
      through a type parameter in the class specialization that declares it.
      Respect visibility and let `$bits` use its fixed size at elaboration
      (LRM 8.13, 8.18, 8.23, 8.25, 20.6.2).

- [ ] `bugfix/access-to-direct-class-typedef`: a module can still declare
      `B::vec v;` for `class B; protected typedef int vec; endclass` without
      an error. Check direct access to hidden typedefs (LRM 8.18).

- [x] `bugfix/unbased-unsized-parameter-width`: fill the implied 32-bit
      parameter range for a direct unbased unsized literal in a default
      or override (LRM 6.20.2, 6.20.4, 5.7.1).

- [x] `bugfix/type-comparison-dynamic-element`: reject a dynamic element
      in a `type()` comparison, including in generate headers where the
      instance supplies the array type (LRM 6.23).

- [x] `bugfix/driver-overlap-scaling-test`: check that disjoint writes leave
      no pairs to compare and benchmark the search at 20000 and 80000 writes.
      A pause on a busy machine no longer fails the test.

- [x] `bugfix/constant-array-query-fixed-type`: direct constant array
      queries diagnose a dynamic dimension in the first argument type,
      including when the selected dimension precedes it (LRM 20.7).
- [x] `bugfix/constant-array-query-dynamic-member`: direct constant array
      queries require fixed-size types even when dynamically sized data appear
      only in aggregate members (LRM 20.7, 6.24.3).
- [x] `bugfix/array-query-string-member`: constant `$size` counts the elements
      of a fixed unpacked array of strings or of structs with string members,
      whether given the array or its typedef. LRM 20.7 leaves the member case
      implicit. The string length can change (6.16) but the number of elements
      is fixed by the declaration (7.4.2). The dynamic byte array treatment
      in 6.24.3 is specific to bit-stream casts. A string type identifier
      itself is dynamically sized (20.7).
- [x] `bugfix/constant-array-query-dynamic-element`: direct constant array
      queries reject an element of a dynamic object anywhere in the first
      argument, even if its result has a fixed width (LRM 20.7, 6.23).
- [x] `bugfix/class-method-localparam-not-constant`: check local parameter
      initializers in methods with the class specialization's parameters,
      including unused declarations and nested blocks (LRM 6.20.4, 8.25).
- [x] `bugfix/type-operator-dynamic-element`: with `logic [5:0] rows[];`,
      `var type(rows[0]) v;` rejects a reference to an element of a dynamic
      object (LRM 6.23), as constant array queries do.
- [x] `bugfix/array-query-nested-dynamic-dimension`: reject a query of a
      variable-size dimension after the first, even in procedural code
      (LRM 20.7.1). Fixed dimensions on either side remain available.

- [x] `bugfix/shortreal-constant-conversions`: evaluate `$shortrealtobits`
      and `$bitstoshortreal` in constant expressions (LRM 11.2.1, 20.5).
- [x] `bugfix/unclosed-call-before-declaration`: in
      `module m; localparam B = $shortrealtobits( int sentinel; endmodule`
      recovery keeps `sentinel` and the end of the module (LRM A.8.2).
- [x] `bugfix/net-keyword-reg`: report `reg` directly after a net type
      keyword in net and port declarations, preserving the declaration and
      accepting an intervening strength or qualifier (LRM 6.7.1).
- [x] `bugfix/net-strength-without-initializer`: require a continuous
      assignment in the same declaration for each net declared with a
      drive strength (LRM 6.3.2).
- [x] `bugfix/drive-strength-list-length`: require two drive strengths on
      nets, continuous assignments, gates and UDPs while allowing charge
      and pull strengths (LRM A.2.2.2, A.3.2).
- [x] `bugfix/strength-values`: reject `pullup (highz1) (a);` and
      `assign (weak0,strong0) b=1;` even though both lists have legal
      lengths (LRM A.3.2, A.2.2.2).
- [ ] `bugfix/switch-drive-strength`: reject a drive strength on a switch
      such as `tran (strong0,strong1) (a,b);` (LRM 28.3.2, Table 28-2).
- [x] `bugfix/typed-net-call-recovery`: after `localparam B=$bits(`,
      keep `wire logic n;` or `wire logic #1 n;` on the same or next line
      and the items that follow (LRM A.2.1.3, A.2.2.3, A.8.2).
- [ ] `bugfix/unclosed-call-before-multiple-declarators`: in
      `module m; localparam B = $shortrealtobits( int a, b; endmodule`
      the comma stops the search for a semicolon, so recovery loses both
      variables and the end of the module.
- [ ] `bugfix/unclosed-call-in-concatenation`: after `localparam B = {f(`
      a same-line `int sentinel;` is lost. Recovery needs to distinguish
      a concatenation from a block that can contain more items.
- [ ] `bugfix/unclosed-call-after-type-argument`: `$bits(int;` can swallow
      a same-line declaration and `endmodule`. If the type starts a new
      line, `logic [7:0];` can instead be split off as a declaration.
- [ ] `bugfix/unclosed-call-in-inline-constraint`: a missing ')' in
      `void'(obj.randomize() with (x) { x < $bits(int; x > 5; });`
      can hide a variable declared after the statement.
- [x] `bugfix/shortreal-precision`: round constant conversions to `shortreal`
      to binary32 precision, including parameters, casts and function
      arguments and returns (LRM 6.12, 6.12.1, 6.24.1).
- [x] `bugfix/conditional-shortreal-type`: a conditional with shortreal and
      integral arms casts the integral arm to shortreal before widening
      or comparing the arms for an ambiguous condition (LRM 11.4.11).
- [x] `bugfix/arithmetic-shortreal-type`: arithmetic with shortreal and
      integral operands rounds the operands and result to shortreal
      before widening (LRM 11.3.1, 11.4.3, 11.8.1, 11.8.2).
- [x] `bugfix/ambiguous-real-conditional`: evaluate `1'bx ? 1.0 : 2.0` as
      0.0 instead of leaving the parameter without a value (LRM 11.4.11).
- [x] `bugfix/include-cache-comments`: an included file cached without
      comments is lexed again when a later call requests them. Calls sharing
      a `LexCache` agree with uncached preprocessing for either setting.
- [x] `bugfix/generate-iteration-boundary`: a loop generate (LRM 27.4) may
      run exactly `MaxGenerateIters` times. Report the limit only when its
      condition calls for another iteration.
- [x] `bugfix/nested-module-reads-the-outer-default`: a module, interface or
      program declared in another reads the names of the outer one as they are in
      the instance around it (LRM 23.4, 23.10): parameters, type parameters, and
      what rests on them, where it had the defaults (`Env.Outer`, `Env.home` in
      `sema`). What is shared between instances (bodies, specialization keys, the
      test for recursion) tells the outer values apart.
- [x] `feature/implicit-instances-of-nested-modules`: a nested module or program
      with no ports that nothing instantiates has one instance, named as itself
      (LRM 23.4, 24.3), which `defparam i.P` and `i.x` reach. An instantiation
      anywhere in the text is one, also in a block that is not there or in the
      module itself (LRM 23.3.1). One with a parameter that has no default has
      none (LRM 6.20.1), nor has an interface (LRM 25.3).
- [x] `bugfix/top-level-module-named-as-a-nested-one`: an instance of a nested
      module leaves a same-named top-level module eligible as a root
      (LRM 23.3.1, 23.4).
- [ ] `bugfix/bind-nested-instance-suppresses-root`: with a global `leaf`
      and a nested `leaf(input logic x)` in `outer`,
      `bind outer leaf u(1'b0);` suppresses the global `leaf` as a root.
      The bind places `u` in `outer`, where it instantiates the nested
      definition (LRM 23.3.1, 23.4, 23.11).
- [x] `bugfix/size-checks-with-the-defaults`: sizes and values that rest on a
      parameter are judged with those of each instance, selected generate block
      and specialization, not the defaults (LRM 23.10): assignment patterns (LRM
      10.9), packed unions (LRM 7.3.1), array concatenations of literals (LRM
      10.10), streams and slice sizes (LRM 11.4.14), aliases (LRM 10.11), gate
      arrays (LRM 28.3.6), array sizes (LRM 7.4.2), delay and repetition ranges
      and `$past` (LRM 16.7, 16.9), `ref` arguments (LRM 13.5.2), parallel paths
      (LRM 30.4.5) and `randc` types (LRM 18.4.2). What holds for any values is
      still reported where it is written (`Env.open`, `sema/valuerules.go`).
      Bodies written outside their class (LRM 8.24) are judged with each
      specialization, a `ref` argument with the specialization or instance the
      subroutine is reached through, and a stream as a source or a target (LRM
      11.4.14.3), in a continuous assignment too. `sema.Reach` keeps what a
      constant condition may rule out for the instances to say. A class declared
      in a module that names something by a hierarchical name is checked for each
      instance, from which the name starts (`Env.Within`). A constant `case` rules
      out its other items as an `if` does (LRM 12.5.2), and the expression of a
      modport (LRM 25.5.4), a signal of a clocking block (LRM 14.3) and a function
      called by a hierarchical path (LRM 13.4.1) have the types of the instance
      they are reached in. So has a member of an object of a class declared in
      another instance (LRM 23.6, 25.9; `looksAt` in `sema/specmember.go`). A type
      declared in a design element is a type of each instance of it (LRM 6.22):
      two are different where the paths to them are proven to reach two instances
      (`sameInstance` in `sema/classspec.go`).
- [ ] `bugfix/instance-named-outside-the-design`: a class or function of the
      compilation unit may name what is in an instance (LRM 23.6), but is checked
      with no place in the hierarchy (`checkOutsideDesign` in `elab`), so the name
      has the types of the module's defaults. False errors in `x = top.m.e` (LRM
      7.6), `top.m.e = '{1, 2, 3, 4, 5}` (LRM 10.9) and `r(top.m.d)` for a `ref`
      formal (LRM 13.5.2), where top.m gives a size another value than the
      default. The width in a stream (LRM 11.4.14, 11.4.14.3) is left unjudged
      where a parameter decides it, so a real error is missed there.
- [x] `bugfix/bits-of-a-hierarchical-name`: a direct scalar child member
      in `$bits(m.d)` uses the type under that instance's overrides before
      the parent finishes elaborating. The type is enough (LRM 20.6.2).
- [ ] `bugfix/bits-of-nested-module-instance`: `$bits(i.x)` through an
      implicit instance (LRM 23.4) uses defaults despite a defparam, and
      `$bits(u.x)` through an explicit instance can be left without a value.
- [ ] `bugfix/bits-of-a-class-member-with-hierarchy`: a class member declared
      `logic [$bits(s.x)-1:0] q;` has no known size when read as `m.k.q`
      outside its defining module (`displaced` in `sema/bind.go`).
- [ ] `bugfix/bits-of-a-longer-hierarchical-path`: extend early sizing of
      `$bits` beyond direct scalar module members to multi-hop paths,
      instance arrays and generate blocks (LRM 20.6.2, 23.6).
- [ ] `bugfix/names-with-no-type-by-path`: types of two instances are called
      different (LRM 6.19.3, 6.22) only where both paths begin at a known place and
      go through nothing but instances and generate blocks (`instanceOf` in
      `sema/classspec.go`). Not reported, though slang does: a path through an
      interface port (`z.ar = u.p.ar`) or a virtual interface; one that begins
      further up, also at the name of another module (`top.a.e = top.b.e` outside
      top); `$root.top.a.e = b.e`; an enumerator or a call through an index
      (`a.e = u[1].A`, `u[1].g(a.ar)`); a variable of a named block or subroutine
      there (`u[1].bl.x`, and `u.bl.x` of an unpacked type); a member through an
      array of handles or the result of a method (`u.kk[1].m`, `u.k.g()`); an
      argument that is no `ref` (`u.f(w.e)`); an instance of a module in itself; a
      type declared in the body of a generate loop (`h[0].e = h[1].e`). Elaboration
      knows the instance that a port or an upward name reaches: comparing those
      would find the first two.
- [ ] `bugfix/anonymous-types-of-one-position`: an anonymous type is of one
      declaration statement (LRM 6.22.1 c), but two are taken for one in these
      cases, where slang reports an error: a file with `enum {A, B} e;` included in
      two packages, two classes or two generate blocks (`g.e = h.e`), as `aggregateOf`
      in `sema/resolve.go` builds one type for a position; such a file included in a
      module, between two instances of it (`u.e = v.e`), as `declaredIn` in
      `sema/classspec.go` compares files; and two specializations of one class with
      such a member (`k1.e = k2.e`).
- [ ] `bugfix/objects-with-no-type-by-path`: a stream (LRM 11.4.14) is not judged
      for an element of an array or queue of handles in an object of another
      instance (`m.o.arr[1].q`), or for an object of a class declared in a loop
      generate block, named in its own module (`h[1].hk.hq`).
- [ ] `bugfix/ref-argument-of-a-packed-select`: a member of a packed structure, a
      bit or a part of a vector given to a `ref` formal is not reported: only a
      variable, a class property, a member of an unpacked structure and an element
      of an unpacked array may be (LRM 13.5.2). slang reports each.
- [ ] `perf/bodies-that-call-by-a-path`: a module that calls a function by a
      hierarchical path is checked for each of its instances, not once for all with
      the same parameters, because what it calls depends on where it is
      (`usedHierarchy`, LRM 23.8). tnoc is linted in 557 ms for 512 before.
- [x] `bugfix/drivers-with-the-defaults`: which part of a variable is driven, and
      by which generate blocks, is worked out for each instance (LRM 6.5, 11.5.3,
      23.10, 27.4, 27.5). The writes of a module are read from its text once
      (`Model.elementDrivers`) and judged by one rule in two places: the check of
      the source reports what is wrong for any values, and elaboration the rest
      (`Model.Drivers`, `elab.checkDrivers`), once for instances with the same
      values. Whether an assignment counts that a constant condition or a loop of
      no iterations keeps from being run is not settled by the LRM, and the rule
      is a choice of svparse (`sema/driverguards.go`). In an always_comb,
      always_latch or always_ff it counts where the text alone shows that two
      procedures written separately assign the same part, as 9.2.2.2.2 and
      9.2.2.4 read literally; it does not where that takes the values of an
      instance or iteration, or that of a constant or macro that a generate
      condition names, or between copies of one procedure, for which 10.4 is
      followed. In an initial or a plain always it does not count. slang leaves
      it out everywhere. The result, arguments and variables of a static function
      are shared by all its calls (LRM 13.4.2), so an always_comb, always_latch
      or always_ff that calls it conflicts with any other process that does (LRM
      9.2.2.2), and what a function assigns outside it is an assignment by each
      process that calls it. A module that is not elaborated (one with a
      parameter that has no default, or outside the tops asked for) is judged
      only by the first.
- [ ] `bugfix/drivers-of-other-kinds`: what a gate or a user-defined primitive
      drives (LRM 28.3, 29.8), the assignment in the declaration `uwire v = 1;`
      (LRM 6.6.2, 10.3.1) and the output of an instance that a `bind` makes (LRM
      23.11) are not compared with the other drivers of the variable or uwire
      net. slang reports each.
- [ ] `bugfix/patterns-where-nothing-judges-them`: a wrong number of items (LRM
      10.9) is not reported, with or without parameters, for a pattern in a port
      connection (`u(.x('{1, 1}))`), an argument of a task or method
      (`q.push_back('{1, 1})`), a `return`, a branch of `?:`, the body of a
      checker, or a pattern that is the target. Nor is a count for an array
      concatenation of anything but literals (`a3 = {i, i}`), or in an initializer
      or continuous assignment (LRM 10.10).
- [ ] `bugfix/ref-arguments-out-of-reach`: a `ref` argument of a wrong type (LRM
      13.5.2) is not reported where a parameter decides the type and the
      subroutine is found upward by its bare name (LRM 23.8.1): `module s; logic
      [2:0] v; initial f(v); endmodule` instantiated in a module with a
      parameter N and an `f(ref logic [N-1:0] x)`. Nor is one whose formal or
      actual has unpacked dimensions or is a string or an unpacked structure,
      with or without parameters, nor one of a
      class in the compilation unit that calls by a hierarchical name.
- [ ] `bugfix/specializations-named-elsewhere`: the body of a class is not
      judged with the values of a specialization named by a static call in
      another specialization: `Outer#(4) obj;` with `return Inner#(W)::f(b);`
      in its method misses `localparam int N = a + W;` in the static function
      `f(int a)` (LRM 8.10, 8.25, 6.20.4). slang reports it. Also missed is
      one named only in a generate header: `if (C#(4)::K) begin : g end`,
      and likewise the expressions of a generate case or loop (LRM 27.4,
      27.5). The assignment checker leaves those headers to elaboration.
      It also misses a specialization named only by a type inside another specialization
      (`class d #(int M = 1); c #(M)::t x; endclass`): in `class c #(int N = 1);
      typedef int t; int a [N-3]; endclass` as `c #(3)` the size of zero is missed
      (LRM 8.25, 7.4.2). Following types from class to class resolves them anew at each
      step, so a long chain (`TestSpecializationLoopThroughManyClasses`) needs
      them remembered first.
- [ ] `bugfix/stream-of-dynamic-parts`: an unpack stream that has a queue or
      dynamic array beside parts of a fixed size is not compared with its
      source, though the fixed parts alone may need more bits: `{>>{q, l}} = w;`
      with 64 bits in l and 3 in w (LRM 11.4.14.3, 11.4.14.4).
- [ ] `bugfix/stream-as-an-operand`: a stream that is an operand without a cast
      is not reported (LRM 11.4.14): `y += {>>{x}};`, `y = {>>{x}} + 1;`, `y =
      {8'b0, {<<{x}}};`. slang reports each.
- [ ] `bugfix/errors-in-a-branch-not-taken`: in a branch of a constant `if` that
      is not taken an assignment, argument or comparison of incompatible types is
      not reported (LRM 7.6, 8.22, 13.5), which it is in an item of a constant
      `case` that is not taken: `if (0) i = some_struct;`. slang reports both. Nor
      is a `ref` argument of another type (LRM 13.5.2) where a parameter decides
      the type: `if (N == 8) f(v);` with a `logic [7:0] v` and `f(ref logic [N-1:0]
      x)`, in an instance with an N of 4.
- [ ] `bugfix/past-in-procedural-code`: `always @(posedge c) z <= $past(a, 0);` is
      not reported: the number of ticks is one or more (LRM 16.9.3). Only
      assertions are looked at, and not the sequences and properties of a
      clocking block, whose ranges (`##[3:1]`, LRM 16.7) are not looked at either
      (`clocking cb @(posedge c); property p; a ##[3:1] a; endproperty
      endclocking`, LRM 14.3).
- [ ] `bugfix/property-of-a-clocking-block`: `assert property (cb.p);` with p
      declared in the clocking block cb (A.6.11: clocking_item) is an error that
      cb has no signal p (LRM 14.7). slang accepts it.
- [ ] `bugfix/alias-of-a-select`: the widths of an alias are not compared where a
      member is a select: `wire [7:0] a; wire [2:0] b; alias a[3:0] = b;` (LRM
      10.11), with or without parameters.
- [ ] `bugfix/ranges-from-a-formal`: a range or number of ticks that rests on a
      formal argument is not judged with the actual: `sequence q(w); a ##[2:w] a;
      endsequence` as `q(1)` (LRM 16.7, 16.8).
- [ ] `bugfix/stream-in-a-parameter`: a stream too wide for the type of a
      parameter is not reported: `localparam logic [2:0] P = {>>{8'd1}};` (LRM
      11.4.14, 11.4.14.3).
- [ ] `bugfix/range-of-eventually`: `s_eventually [3:1] b` and `eventually [3:1]
      b` are not reported. slang rejects both, but LRM 16.12.13 does not say
      that the range runs from low to high, as LRM 16.12.11 does for `always`:
      it needs a reading of LRM 16.7 and A.2.10 first.
- [ ] `bugfix/out-of-block-body-of-a-nested-class`: `function void s::c::f();`
      for the class c in the class s is a false syntax error (LRM 8.23, 8.24,
      A.2.6: function_body_declaration takes a class_scope). slang rejects it
      too.
- [ ] `bugfix/default-pattern-value-in-a-pattern`: a false error on legal code:
      `logic [1:0] e [2][3] = '{default: '{1'b1, 1'b0}};` is said to give no value
      for element 2. The value of `default:` is for each element that is a vector,
      found by descending into the subarrays (LRM 10.9.1), not for a subarray.
- [ ] `bugfix/type-parameter-operand-rules`: rules on the type of an operand are
      not applied to a type parameter in an instance: a select of a scalar or real
      (`T e; z = e[0];`, LRM 11.5.1), `%` of a real (LRM 11.3.1), an event trigger
      or a clock of a wrong type. `T e; e = {1, 2};` is a false error of unsized
      constants (LRM 11.4.12) where `T` is given an array (LRM 10.10).
      A procedural `$size(T)` also misses a dynamically sized type identifier
      when the instance gives `T` an array of structs with a queue (LRM 20.7).
- [ ] `bugfix/foreach-over-an-int`: `foreach (a[i])` over `int a` and `foreach
      (a[i, j])` over `int a [2]` are errors here and not in slang. An `int` "is
      not a packed array" but is selected from "as if it were" (LRM 7.4.1), and
      12.7.3 asks for a packed or unpacked array: it needs a ruling first. Three
      tests hold the present reading (`12.7.3-foreach-of-scalar.sv`,
      `12.7.3-foreach-too-many-variables.sv`,
      `18.5.7-foreach-too-many-variables.sv`). Where a type parameter gives the
      `int`, nothing is said.
- [ ] `bugfix/unique-list-contents`: a member of a `unique` list that is no
      variable (`unique {a, 5}` with an `int a`), one that is `randc`, and one that
      is neither integral nor real (`string s, t; unique {s, t}`) are not reported,
      nor is anything in the list of an inline constraint, `o.randomize() with
      {unique {a, r};}` (LRM 18.5.4).
- [ ] `bugfix/real-where-bits-or-equivalence-are-needed`: a stream into or from a
      `real` (`r = {>>{a}}`, `{>>{a}} = r`, LRM 11.4.14, 11.4.14.3) and a `real`
      given to a `ref int`, or the reverse (LRM 13.5.2), are not reported, with or
      without parameters.
- [ ] `bugfix/type-of-a-type-parameter-class`: `class Mid #(type P = Base #(2));
      P::t pp; endclass`, with a typedef t in Base, is a false "unknown type t"
      (LRM 8.23: a type parameter may be the prefix). Already so on devel.
- [ ] `bugfix/variable-in-an-inout-modport`: with `logic r;` in an interface,
      `modport q(inout .y(r));` and `modport p(inout r);` are not reported. A
      modport expression is to be legal for the kind of port (LRM 25.5.4, see
      23.3.3), and a variable is on neither side of an inout port (LRM 23.3.3.2).
      No clause says so in as many words of the simple form. slang reports both.
- [ ] `bugfix/counts-of-a-parameter`: not reported in an instance: a replication of
      zero alone or less than zero (`{N{1'b1}}`, LRM 11.4.12.1), a size cast to no
      bits (LRM 6.24.1), a negative delay `##N` (LRM 16.7) and a negative bound of
      a queue (LRM 7.10).
- [ ] `bugfix/struct-type-as-a-parameter-value`: a false syntax error on `m
      #(struct {int a;}) u();` (LRM 23.10, A.8.3: param_expression may be a
      data_type).
- [ ] `bugfix/defparam-of-an-array-instance`: `defparam u[1].P = 9;` of `i u [2]
      ();` is ignored without a word, a silent wrong value (LRM 23.10.1), so that what is
      only wrong or right with that value, such as two drivers, is judged with the
      default. devel does the same.
- [x] `bugfix/nested-module-checked-as-part-of-the-outer`: a nested module,
      interface or program is an element of its own: what goes over the body of
      an instance leaves it out (`Node.Body` in `elab`), for assignments,
      part-selects, enums and lint alike, and its instances are checked with
      their own names and values (LRM 23.4, 23.9). In one that has no instance
      only what is wrong whatever the parameters are is reported.
- [ ] `bugfix/nested-element-with-no-instance`: in a nested module that has no
      instance an error is not reported where a parameter decides the size of a
      type that is wrong with any size (`int z [V]; string a; initial a = z;`
      with a V that has no default, LRM 7.6), or a select is wrong for each value
      (`v8[1 +: V-W]` with `V = W` around it, LRM 11.5.1). The lint rules that need
      types and drivers do not look into such a module.
- [x] `bugfix/drivers-of-several-instances`: a nested module that assigns a
      variable of the one around it drives it once for each of its instances, and
      so do the instances of a module that writes a variable of a package or of
      `$unit` (LRM 6.5, 23.4). Done with `bugfix/drivers-with-the-defaults`. slang
      reports each only between instances with different parameter values.
- [ ] `bugfix/drivers-of-an-instance-array`: a variable of one bit, or a whole
      variable, connected to the output of each instance of an array has as many
      drivers: `logic v; d u[2] (.o(v));` (LRM 6.5, 23.3.3.5). slang reports it.
- [ ] `bugfix/drivers-of-overlapping-members`: two drivers of the same bits by
      other names are not compared: two members of a union (`u.a`, `u.b`), or a
      member of a packed structure and a bit-select or part-select of it (`s.a`,
      `s[7:4]`) (LRM 6.5, 7.2.1, 7.3). slang reports both.
- [ ] `bugfix/drivers-in-loops-not-worked-out`: an index with the variable of a
      procedural loop stands for the elements the loop comes to where the values are
      worked out (`sema/driverloops.go`, `sema/driverwalk.go`). That is a choice of
      svparse: by the words the longest static prefix ends before the index (LRM
      11.5.3), and that is what is taken where they are not worked out, since a bound
      or step is a variable or the body changes the variable. So `for (int i = 0; ;
      i++) begin if (i == 4) break; v[i] = 0; end` and a body that changes i by
      constants alone are taken to write any element, as slang takes the first. A
      `foreach` is taken by slang to write any element, and by svparse those that the
      loop has.
      An index that is x or z in one iteration (`v[6/i]` for an i from 0) leaves what
      the others write unknown too, so nothing is reported; slang goes by the others.
- [ ] `bugfix/drivers-by-constants-without-a-value`: an index or loop bound that is
      constant (LRM 11.2.1) and that constant evaluation has no value for hides what
      is written, as it is not known: a built-in method called without parentheses
      (`v[X.next]`, `i < x.num`), which `localparam int p = X.next;` reports as not
      constant too, a `let` (LRM 11.12), and a parameter through a virtual interface
      or an object handle (`vif.W`, `obj.P`). slang has values for these.
- [ ] `bugfix/constant-index-of-a-continuous-assignment`: `assign v[x.last()] = d;`
      is reported as an index that is not constant (LRM 10.3.2), though the value of
      the method does not depend on that of x (LRM 11.2.1). `constancyOf`
      (`sema/driverconst.go`) has the rule.
- [x] `bugfix/drivers-under-a-loop-variable`: a condition or `break` on the variable
      of a loop leaves out the elements it does, in an always_comb, always_latch or
      always_ff as in any other procedure (LRM 9.2.2.2, 11.5.3): the shift register
      `always_ff @(posedge c) for (int i = 0; i < 4; i++) if (i < 3) e[i] <= e[i+1];`
      beside `always_ff @(posedge c) e[3] <= d;` is legal, as slang has it. Done with
      `bugfix/drivers-with-the-defaults`, which made more of these errors.
- [ ] `bugfix/drivers-never-both-run-at-a-parameter`: `always_ff @(posedge c) if (N)
      s[P] <= 0;` beside `always_ff @(posedge c) if (!N) s[P] <= 1;` is not
      reported, though the same on `s[1]` or `s` is: with P a parameter it takes a
      value to see that the two overlap, and that value also says that only one is
      run. That follows from the rule in `sema/driverguards.go`; the literal text
      (LRM 9.2.2.4) leans to an error. slang reports neither.
- [ ] `bugfix/drivers-in-a-loop-that-a-break-ends`: a loop whose own condition holds
      for more than 65536 iterations is not worked out, though a `break` ends it
      early (`counted` in `sema/driverloops.go`), so a conflict in `for (int i = 0; i
      < 100000; i++) begin if (i == 16) break; v[i] = d; end` is missed (LRM 6.5).
      slang reports it.
- [ ] `perf/drivers-in-a-loop-with-many-jumps`: the time for a variable with a conflict
      grows with the square of the number of jumps in a procedural loop, such as
      `if (i == k) v[i] <= d; else if (x) continue;` repeated 2000 times.
- [ ] `bugfix/drivers-past-a-limit`: what loops write is worked out up to a limit
      (`sema/driverindex.go`), and a conflict past it is missed. Each assignment in
      the source, and each call that leads to one, has 4K units of work over all
      instances (`ownWork`), and may take up to 256K more of the 1M that all in a
      design share (256K for the check of the text of one module). One unit is 32
      values of an index or condition that is sums, products, shifts, comparisons and
      logical and bitwise operators of loop variables and constants; any other index
      (`$clog2(i)`) takes two for each value, and one that calls a function, another
      condition, or an iteration of a loop that does not count by a constant takes
      four. `if (i != j) m[i][j] = 0;` over 100 by 100 takes about 1K. One loop may run
      65536 times, and a variable is not judged with a million separate parts in one
      instance (`maxVariableSpans`).
- [ ] `bugfix/syntax-error-on-a-final-deferred-assertion`: `initial assert final (a);`
      without a `begin` around it is a false syntax error (LRM 16.4, A.6.10).
- [ ] `bugfix/initialized-variable-with-a-continuous-assignment`: `logic v = 0;
      assign v = 1;` is not reported, though an initialization in the declaration
      counts as a procedural assignment (LRM 6.5). slang and Verilator report it.
- [ ] `bugfix/drivers-through-an-interface-port`: what a function writes that an
      always_comb, always_latch or always_ff calls through an interface port
      (`a.g2(i)`) is not compared with the other drivers: the variables of the
      interface it assigns, and its own result and variables if it is static (LRM
      6.5, 9.2.2.2, 25.7). slang and Verilator report a variable of the interface
      that also has a continuous assignment.
- [ ] `bugfix/drivers-through-a-class-method`: what a static method of a class writes
      outside it is not compared with the other drivers: `always_comb C::g();` with
      `v = 1;` in `g`, beside `assign v = 0;`, is not reported, nor is a call through
      a handle (LRM 6.5, 8.10, 9.2.2.2). slang reports both.
- [ ] `bugfix/generate-condition-by-a-macro-argument`: what is given to a macro as an
      argument is not told from what is written in place, so `` `W(1) `` with a
      `` `define W(a) a `` counts as the literal 1 for a generate condition (see
      `byLiterals` in `sema/drivers.go`): ``always_comb if (`W(0)) v = x;`` beside ``if
      (`W(1)) assign v = 0;`` is an error, though a macro counts as a named value.
- [ ] `bugfix/drivers-of-an-interface-by-several-instances`: two instances that drive
      one variable of an interface through their ports, `assign b.x = a;` in a module
      that two instances connect to the same `bi b ();`, are not reported, nor are
      two modules that do (LRM 6.5, 25.3). slang reports both.
- [ ] `bugfix/drivers-never-run-in-other-forms`: in an initial or a plain always,
      what is never run is no driver, but it still counts, so that legal code is
      reported, under a pattern that a constant does not match (`if (P matches 1)`),
      in a `for` whose variable is declared before it (`for (i = 0; i < P; i = i +
      1)` with a P of 0), after a `for` whose condition is a constant that is true
      (`for (int j = 0; 1; j++)`), after an `expect` whose actions both leave, and
      after a `case` with no default whose items all leave and name every value of
      its expression by ranges, by wildcards, or of a signed type. devel reports each
      in a procedure, and slang accepts the `for` with the constant condition and the
      `case` with wildcards or a signed type.
- [ ] `bugfix/driver-after-a-block-disabled-from-another-module`: what follows a block
      that never ends is not counted where only another module disables the block
      (`disable u.b;`), or kills its process, so that a conflict is missed (LRM
      9.6.2, 9.7); devel reports it.
- [ ] `bugfix/other-callers-of-a-function`: what a function writes is compared with
      the other drivers where a procedure, the value of a continuous assignment or an
      input port calls it (LRM 9.2.2.2, 13.4.2), and not where one of these does: a
      terminal of a gate or primitive (LRM 4.3 counts these as processes), a
      covergroup, a deferred assertion in a module (LRM 16.4.3), a task that a
      procedure calls, the default value of an argument (LRM 13.5.3), the delay of a
      continuous assignment, or an index in its target or in an output port
      connection. slang reports all but the task.
- [ ] `bugfix/drivers-in-a-function-called-by-a-hierarchical-name`: what a function
      writes is not looked at where it is called through an instance or a module,
      `t u(1); always_comb u.f(1); assign u.v = 2;` or `initial top.f(1);` beside an
      always_comb that writes what f does, nor is the result of a static one that two
      always_comb call so (LRM 9.2.2.2, 13.4.2, 23.6). slang reports each.
- [ ] `bugfix/drivers-by-a-procedural-continuous-assignment`: `initial assign v =
      1;` is not compared with the other drivers of v, though it "is considered a
      procedural assignment" (LRM 6.5, 10.6.1). slang reports it.
- [ ] `bugfix/drivers-by-a-stream`: a streaming concatenation that is the target,
      `{<<{v}} = s`, is not taken to write v, in a procedure or a continuous
      assignment (LRM 6.5, 9.2.2.2, 11.4.14.3). slang reports it.
- [ ] `bugfix/drivers-by-an-output-argument`: a variable given to an `output`,
      `inout` or `ref` argument of a task or function, `initial t(v);`, is not taken
      for assigned by the caller (LRM 6.5, 9.2.2.2, 13.5). slang reports it.
- [ ] `bugfix/drivers-in-a-checker`: two drivers of a variable of a checker, such as
      two always_ff or an always_ff and an `assign`, are not compared (LRM 17.5,
      17.7). slang reports them.
- [ ] `bugfix/drivers-by-a-system-task-in-a-function`: what `$readmemh` or another
      system task writes in a function that an always_comb, always_latch or
      always_ff calls is not taken for written by the procedure (LRM 9.2.2.2).
      slang reports it.
- [ ] `bugfix/drivers-by-hierarchical-name`: two drivers of a variable in an
      instance, written from outside, are not compared: `assign i.x = 1; assign i.x
      = 2;` with i an instance or a nested module with an implicit one (LRM 6.5,
      23.6). slang reports them.
- [ ] `bugfix/drivers-of-a-variable-named-by-scope`: two drivers of a variable
      named by its scope are not compared: `package p; int v; endpackage module
      top; assign p::v = 1; assign p::v = 2; endmodule`, and the same with
      `$unit::v` (LRM 6.5, 26.3). By the bare name they are. slang reports both.
- [ ] `bugfix/drivers-in-a-subroutine`: what a task writes is not compared with a
      continuous assignment, `int v; task t(); v = 1; endtask assign v = 2;`, nor is
      what a function writes that nothing calls, or only the initial value of a
      variable does (LRM 6.5). slang reports each.
- [ ] `bugfix/assign-to-an-instance-in-a-block`: a write to a whole instance is
      reported by the source check only where that is certain to be one (LRM
      10.4). Missed, where slang reports each: an instance in a generate block
      (`g.u = 1`, `g[0].u = 1`) or in an element of an instance array (`u[1].v =
      1`), a module declared in the nested one that `u` is of (`u.j = 1`), and a
      module connected to an output (`d x(.o(top.a));`).
- [ ] `bugfix/virtual-nested-interface`: `virtual ii v;` with `ii` an interface
      nested in the module around it is a false error, "not an interface" (LRM
      25.9, 23.4). Already so on devel.
- [ ] `bugfix/bound-name-imported-by-use`: `import p::*; initial c = 1;` in `m`
      imports `c`, so `bind top.u chk c();` into an `m` clashes with it (LRM
      23.11, 26.3), which is not reported. An explicit import and an implicit
      net are. slang reports each.
- [ ] `perf/binds-into-many-instances`: binds take longer to elaborate than they
      did before nested targets: 60 into 10,000 instances (600,000 bound ones)
      2.0 s against 1.2 s, 400 into 500 instances 2.9 s against 1.5 s, and 4,000
      into one module each 0.8 s against 0.56 s. The last grows faster than the
      number of binds, and did before.
- [ ] `bugfix/nested-module-name-hidden-by-a-block`: with `if (1) begin : f end`
      in the scope of `f u();`, or one between it and the nested module `f`, the
      name is not found to be that of the nested module: the instance is of an
      unknown module, or of a top-level `f`. slang passes over the block. LRM
      3.13 has both names in one name space and 23.9 takes the nearest, so it is
      not clear that this is legal.
- [ ] `bugfix/write-by-an-upward-name-of-several-scopes`: `ram.q = 1` in a module
      `drv`, where `q` is an instance, a parameter or a task of the top-level
      module `ram`, is reported only if no other scope is called `ram`: with one,
      only elaboration knows which is meant (LRM 23.8), and it does not look at
      what a write ends at.
- [ ] `bugfix/clockvar-in-a-port-connection`: a clockvar connected to a port of an
      instance, also a bound one, is not checked: `chk c(cb.q);` writes `cb.q` by
      a continuous assignment if the port is an output, which only a synchronous
      drive may (LRM 14.16, 23.3.3.2), and reads it if the port is an input,
      which is illegal of an output clockvar (LRM 14.3). Nor is an output port
      connected to the clocking signal `q` itself (LRM 14.16.2). slang reports
      each.
- [ ] `bugfix/blocks-that-lack-an-upward-name`: with `begin : i int x; ... i.y`,
      where the instance above is called `i` and has a `y`, LRM 23.8 step a makes
      the block the one meant, an error. It is reported only if no scope further
      out has the name, as slang does; a write is reported (LRM 10.4).
- [ ] `bugfix/names-from-the-root-that-are-not-checked`: `$root.top.g[1].x` and
      `u[1].x`, with an index, that lead nowhere, a name through a generate block
      that is not there, `$root.top` alone as a value, and `$root.m.x` in a nested
      element with no instance if `m` is no top are not reported (LRM 23.6).
      slang reports the first three.
- [ ] `feature/statement-labels-as-scopes`: `l: begin int x; ... end` and `l: for
      (int i = 0; ...)` name the block `l`, and any other statement with a label
      is in a block of that name (LRM 9.3.5), but the model has no scope for it.
      So nothing of what a name goes on to after a label is checked.
- [ ] `bugfix/names-by-the-function-they-are-in`: `f.y` in `function int f`, which
      has no `y`, is not reported. Only a structure or union returned has members
      (LRM 13.4.1). slang reports it.
- [ ] `bugfix/edge-in-a-list-of-arguments-as-source`: `A0(00 or edge 0);` is printed
      as `A0(00 or @(edge 0));`, which is a syntax error (found by
      `FuzzParseStmtNeverPanics`).
- [ ] `bugfix/automatic-variables-by-a-block-name`: in an automatic subroutine or a
      class method, `begin : b int x; b.x = 1; end` names an automatic variable
      hierarchically (LRM 6.21), which is reported only for a name that begins at
      the subroutine. slang reports it.
- [ ] `bugfix/interface-by-a-hierarchical-name`: `chk k(top.c);`, with an interface
      instance `c` in `top`, is said to connect no interface instance, a false
      error, also with a bound `c`. slang accepts it (LRM 25.3, 23.6).
- [ ] `feature/constant-index-in-a-bind-target`: `bind top.x[0+1] chk c();` is an
      unknown target: only an index that is a number is understood, though it is
      a constant expression (LRM A.9.3).
- [ ] `bugfix/bind-instantiates-its-own-target`: `module k; endmodule bind k k
      c();` in `top`, with no other instance of `k`, gives `k` its implicit
      instance and then reports `top.k.c` as underneath a bound one. Taken as
      written in `k`, the instantiation leaves `k` with no implicit instance
      (LRM 23.4, 23.11), so there is nothing to bind into; slang does that. The
      clause does not settle it. `bind top.k k c();` is accepted and binds.
      Two that make each other's target are alike: `module a; endmodule module
      b; bind a c p(); endmodule module c; bind a b q(); endmodule` in `top`
      reports each directive twice, and slang accepts it.
- [ ] `bugfix/bind-clash-in-a-module-with-no-instance`: `bind m chk c(); bind m
      chk c();` is reported only if the design has an instance of `m`, though
      the names clash whatever it is (LRM 23.11). slang reports it.
- [ ] `bugfix/extern-non-ansi-header-connections`: with `extern module m(a, b);
      module m(.*); input a; output b; endmodule`, the example of LRM 23.5, only
      the number and names of the connections of `m u(x, y);` are checked. The
      ports are no symbols of the module, so a width or direction that is wrong,
      or an expression at a null port, is not reported.
- [ ] `bugfix/extern-declaration-visibility`: an extern declaration nested in one
      module is compared with a module of the same name in another, though it is
      visible only where it is declared (LRM 23.5): `module a; extern module
      i(input x); ... endmodule module b; module i; endmodule endmodule` is a
      false error. Already so on devel.
- [ ] `bugfix/bind-into-a-program`: a program is no bind target (LRM 23.11), but
      `bind pg chk c();` and `bind top.a chk c();` with `a` an instance of the
      program `pg` are accepted. slang reports the second.
- [ ] `bugfix/names-in-uninstantiated-modules-with-a-bind`: in a nested module with
      no instance a hierarchical name that leads nowhere is not reported when the
      design has any bind directive, which may add the name (LRM 23.6, 23.11).
- [x] `bugfix/fuzz-check-names-instances`: `FuzzCheckNames` fails on
      `checker s endclass;s(0)0`: the `invalid-instance` that `CheckNames` reports
      is right, as s has no ports (LRM 17.3), and was missing from the codes the
      test allows.
- [ ] `bugfix/bind-clash-in-an-uninstantiated-module`: `module m; endmodule bind m a
      u(); bind m a u();` declares u twice in m (LRM 23.11), which is not reported
      if m has no instance. slang does not report it either.
- [ ] `bugfix/nested-module-in-a-generate-block`: `if (1) begin module i;
      endmodule end` is accepted: a `generate_item` is no module, interface or
      program declaration (LRM A.4.2, A.1.4). slang reports it.
- [ ] `bugfix/expression-for-a-null-port`: `module i(,); endmodule` and `i u(1,);`
      is accepted. slang reports an expression given for a null port; the LRM
      (23.2.2.1, 23.3.2.1) says nothing of it.
- [ ] `bugfix/unused-in-nested-modules`: the lint rules for unused and undriven
      signals, parameters and typedefs do not look at what a nested module
      declares (LRM 6.5, 23.4).
- [ ] `bugfix/program-signal-from-outside`: `module top; int y; program p; int x;
      endprogram assign y = p.x; endmodule` is not reported: a program's
      variables are referred to only inside programs (LRM 24.3). slang reports it.
- [ ] `bugfix/implicit-net-by-path`: `u.q` of an instance `u` of `module m; assign
      q = 1'b1; endmodule` is a false error that the name cannot be resolved,
      though q is a net of m (LRM 6.10, 23.6). slang accepts it.
- [ ] `bugfix/string-literal-to-an-unpacked-array`: `int a [3]; initial a = "s";`
      is not reported: only an unpacked array of bytes takes a string literal
      (LRM 5.9, 7.6). slang reports it.
- [ ] `bugfix/nested-interface-used-as-a-type`: an interface declared in a module
      is not found as the type of an interface port of another module nested
      there, `module c (nif z);`, whose `z.d` is then not declared, nor for
      `typedef x.t xt;` of an instance `x` of it (LRM 23.4, 25.3); `$bits(x.d)` in
      a localparam has no value. slang accepts the port. The look-ahead
      (`elab/ifaceenv.go`) finds a top-level interface of the same name instead.
- [ ] `bugfix/type-localparam-of-a-loop-block`: in a module that has a type
      parameter, `localparam type T = logic [i-1:0];` in a generate loop has the
      type of the last iteration in every one, for what is asked after the
      design is built: the assignment checks, lint and hover (LRM 27.4). The
      blocks share the instance's `Env.Types` map. A silent wrong type.
- [ ] `bugfix/module-declared-in-a-generate-block`: a module, interface or
      program declared in a generate block or region is accepted, though a
      generate_item is a module_or_generate_item, which has no
      module_declaration (LRM A.1.4, A.4.2, footnote 35). slang rejects it.
- [x] `bugfix/cast-operand-in-the-bits-of-the-type`: the operand of a cast is
      worked out as the right side of an assignment to the casting type is
      (LRM 6.24.1, 10.7, 11.6): `longint'(1 << 40)` is 2^40 and
      `16'(8'hff + 8'h1)` is 256, where both were 0, and a signed operand is
      extended with its sign into an unsigned type. A cast to a type parameter
      whose type is not known has no value, where it had that of the operand,
      and one to more than 2^20 bits is a limit if the operand needs them.
- [x] `bugfix/case-and-inside-operand-widths`: the expressions of a constant
      `case`, `casez` or `casex` and of a case generate are worked out in the
      width of the longest, and unsigned if any is (LRM 12.5, 27.5), and each
      comparison of `inside` and `case ... inside` in that of its own two
      operands (LRM 11.4.13, 12.5.4). `(4'hf + 4'h1) inside {5'd16}` is true
      and `case (4'hf + 4'h1) 5'd16:` matches, where the carry was lost.
- [x] `bugfix/complete-case-in-the-width-of-its-items`: `latch-inferred` works
      out a case selector and its items together (LRM 12.5, 11.8.2). With 2-bit
      a and b, `case (a + b) 0: 1: 2: 3:` can miss 6, but `case (a) 0: 1: 2: 3:`
      names every two-state value of a.
- [x] `bugfix/unknown-condition-beside-unsigned`: with an x or z condition,
      `?:` extends both integral branches to the propagated width and signedness
      before merging (LRM 11.4.11, 11.8.2). In an unsigned comparison such as
      `(1'bx ? 1'sb1 : 4'sb0001) == 4'b0001` both branches are 4'b0001.
- [x] `bugfix/real-case-selection`: compare ordinary `case` operands in
      real or shortreal precision when the subject or any item is real,
      in constant functions and generates (LRM 12.5, 27.5).
- [x] `bugfix/real-case-equality`: reject explicit `===` and `!==` when
      either operand is real, realtime or shortreal (LRM 11.3, Table 11-1).
- [x] `bugfix/queue-type-matching`: Matches and Equivalent compare queue
      elements regardless of bounds (LRM 6.22.1 f, 6.22.2 e). Identical
      still compares bounds at every level because they limit what a
      queue stores (LRM 7.10.5).
- [ ] `bugfix/constant-case-skipped-function-body`: a skipped case item
      `g()` can still call a function whose local initializer reads a module
      variable, as in `function automatic int g(); int x = state_var; return x;
      endfunction`. The check follows simple return expressions only. LRM
      13.4.3 applies to the entire function. slang also accepts this.
      A skipped `type(g())` label can similarly miss a nonlocal read in
      an assignment to the function name or a multi-statement body.
- [x] `feature/constant-type-case`: select the first matching type in ordinary
      `case (type(T))` in generates, constant functions and queries (LRM 6.23,
      6.22.1, 12.5, 27.5). The synonyms real and realtime match (LRM 6.12).
- [ ] `bugfix/constant-function-unreached-type-case`: a return before
      `case (type(g))` hides a reference to the module variable g. LRM 13.4.3
      applies throughout the constant function. slang also accepts this.
- [ ] `bugfix/constant-function-type-reference`: outside type cases, a
      constant function can still refer to a module variable in
      `return type(v) == type(int);`. LRM 13.4.3 restricts references even
      though 6.23 leaves the operand unevaluated. slang also accepts it.
- [x] `bugfix/type-of-indexed-int-plus-literal`: retain the match with
      `integer` for `type(a[0] + 1)` with `int a[2];` and for a scalar
      `int` plus `1`. We treat the sum as four-state because the literal
      is a logic vector (LRM 5.7.1, 11.3.4, 6.22.1 e, 6.23). slang
      already matches `type(1)` with `int`.
- [ ] `feature/constant-case-of-other-types`: `inside` with a string or a real
      operand, which it compares with `==` (LRM 11.4.13), has no value. slang
      evaluates both. For a string see `bugfix/constant-string-index-and-case`.
      Already so on devel.
- [ ] `bugfix/size-cast-of-no-bits`: a size of zero or less written as a literal
      or an expression, `0'(x)` and `(2-2)'(x)`, is not reported (LRM 6.24.1);
      that of a parameter, `Z'(x)`, is, as a parameter that is no type.
- [x] `bugfix/shift-by-an-unknown-count`: a shift count containing x or z
      gives an all-x result even for a 2-state left operand (LRM 11.4.10).
- [x] `bugfix/two-state-division-by-zero`: division and modulus by zero
      give all x even for two-state operands, including when the result
      supplies a shift count (LRM 11.3.4, 11.4.3).
- [x] `bugfix/two-state-zero-negative-power`: preserve all x for zero
      raised to a negative integral power even with two-state operands
      (LRM 11.3.4, 11.4.3).
- [x] `bugfix/ambiguous-two-state-conditional`: preserve differing bits as
      x when an ambiguous condition selects between two-state operands
      including when the result supplies a shift count (LRM 11.4.11).
- [x] `bugfix/enum-merge-in-binary-operators`: preserve x bits from a
      two-state enum conditional in binary operands and intermediate
      results (LRM 11.3.4, 11.4.11).
- [x] `bugfix/enum-merge-in-unary-operators`: preserve x bits from a
      two-state enum conditional in unary operands and results, including
      logical and reduction results (LRM 11.3.4, 11.4.11).
- [x] `bugfix/untyped-integral-parameter-inference`: infer a logic vector
      from the final integral value of a parameter or localparam, including
      enums and packed structures and unions. Preserve unknown bits and
      normalize the range to [size-1:0] (LRM 6.20.2, 6.20.4).
- [ ] `bugfix/size-cast-by-a-variable`: a cast size that is not constant is
      accepted: `k'(a + a)` with `int k`, or with k an argument of the function
      it is in (LRM 6.24.1). slang reports both. Already so on devel.
- [ ] `bugfix/size-cast-by-a-parameter-without-a-value`: a false error on legal
      code: in a module that no instance is of, `parameter int N` with no
      default, `localparam int K = N'(4'd3);` says that N is no type (LRM
      6.24.1). So does a parameter past 2^20, which is a limit.
- [x] `bugfix/implicit-top-needs-defaults`: a design element with a parameter
      port that has no default is not elaborated implicitly as a top (LRM
      6.20.1); naming it with `--top` still does. It is still checked as it
      stands (`Design.Unrooted`), and an instance that gives such a parameter
      no value is reported at the instance (LRM 6.20.1).
- [x] `bugfix/timeunit-repeat`: a `timeunit` or `timeprecision` repeated after
      other items is accepted when it matches the first declaration, and
      reported when it differs (LRM 3.14.2.2).
- [x] `bugfix/nettype-two-state`: a nettype may have any integral data type
      (2-state ones, enums, packed unions), and an unpacked struct or union
      only if each member is valid, so one holding a `string` is rejected (LRM
      6.6.7, 6.11.1).
- [x] `bugfix/macro-default-argument-cycle`: a macro whose default argument
      leads back to a use of the macro is reported as recursive (LRM 22.5.1)
      instead of expanding until the step budget ends, at about 9 GB.
- [x] `chore/unified-compliance`: one folder (`compliance/`) and one tool for
      every compliance suite, in place of `lrmsuite/` and the corpus tests.
- [x] `bugfix/specialised-parameter-inside-parameterised-class`: what a class
      names through its parameters, and through those of the class, module,
      interface or generate block around it, has the values and types of the
      specialization it is looked at as (LRM 8.25): localparams, typedefs,
      members behind handles, enum members, methods, nested classes and the
      members of a base. Two specializations are one type by those values
      (LRM 6.22.1). In a class looked at as it is declared, such a value is not
      known, where it was that of the defaults: decided so. The parameter
      values of a virtual interface tell what is worked out for two
      specializations, or two instances of a module, apart (LRM 25.9), and a
      member reached through one is followed with them under the same limits,
      so classes and interfaces may name each other (LRM 11.3.5, 6.18). The
      values of an enum are judged for each specialization (LRM 6.19), also
      one named only before a `::` and with `CheckAssignments` off, and a line
      that is wrong in many is reported once. A parameter list that does not
      fit its class is reported wherever it is written (LRM 8.25, 23.10.2,
      23.10.2.2, 6.20.2 to 6.20.4). A class named with `$unit::` is the one a
      bare name or `pk::` gives (LRM 3.12.1), and the header of a loop generate
      does not see what its block declares (LRM 27.4).
- [x] `bugfix/large-constant-string-panics`: a constant string is its text, of
      up to 2 MiB (LRM 6.16, 11.4.12.2), and has an integral value only up to
      `svint.MaxWidth` bits, which was the limit of both and a panic past it.
      What an evaluation copies is charged to its steps, the strings it holds
      may have 256 Mi characters together, and those of a design's parameters
      512 Mi. A replicated literal with a count that is not constant is a
      string (LRM 6.16).
- [ ] `bugfix/size-cast-of-a-string`: a size cast needs an integral operand
      (LRM 6.24.1); `8'(S)` of a string parameter is not reported as such, only
      as not constant where a constant is needed. slang rejects it.
- [ ] `bugfix/constant-string-index-and-case`: `S[0]` of a constant string (LRM
      6.16) and a `case` on a string in a constant function (LRM 12.5) are
      reported as not constant, and a generate `case` on one (LRM 27.5) picks no
      branch without a word. slang evaluates all three.
- [ ] `bugfix/foreach-over-a-string`: a false error on legal code: `foreach
      (s[i])` over a string in a constant function is refused ("foreach cannot
      walk string"), but "a string variable is treated as a dynamic array of
      bytes indexed from 0 to N-1" (LRM 12.7.3).
- [ ] `bugfix/varying-replication-counts`: literals repeated by a count that is
      not constant are a string, which needs a cast to become a vector (LRM
      6.16, 6.22.4). Not reported for `$size(dyn)`, `q.sum() with (...)`, a
      count through a `let`, a specparam, the right side of `+=`, a `case` item
      and the size of a queue (`r = {q.size(){"H"}}`).
- [ ] `bugfix/braces-to-a-string`: outside a constant expression a vector in
      braces is assigned to a string without a word, `s = {8'h41, "b"}` and `s =
      {i{8'h41, "b"}}`, though it needs a cast (LRM 6.16), and the latter a
      constant count (LRM 11.4.12.1).
- [ ] `bugfix/string-to-a-vector-argument`: a string passed to an argument that
      is a vector is not reported as needing a cast (LRM 6.16, 13.5).
- [x] `bugfix/inside-with-mixed-signs`: ruled: `inside` compares member by
      member, so that the width and sign of one are nothing to how another is
      compared. Its value is "the OR reduction of all the comparisons in the
      set" (LRM 11.4.13), and each `==?`, `>=` or `<=` extends its own two
      operands (LRM 11.4.6, 11.6.1, 11.8.1). `4'shf inside {8'shff, 8'h01}` is
      true. slang takes the left side and the whole set to one width and sign,
      and Verilator to one width but signs by member; `setTypes` in `sema` is
      where to change it.
- [ ] `bugfix/compare-with-an-overwide-parameter`: with `localparam type T =
      type({200000{8'h41}}); localparam T W = ...;` the comparison `(1 ? 8'd3 :
      W) == 3` says that its operands are not constant (LRM 11.2.1). They are:
      the type is wider than svparse computes with.
- [x] `bugfix/sformat-character-over-127`: `$sformatf("%c", 8'hc3)` in a constant
      expression gives the single byte `c3` (LRM 6.16, 21.2.1.1).
- [ ] `bugfix/sformat-null-character`: a string parameter initialized with
      `$sformatf("a%cb", 8'h00)` retains a zero byte and has length three.
      A string cannot contain a null character (LRM 6.16).
- [ ] `bugfix/wide-replication-clause`: an integral replication wider than
      `svint.MaxWidth`, `{2000000{1'b1}}`, is a limit of svparse, but its
      message cites LRM 11.4.12.1, or says that the parameter has no value (LRM
      6.20.1), or there is none.
- [ ] `bugfix/replication-count-of-a-named-constant`: outside constant
      expressions a count is judged only if it is made of literals, so with
      `localparam int N = 0, M = -1;` neither `v = {N{v}};` nor `t = {M{t}};`
      is reported (LRM 11.4.12.1, Table 6-9). slang reports both. Nor is
      `{0{x}}` of an x whose type is a type parameter that is a vector.
- [ ] `bugfix/enum-output-conversion`: an output port or output argument of an
      integral type may drive an enum variable without a diagnostic (LRM
      6.19.3, 10.8). Seen in cva5 `csr_unit.sv:365`.
- [x] `bugfix/check-nondeterminism`: elaboration waits for the name checks
      before it checks upward names, so `check` no longer drops the error for
      one now and then.
- [ ] `bugfix/self-holding-type-parameter-nondeterminism`: `lint` of
      `6.18-type-parameter-struct-holds-itself-in-a-nested-struct.sv` reports
      the LRM 6.7.1 net type error for `wire S w` in some runs (one in six when
      found, 65 of 100 when last counted, on devel as well), and
      the 6.18 error alone otherwise. Already so on devel.
- [ ] `chore/lrm-rule-inventory`: list every statically checkable rule of the
      LRM by clause. The suite covers every clause, which is not every rule.
- [ ] `chore/lrm-context-matrix`: test each type and assignment rule in
      every context it applies to (assignment, port, argument, return,
      initializer, pattern), generated rather than picked by hand.
- [ ] `chore/differential-testing`: compare with slang on mutated files and on
      real designs, including the damaged-file cases that passed silently
      (about 28 when last counted; not re-checked since). Every disagreement
      becomes a test or a ruling.
- [x] `bugfix/system-function-arity`: math and conversion functions reject
      missing, omitted and excess arguments, and constant evaluation uses the
      same counts (LRM 11.7, 20.5, 20.8.1, 20.8.2).
- [ ] `bugfix/system-argument-types`: `$readmemh` with a queue, strings given
      to `$urandom_range`, a bad `$dumpvars` argument and `s.putc(null, ...)`
      are accepted.
- [ ] `bugfix/member-access`: a member of a type name (`st.a` where `st` is a
      typedef), a member of an `int` iterator item (`item.zz`) and an unknown
      `std::` name are accepted.
- [ ] `bugfix/super-new-default`: `super.new( , default)` is accepted.
- [ ] `bugfix/override-visibility`: a public method may override a protected
      virtual one, though LRM 8.20 requires identical qualifiers.
- [x] `bugfix/missing-semicolon-identifier-decl`: after a missing `;`, an item
      that starts with a name (`my_t b;`, `sub u();`) is dropped from the tree.
- [x] `bugfix/macro-string-apostrophe`: `` `"it's here`" `` in a macro is read
      as a malformed number (LRM 22.5.1).
- [x] `bugfix/interface-parameter-through-port`: a nested interface's parameter
      (`p.i.W`) and a type parameter (`$bits(p.T)`) are rejected through a port.
- [x] `bugfix/procedural-continuous-targets`: `force` of a variable's bit and
      `assign` or `force` of an unpacked array are accepted (LRM 10.6.1, 10.6.2).
- [x] `bugfix/pattern-bare-replication`: `'{1, 2{2}}` is accepted (LRM 10.9).
- [x] `bugfix/recursive-struct-crash`: a struct with a member of its own type
      (`typedef struct { s_t x; } s_t; localparam s_t A = '{default: 0};`)
      overflows the stack, and with two such members can hang in
      `holdsFourState`. Both stop `FuzzElaborate`.
- [x] `bugfix/fuzz-check-names-codes`: `FuzzCheckNames` fails on `for({0`
      because `unsized-concat` is missing from the codes it allows.
- [x] `bugfix/type-used-in-own-declaration`: a typedef whose dimensions,
      casts or values refer to itself (`logic [$bits(s_t)-1:0] x` inside `s_t`)
      is accepted.
- [x] `bugfix/nonblocking-intra-assignment-delay`: `q <= #1 d` in an
      `always_comb`, `always_latch` or `always_ff` is rejected as a blocking
      timing control (LRM 10.4.2).
- [x] `bugfix/let-in-block`: a `let` declaration in a sequential block or a
      subroutine body is rejected (LRM 11.12, Annex A.2.8).
- [x] `bugfix/const-ref-body-port`: `const ref int a;` as a declaration in the
      body of a function or task is rejected (LRM 13.5.2, Annex A.2.7).
- [x] `bugfix/prototype-unnamed-argument`: `extern function void f(logic);` is
      rejected, and the out-of-block declaration is then compared by name with
      the empty one (LRM 13.3, Annex A.2.7 footnote 28).
- [x] `bugfix/labelled-generate-block-in-case`: `1: label: begin ... end` is
      rejected in a case, if or for generate (LRM 27.5, Annex A.4.1.3).
- [x] `bugfix/scalared-before-type`: `wire scalared logic [3:0] a;` and
      `wire (strong0, pull1) logic a;` are rejected (LRM 6.7, 6.9.2).
- [x] `bugfix/dist-in-assertions`: `req dist {0 := 40, 1 := 60}` in an
      assertion expression is a syntax error (LRM 16.7, Annex A.2.10).
- [x] `bugfix/block-label-and-name`: a label before a `begin` or `fork` together
      with a name after it is accepted (LRM 9.3.4).
- [x] `bugfix/udp-wildcard-port-list`: `primitive p(.*);` is rejected, its ports
      declared in the body (LRM A.5.1).
- [x] `bugfix/nonansi-ref-ports`: `ref logic [3:0] a;` as a non-ANSI port declaration
      is rejected (LRM 23.2.2.3, Annex A.2.1.2).
- [x] `bugfix/dpi-open-array`: `bit [] a` as the formal argument of a DPI import is
      rejected as a packed dimension without a range (LRM 35.5.6.1).
- [x] `bugfix/extern-module-package-import`: `extern module m import p::*; (...)` is
      rejected (LRM 23.5, Annex A.1.2), and an import with no parameter or port list
      after it is not reported (LRM 26.4).
- [x] `bugfix/nettype-declaration-delay`: `nt #3 n;` for a user-defined net type is
      rejected as an instance with a delay (LRM 6.7).
- [x] `bugfix/event-expression-argument-to-sequence`: `s(((a iff b) or negedge clk))`
      and a parenthesised list of event terms as a sequence argument are rejected
      (LRM 16.8.1, Annex A.6.5).
- [x] `bugfix/immediate-assertion-in-action-block`: `assert property (p) assert (a);`
      at module scope is rejected as a missing `;` (LRM 16.14.1).
- [x] `bugfix/net-of-unpacked-struct`: a net of an unpacked struct or union, or
      of an unpacked array named by a typedef, is rejected (LRM 6.7.1). With it,
      `vectored` or `scalared` without a packed dimension is now reported (LRM
      6.7, footnote 16).
- [x] `bugfix/ref-static-not-automatic`: a `ref static` argument is treated
      as automatic, so a nonblocking assignment to it and a static initializer
      that reads it are rejected (LRM 13.5.2). With it, `const` and `static`
      are carried to the formals that take their direction from the one before
      (LRM 13.3).
- [x] `bugfix/for-enum-initialisation`: `for (enum {A, B} f = A; ...)` and a struct
      or union type in a for initialisation are rejected (LRM 12.7.1, Annex A.6.8).
- [x] `bugfix/for-initialiser-needs-value`: `for (int i; ...)` and
      `for (int i = 0, j; ...)` are accepted, though each declared variable
      needs `= expression` (LRM 12.7.1, Annex A.6.8).
- [x] `bugfix/ref-static-var-argument`: `ref static var int x` and a bare `var r`
      in an argument list are rejected (LRM 13.3, Annex A.2.7).
- [x] `bugfix/net-of-type-parameter`: a net of a packed array or struct built on
      an overridable type parameter (`wire T [1:0] w;`) is not reported as not
      4-state, since an instance decides it. A type parameter nothing can override
      (a localparam, or a parameter of a package, a generate block or the body of
      an element with a parameter port list, even an empty one) is the type it is
      declared with, so what is built on it is judged where it is written (LRM
      6.7.1, 6.20.1, 6.20.4). An empty `#()` now makes the body's parameters
      local for overrides too.
- [x] `bugfix/net-type-per-instance`: an overridable type parameter given a type
      that makes a net (`wire T [1:0] w;`) or an enum base illegal (`m #(.T(bit))`,
      `T = real`, a 2-state default elaborated as a top, a class specialization)
      is reported for each instance, with the type it is given (LRM 6.7.1, 6.19
      footnote 19, 6.20.3). An enum base is an integer atom or vector type only
      (a packed struct, an enum or a dimensioned atom is reported), and the
      member value rules apply per instance too.
- [x] `bugfix/type-parameter-list-continuation`: a name after a type parameter
      in a parameter port list continues its `list_of_type_assignments`, so
      `#(type T = int, U = real)` declares two type parameters (LRM 6.20.1).
- [x] `bugfix/value-parameter-list-continuation`: a name after a value
      parameter in a parameter port list continues its `list_of_param_assignments`,
      so `#(int A = 1, B = 2)` gives `B` the type `int` and
      `#(localparam int A = 1, B = 2)` makes `B` local, so an override is
      reported (LRM 6.20.1, 6.20.4, A.2.1.1).
- [x] `bugfix/wildcard-module-body-parameters`: the body parameters of a
      `module m(.*)` whose extern declaration has a parameter port list are
      local, and an override of one is not reported (LRM 6.20.1, 23.5).
- [x] `bugfix/event-control-star-with-space`: `@( *)` is rejected; white space is
      allowed between the tokens of `@(*)` (LRM 9.4.2.2, Annex A.6.5). `@*` and
      `@(*)` are reported where only a clocking_event is allowed: a clocking
      declaration, a covergroup, a leading event of a sequence or property, and
      the event argument of a sampled value function (LRM 14.3, 19.3, 16.12,
      16.9.3, Annex A.6.5).
- [ ] `bugfix/clocking-event-argument-in-sema`: `@*` and `@(*)` are reported
      wherever the parser knows the operand is a property_expr (16.12) or a
      sequence_expr (16.7). What is left needs the construct, not the grammar:
      (1) an event given as a call or instance argument where the callee is not
      a sampled value function: `f(@(posedge clk))`, `sub u1(@(posedge clk) a)`,
      `s2(@(posedge clk))` and `s2(@(*) a)` are accepted (sequence and property
      16.8 and 16.12, checker 17.3, function 13.5, let 11.12, module 23.3.2);
      (2) a system call with a clocking_event position other than a sampled
      value function, `$display(a, @(*))` (A.8.2); (3) an event in an operand of
      `and` or `or` at property level, `a and @(*) b`, `(@(*) a) or b`, `a |->
      (@(*) b) and d`, which is a property_expr or a sequence_expr according to
      its operands (it is reported inside a sequence declaration, `cover
      sequence`, `strong`, `weak`, `first_match` and the operands of `##`,
      `intersect` and `within`, where only a sequence_expr is possible); (4) a
      group before `throughout`, `(@(*) a) throughout b`, whose left side is an
      expression_or_dist that no clocking event can lead (A.2.10).
- [ ] `bugfix/unfinished-property-case-recovery`: `assert property (case (r) 1: a`
      followed by a declaration takes the declaration with it as case items.
- [ ] `bugfix/sequence-default-actual-clocking-event`: `sequence s(x = @(posedge clk)
      a); x; endsequence` is rejected, though a default actual argument may be a
      sequence_expr with a clocking event (LRM 16.8).
- [ ] `bugfix/matches-binary-span-escapes-parent`: `if(00matches'{0,A%,00%` makes
      `FuzzParseStmtNeverPanics` fail on span containment (an `Ident` escapes its
      `Binary` parent), already on devel.
- [ ] `bugfix/conditional-guard-span-escapes-parent`: `0?0?:0&&&` makes
      `FuzzParseExprNeverPanics` fail on span containment (a `Conditional` escapes
      its `Conditional` parent), already on devel.
- [ ] `bugfix/unclosed-attribute-recovery`: an unclosed `(*` attribute (for example
      the `(* )` that an insertion after `@` in `@(* )` leaves) swallows the
      declarations after it, which `parser/recovery_test.go` cannot count while
      the case is in the grammar corpus.
- [ ] `bugfix/attribute-token-depth-counting`: `skipProceduralConstruct` and
      `recover` count depth with `(`, `)`, `[`, `]`, `{` and `}` only, not with
      the attribute tokens `(*` and `*)`.
- [ ] `feature/queue-slice-constants`: slices of queues and dynamic arrays in
      constant functions have no value (LRM 7.10.1).
- [x] `bugfix/generic-interface-port-parameter`: a parameter read through a
      generic `interface p` port is "not a constant" (LRM 25.3).
- [x] `bugfix/interface-generate-parameter-through-port`: a parameter of a
      generate block of an interface (`p.g.G`) is "not a constant" through a
      port.
- [x] `bugfix/nested-interface-connection`: passing a nested interface on
      through a port (`.b(p.i)`) reports the outer interface's type (LRM 25.3).
- [x] `bugfix/enum-base-named-vector`: an enum base that names a bit, logic or
      reg type with a packed dimension (`typedef logic b_t; enum b_t [1:0]`) is
      accepted as an unsigned vector (LRM 6.19 footnote 19, 7.4.1), not
      rejected and replaced by `int`.
- [x] `bugfix/void-member-packed-tagged-union`: a `void` member of a packed
      tagged union is accepted (LRM 7.3.2), and `$bits` of one is the tag plus
      the widest member (a void member counts as 0). A void member of any
      struct or untagged union, packed or not, is rejected (LRM 7.2, Syntax
      7-1 footnote 20). `void N; T B` with `T` a type parameter set to `real`
      is rejected in the instance (a packed member must be integral).

- [x] `bugfix/matches-in-conditional-operator`: the predicate of a conditional
      or an `if` is a cond_predicate (LRM 11.4.11, 12.6.3, A.6.6). A constant
      pattern before the `?` (`x matches 5 ? a : b`) ends at the `?`, also
      after `&&&`, in `if` and `while`, and for a void tagged pattern; `if (x
      matches P ? a : b)` is the conditional and `x matches (P ? a : b)` the
      pattern. `&&&` separates the clauses of every cond_predicate (`c &&& d ?
      a : b`, `if (c &&& d)`, a conditional before `&&&`) as one left-nested
      chain, inside brackets, then-branches and constraint items (`bpPred`),
      nesting to the right in an else-branch, and `c -> d &&& e ? a : b` is
      `c -> ((d &&& e) ? a : b)`. A `matches` clause in a `&&&` chain with no
      `?` after it is reported outside an `if` (12.6), and a constant
      expression with a `&&&` or `matches` clause reports 11.2.1.
- [ ] `bugfix/pattern-variable-scope-in-consequent`: a pattern variable bound
      in a conditional's predicate is not yet visible in the `?` branch checks
      of every form (LRM 12.6.3), nor in an `if` whose predicate starts with an
      expression (`if (c &&& x matches tagged A .v)`); not checked here.
- [ ] `bugfix/pattern-parenthesised-constant`: `x matches (5) + 1 ? 1 : 0` is
      rejected because a `(` after `matches` is always taken as `( pattern )`,
      though `(5) + 1` is a constant_expression (LRM A.6.7.1). slang rejects it
      too, so decide the ruling first.
- [ ] `bugfix/pattern-types-and-constness`: the type and constness of a
      pattern's constant_expression are not checked against the matched value
      (LRM 12.6.1); check whether `slang-corpus/pattern-matching-types` covers
      it.
- [ ] `bugfix/triple-and-outside-predicate`: `&&&` outside a cond_predicate is
      accepted as one, though only a conditional's predicate and an `if`
      condition take it (LRM A.6.6, A.6.8): `assign z = c &&& dd;`,
      `while (c &&& dd)`, `do ... while (c &&& dd);`, `assert (c &&& dd);` and
      `if ((c &&& dd))` (an expression, not a cond_predicate). slang reports
      all of them. Also silent: `z = x matches 5 ? 1 : 0 &&& c;` (the chain
      check does not look inside a Conditional), a bare `&&&` chain in a
      generate `if` or `case` condition (neither branch is elaborated), and
      `soft c &&& d;`. A `matches` clause in such a chain (`assign z = c &&& x
      matches 5;`, `f(c &&& x matches 5)`, `while (c &&& x matches 5)`, `a ?
      0 : c &&& x matches 5`) is already reported (LRM 12.6).
- [ ] `bugfix/case-matches-one-guard`: `case (x) matches 5 &&& c &&& dd:` is
      accepted, but a case pattern item takes one guard expression (LRM A.6.7).
- [ ] `bugfix/predicate-clause-boolean`: a cond_predicate clause that cannot
      convert to a boolean, such as an unpacked struct, is not reported (LRM
      12.6.2, 12.4).
- [x] `bugfix/class-extends-self-typedef`: a class that extends itself through
      a typedef (`typedef A T; class A extends T;`) or by a package-qualified
      name (`class A extends p::A`) panicked `CheckStatements` or was not
      reported; it is now reported as extending itself (LRM 8.13), as is a
      cycle of package-qualified bases.
- [x] `bugfix/claim-reentry-check-actuals`: a call with a `ref` formal of a
      named type, in a declaration the model resolves under its claim (a
      typedef, struct, class, enum, parameter, subroutine type or constant
      function in a package, module or `$unit`), deadlocked: the formal's type
      was resolved through `Model.ResolveType`, which claims again. It is
      resolved on a sub-binder that shares the claim, and a test reads the
      binder's source for any call that could claim again. A `ref` formal
      whose type's size calls the function itself (`function int f(ref logic
      [f(v):0] x)`) no longer overflows the stack.
- [x] `bugfix/interface-lookahead-race`: the environment of an interface
      instance that elaboration never made (an array whose size is not
      constant, an interface inside one, the port of an instance that
      instantiates itself) was worked out on first ask, from the assignment
      check's workers and the lint lanes at once, writing the elaborator, the
      nodes and their environments (a data race, and possibly a fatal
      concurrent map write). It is worked out for every node before the
      checks start, and only read after; the look-ahead no longer swaps the
      elaborator's diagnostic set, which had dropped the `not-constant` errors
      of interface arrays such as `bus b [q]`. After an incremental takeover,
      what a node the look-ahead made found through its ports is worked out
      again against the new design.
- [ ] `bugfix/nested-interface-lookahead-override`: a member of an interface
      inside an interface instance that is not made yet reads the inner
      interface's default parameters, not those the outer passes it:
      `localparam int P = $bits(o.in.d); outer #(4) o();` with `interface
      outer #(W = 8); bus #(W) in (); endinterface` gives P the width for
      `W = 8` (LRM 25.8: an interface's parameters are redefined as a
      module's). slang rejects the `$bits` of a hierarchical name (see
      Decisions), so settle that first.
- [ ] `bugfix/takeover-stale-uses`: `commitTakeovers` remaps the `Ports` of
      the nodes below a taken-over node but not their `ri.uses` (`targets`,
      `ifaceUse.env`), so the design that built the subtree stays reachable
      (one earlier design, bounded) even with no look-ahead. The fix touches
      takeover matching (`sameUses`, the `ext` set of `holdersOf`).
- [ ] `bugfix/package-parameter-not-constant`: a package parameter whose value
      reads a variable (`localparam int R = v;`, `localparam type T = logic
      [v:0];`, `localparam int P = g(v);`) is not reported, though the same in
      a module is (LRM 11.2.1). slang reports each.
- [ ] `bugfix/function-output-arguments-context`: a constant function with an
      `output`, `inout` or `ref` argument (LRM 13.4.3), and a call of such a
      function outside a procedural statement (`wire [3:0] w = f(v);`, LRM
      13.4), are accepted. slang reports both.
- [ ] `bugfix/interface-class-extends-self`: an interface class that extends
      itself (`interface class I extends I;`) is accepted, by slang too. Find
      the rule in LRM 8.26 before reporting it. So is a cycle of them
      (`interface class A extends B; interface class B extends A;`, also
      through a typedef), which no longer makes the checks loop.
- [ ] `bugfix/fuzz-check-names-duplicate`: `FuzzCheckNames` fails on
      `package p;A X module A import p::*initial A ;A A` because
      `duplicate-declaration` is not among the codes it allows; decide whether
      the report is right or the list is short.
- [x] `bugfix/extends-through-typedef-cycle`: `FuzzCheckNames` overflows the
      stack on `package p;typedef A T class A extends T::B class B extends a`:
      `Scope.Lookup` follows `extendsClass` back into itself through the
      typedef with no bound. `FuzzLint` finds the same on `package p typedef
      A::B T class A extends T ... class B extends C`. Already so on devel.
      The model now finds every class's base once, when it is built, each
      class resolved alone with no depth carried in, so the table does not
      depend on file or declaration order; a class on a cycle of bases has
      no `Class.Super` (the conditional operator looped on one), and the
      interface class walks visit each class once (LRM 8.26.6.3), which a
      deep diamond made exponential.
- [x] `bugfix/specialization-identity`: a class specialization is its
      parameters, not their printed text (LRM 8.25): a type parameter is
      compared as matching types (LRM 6.22.1) and a value parameter by its
      final value, so `C#(a::e_t)` and `C#(b::e_t)` are two types, and
      `C#(5)` and `C#(3'd5)` of an `int` parameter one. A value given to a
      parameter with a type is evaluated in the context of that type (LRM
      10.8: `C#(8'hFF + 8'h01)` is `C#(256)`, `C#('1)` is `C#(-1)`), and one
      declared only `signed` or `unsigned` keeps the size of its value (LRM
      6.20.2), also for a typedef named through `C#(...)::`. Elaboration
      finds the specializations whose bodies it checks the same way
      (`Fingerprint`, `Const.Hash`, then `Matches` and `Identical`), so two
      modules' `typedef ... t_t` each get theirs, whatever the order. A
      value that cannot be assigned to its parameter's explicit type
      (`C #(1)` of `e_t P`, an unpacked array for an `int`) is reported where
      it is written (LRM 6.20.2), wherever the specialization is named, and
      makes no type, so nothing else is said of it.
- [x] `bugfix/shared-missing-override`: an instantiation that gives no value
      to a parameter with no default is reported for every instantiation, also
      when its body is copied from an alike instance (share.go) or taken over
      from the last elaboration (LRM 6.20.1). An instance array is one
      instantiation and is reported once, named as declared, as slang does.
- [x] `bugfix/takeover-hierarchical-port`: a body whose build named something
      in another instance (LRM 23.6, 23.8: a port connection `.x(top.c.pc)`
      or `.x(c.pc)`, an override, instance array bound or loop bound
      `$bits(top.c.pc)`, an instance parameter's default, a port's own type
      or default `input logic [$bits(top.c.pc)-1:0] x`) is built again, not
      taken over from the last elaboration, nor is a body holding or copying
      such an instance: what the name is depends on definitions the body does
      not look up, so narrowing or renaming `pc` changed nothing
      incrementally. The assignment check no longer keeps for a key the
      findings of a body that looked up a hierarchical name leaving its
      instance (`.x(cfg.s)` with `cfg` different above two copies), which it
      replayed for later copies and later elaborations
      (`slang/lookup/upward-sequence-and-property-with-different-resolutions-gh-1`
      now passes), nor for a name that starts with the instance's own name,
      which is not part of the key (LRM 23.8).
- [x] `perf/takeover-downward-names`: a name into an instance or block the
      body declares itself, and on through the instances and blocks below it
      (`.rf(rf_issue.data)` in cva5, `id_stage_i.fetch_entry_valid_i` in
      cva6, `int_axil.awaddr` in a generate loop of taxi), no longer stops the
      body being taken over: the definitions it crosses are noted as looked
      up, which sema now tells elaboration of through `sema.Env.Named`, the
      scope a name is written in and its path. Upward and absolute names,
      elements of arrays and instance arrays still stop it, and so does a
      name into a definition whose text names anything outside it
      (`logic [$bits(top.c.pc)-1:0] d;` in the child), read from the text so
      that the answer does not depend on what was bound first. Reuse on
      sigilsbench is that of devel again (taxi 97.9%, cva5 86.6%). The
      assignment check still does not keep the findings of a body with such
      a name for its key (its pass entry does not hold the child's
      definition; devel kept them and replayed a stale `c.d` after `ch`
      changed), which costs `BenchmarkElaborateIncremental/names=down` 7%.
- [ ] `bugfix/hierarchical-port-connection-types`: a port connection through a
      hierarchical name is typed while the design is built, before there is
      a hierarchy: `.x(top.c.pc)` takes the width the definition's default
      parameters give (with `core #(4) c` and `logic [W-1:0] pc`, W = 8),
      and an upward `.x(c.pc)` gets no type at all, so `port-width-mismatch`
      is missed for both (LRM 23.3.3, 23.6, 23.8). slang `-Wconversion`
      reports both. The same gives a false error on legal code: `module top;
      module i #(int P = 1); int q [P]; endmodule defparam i.P = 4; sub s(.p(i.q));
      endmodule` with an `int p [4]` port is said to connect an `int [0:0]`, and so
      is an explicit `i #(4) u();` with `.p(u.q)`. Leaving such a type unjudged
      would lose the true errors of the default size: the connections have to be
      typed again once there is a hierarchy. Already so on devel.
- [ ] `bugfix/defparam-anywhere`: a defparam whose target is not below the
      module that writes it (`defparam top.w.s.W = 4;` in a sibling `core`)
      is not applied (LRM 23.10.1: any instance throughout the design). slang
      applies it. A fix must also stop takeover of the target's body when
      such a defparam changes. Already so on devel. The implicit instance of a
      nested module (LRM 23.4) misses it too, so that a check of its default
      value may report what the design does not have.
- [ ] `bugfix/upward-name-with-a-generate-index`: `g[1].x` in a module that is
      instantiated beside `for (genvar i = 0; i < 2; i++) begin : g int x; end` is
      reported as not declared, read or written. The upward search finds generate
      blocks by name (LRM 23.8 b, 27.4), and slang accepts it.
- [ ] `bugfix/missing-name-reported-twice`: `int r = a.c.y;` with a generate block
      `a` that has no `c` gives two errors at one position, for `a.c` and for
      `a.c.y` (LRM 23.6).
- [ ] `bugfix/package-hierarchical-reference`: a hierarchical name in a
      package other than a variable's whole initializer (`localparam int K =
      $bits(top.c.pc);` in a package) is accepted, though LRM 26.2 forbids
      hierarchical references from a package; slang reports it. Its value is
      also kept for the whole model, so only the first body to read it is
      marked as having used hierarchy, and a later elaboration can take over
      another body that read it (`leaf l[p::K] ();`) with the old value.
      Already so on devel.
- [ ] `bugfix/forbidden-hierarchical-names`: report a hierarchical name where
      the LRM forbids one, citing the rule's own clause. A parameter value
      (LRM 6.20.2): `localparam int Q = top.c.pc;` is reported, but as "not a
      constant" under 11.2.1, and `localparam int P = $bits(c.pc);` is
      accepted (slang reports both; whether a name only measured by `$bits`
      counts is to be read from 6.20.2 and 20.6.2 before deciding). A
      constant function (LRM 13.4.3): `return top.c.pc;` is reported under
      11.2.1, `return $bits(top.c.pc);` is accepted, slang reports both. An
      elaboration-time constant `$typename` (LRM 20.6.1): `localparam string
      S = $typename(c.pc);` is accepted, slang reports it.
- [x] `bugfix/upward-task-call`: a task or function called by a simple name
      that no scope around the call declares is looked for in the scopes
      above each instance (LRM 23.8, 23.8.1, 26.3) instead of being reported
      as undeclared, and a dotted call `o.t()` whose first name is an
      instance found upward is followed to its task or function. A call
      resolved so is checked as a call of what it finds: its arguments (LRM
      13.5), a void function or task used as a value (LRM 13.3, 13.4.1) and a
      task called from a function (LRM 13.4); a dotted one that reaches a
      variable, instance or block is reported (LRM 13.5). A call no instance
      resolves is reported per instance (LRM 23.8.1), and one in a package
      still is (LRM 26.2). Seen in Caliptra (note
      `svparse-upward-task-call-not-declared.md`).
- [ ] `bugfix/upward-call-kind-rules`: a dotted upward call through a named
      block that is not an elaborated node, or through an instance array
      without an index, is not followed: neither what it reaches nor its
      arguments are checked.
- [x] `bugfix/call-of-a-value`: a call of something that is not a task or
      function is reported (LRM 13.5, Syntax 13-3): a variable, net,
      parameter, port, argument, enum literal, instance or block, named
      locally, downward (`o.v(1)`, `g.v(1)`, and `o[1].v(1)` or `g[1].v(1)`
      per elaborated instance, also inside with clauses, `std::randomize()
      with` and restricted `randomize() with (a) { ... }` constraints; not
      in an unrestricted `obj.randomize() with { ... }`, see
      `bugfix/inline-constraint-class-names`), by package or class scope,
      as a class property (`h.v(1)`), a struct member or a member one level
      deep of an interface port or virtual interface (`p.x(1)`, not
      `p.cb.x(1)`), in a statement or an expression. A local
      variable of a sequence or property, or a local variable formal
      argument (LRM 16.8.2, 16.10), is a value too, called in the body or
      in the declaration assignment of an assertion variable (`int y = 1,
      z = y(1);`). An assignment sees only the locals declared before it
      (LRM 16.10), so `int z = w(1), w = 2;` calls an outer function `w`;
      a sequence or property is not searched to its end as a scope is
      (LRM 23.9, 26.3). Verilator 5.054 reports that call too, slang does
      not. A call in a port's default is not yet checked
      (`bugfix/call-in-sequence-port-default`). A call is bound to what
      the lexical search finds anywhere in the scope, a value declared below
      the call included (LRM 26.3: for a call all the identifiers to the end
      of the scope are searched), and the compilation unit is searched last
      (LRM 23.8.1). slang is lenient here: it skips a variable, event or
      function variable declared below a call for an outer function, and
      accepts the call (rulings in `compliance/baseline/slang.txt`);
      Verilator 5.054 reports it as the LRM has it. In a package, such a call
      is of the package's own variable (LRM 13.5), where slang reports a
      reference to the compilation unit (LRM 26.2).
- [ ] `bugfix/call-before-a-wildcard-import`: a call of a function that
      only a wildcard import written below the call supplies, `y = f(1, 2);
      import p::*;`, is bound to the package's function (its argument count
      is checked); slang reports `use of undeclared identifier 'f'` (LRM
      26.3: an import makes a name visible from where it is written).
      Already so on devel.
- [ ] `bugfix/unclosed-bracket-in-sequence-ports`: an unclosed `[` in the
      port list of a sequence, `sequence s(local int a, b [, c); 1;
      endsequence`, swallows the rest of the file (`expected endmodule` at
      the end). Recovery should stop at the declaration. Already so on
      devel.
- [ ] `bugfix/assertion-variable-initialiser-names`: a name in the
      declaration assignment of a sequence or property's local variable is
      not checked, so `sequence s; int z = nosuch + 1; (1, z = 1) ##1 z ==
      1; endsequence` is accepted; slang reports `use of undeclared
      identifier 'nosuch'` (LRM 16.10). Calls of the assertion's own local
      variables there are reported. Already so on devel. The locals and
      formals are also hidden from these names wholesale (`c.ignore` in
      `assertionDecl`), declared later or not: `int z = w2(1), w2 = 2;`
      with no outer `w2` reports nothing, where slang reports `use of
      undeclared identifier 'w2'`, as an initialiser may refer only to a
      previously declared local (LRM 16.10) and resolves the rest upward
      (LRM 16.8.2). The same for `int z = z(1);`.
- [ ] `bugfix/names-in-sequence-match-items`: no name in the expressions of
      a sequence match item is checked. `int v; sequence s2; int z; (a, z =
      v(2)); endsequence` accepts the call of a variable (LRM 13.5), `(a, z
      = nosuch + f(1,2,3))` accepts an undeclared name and a wrong argument
      count, and `(a, $display(v(3), nosuch))` likewise, also in an inline
      `assert property`; slang and Verilator report them. A call of the
      assertion's own local in a match item is reported, so the checking is
      uneven. Already so on devel.
- [ ] `bugfix/nested-use-before-import-collision`: a wildcard-imported name
      used in a nested scope (`if (1) begin : b localparam int W =
      $bits(x_t); end`) and then declared in the importing scope below
      (`typedef shortint x_t;`) is not reported; slang reports `import of
      'x_t' collides with an existing declaration` (LRM 26.3, Example 1).
      Only a use in the same scope as the later declaration is reported.
      Note: sigils-svparse-issues-from-work/nested-use-before-wildcard-
      import-collision-not-reported.md.
- [ ] `bugfix/explicit-import-after-reference`: an explicit import written
      after a type reference still supplies the name, so `typedef int a_t;
      module m2; localparam int W = $bits(a_t); import p::a_t; endmodule`
      gives `p::a_t` (8) where slang gives the `$unit` type (32), and with
      no outer `a_t` the reference is accepted where slang reports it
      undeclared (LRM 26.3 c: visible from an explicit import prior to that
      point). Note: sigils-svparse-issues-from-work/explicit-import-after-
      type-reference-still-supplies-name.md.
- [ ] `bugfix/type-name-position-in-include`: a typedef brought in by
      `include below a reference is not ordered, because `hiddenAt` treats
      positions in different files as unordered; the "used before" check
      does order across the include, so the two disagree (`W = 8` where
      slang gives 32). Order positions through an include by the include's
      position in the including file. Note: sigils-svparse-issues-from-
      work/include-typedef-below-reference-not-ordered.md.
- [ ] `bugfix/call-of-a-clocking-or-modport-member-through-a-port`: a
      call of a clocking signal or a modport's variable through an
      interface port, `p.cb.x(1)` or `p.mp.x(1)` with `ifc p`, is
      accepted; slang reports `expression is not callable` (LRM 13.5). A
      member of an interface port is checked one level deep only, `p.x(1)`
      (also through a modport-typed port). Already so on devel.
- [ ] `bugfix/call-in-sequence-port-default`: a call of a value in the
      default of a sequence or property port, `int v; sequence s(local
      input int p = v(1)); p == 0; endsequence`, is accepted; slang
      reports `expression is not callable` (LRM 16.8, 13.5). Already so on
      devel.
- [ ] `bugfix/inherited-port-item-direction-and-type`: a name-only port
      item of a sequence or property inherits `local`, its direction and its
      data type from the nearest earlier item with a type written (LRM
      16.8.2); `ast.Arg` records only the inherited `Local`, not the
      direction and type, so a reader of the AST sees an untyped formal.
- [ ] `bugfix/call-of-a-let-formal`: a formal argument of a `let` called
      in its body, `let l(a, b) = a(b); ... x = l(y, 1);` with `y` an
      `int`, is accepted; slang reports `expression is not callable` at the
      let body, and Verilator 5.054 `Found definition of 'a' as a VAR`. LRM
      11.12 expands a let by replacing the formal arguments with the actual
      arguments and then checks the expanded body ("Semantic checks are
      performed to verify that the expanded let body with the actual
      arguments is legal"), so whether the call is an error depends on the
      actual: open whether to report it in the body, as slang does, or per
      instance after substitution, which here would still be an error (`y(1)`).
      Already so on devel.
- [ ] `bugfix/indexed-hierarchical-call`: a call through an element of an
      instance array or a loop generate block, `arr[1].f(1, 2, 3)`, is not
      bound to the function it reaches, so its arguments are not checked
      (LRM 13.5); slang reports `too many arguments`. Only a call of a value
      that way is reported. Already so on devel.
- [ ] `bugfix/call-of-a-sequence-formal`: `sequence s2(sequence y); y(a);
      endsequence` is accepted; slang reports `expression is not callable`.
      Whether a formal argument whose actual is a named sequence may be
      instantiated with arguments is to be read from LRM 16.8 and 16.8.2
      before deciding. Already so on devel.
- [ ] `bugfix/call-of-a-data-typed-formal`: a sequence or property formal
      with a data type called in the body, `sequence s3(int g); g(1) == 1;
      endsequence` instantiated as `s3(v)`, is accepted; slang reports
      `expression is not callable`. By LRM 16.8 c) the actual of such a
      formal is cast to its type and substituted, so it is a value whatever
      the actual is, and the call can be reported in the declaration.
      Already so on devel.
- [ ] `bugfix/randomize-null-in-a-class`: `randomize(null)` inside a class,
      the class's own `this.randomize(null)` (LRM 18.11.1), is taken for
      `std::randomize` and reported as `std::randomize takes variables, not
      an expression` (LRM 18.12); slang accepts it. Already so on devel.
- [ ] `bugfix/call-of-a-checker-formal`: a formal argument of a checker
      called, `checker ch(a); int y; always_comb y = a(1); endchecker`, is
      accepted; slang reports `expression is not callable`. A checker's
      scope and ports are not modelled in sema (LRM 17.2). Already so on
      devel.
- [ ] `bugfix/call-of-a-name-that-is-not-a-value`: a call of a type `T(1)`,
      a class `C(1)`, a covergroup type `cg(1)`, a clocking block `cb(1)` or
      `vi.cb(1)`, or a modport `u.mp(1)` is accepted; slang reports `'T'
      cannot be used in an expression` (LRM 13.5). Already so on devel.
- [ ] `bugfix/assertion-instance-arguments-outside-assertions`: a property
      or sequence given an argument it does not take is reported inside an
      assertion (LRM 16.12.1), but not in a procedural expression, `x =
      pp(1);` with `property pp; 1; endproperty`; slang reports `too many
      arguments`. Already so on devel.
- [ ] `bugfix/with-clause-on-a-member`: `foo().i with (bar)` and `a.i with
      (bar)`, with `i` a struct member, are now reported as calls of a value
      (LRM 13.5); slang reports `unexpected 'with' clause`. Whether the
      clause of the with rule (LRM 7.12) should be cited instead is open.
- [ ] `bugfix/call-without-parentheses`: a task or void function called
      without parentheses (`poke;`) found only above the instance is
      reported as not declared, though LRM 13.5 footnote 42 allows leaving
      them out for a task or void function (note
      `call-without-parentheses-not-resolved.md`). Already so on devel.
- [x] `bugfix/assoc-index-type-cycle-overflow`: `typedef struct{}l_t[C]
      typedef struct{l_t A;}c_t [C] typedef c_t C` overflows the stack in
      `sema.unfinished`, which follows an associative array's index type
      without a guard against a cycle; `svparse check` crashes. Found by
      `FuzzElaborate` once it ran the name check first. Already so on devel.
      A typedef now gets its target only once complete, and none that
      leads back to a typedef still being resolved, through an element or an
      index type: queues, dynamic and associative arrays closing such a
      cycle overflowed or hung too. Such a cycle through a type parameter
      no instance can override (`localparam type T = C; typedef T q_t [$];
      typedef q_t C;`) is reported too, and so is a typedef that a
      parameter's default names above its declaration (LRM 6.18), but not
      a structure pattern's member key. A typedef that names itself after
      a forward typedef (`typedef C; typedef C C [$];`), or in a scope the
      use-before-declaration check does not look in, is reported once.
- [ ] `bugfix/unit-typedef-used-before-declaration`: a type used before its
      typedef is reported only in a module or a package, by a type name
      (`typeName`) or by a parameter's default (`paramTypedefLater`). These
      are accepted, and slang reports each (`used before its declaration`
      or `use of undeclared identifier`), LRM 6.18 having the declaration
      precede any reference:
      `$unit` (`typedef c_t x_t; typedef int c_t;` outside any module);
      an interface (`interface i; typedef c_t x_t; typedef int c_t; ...`);
      `localparam type T = C; typedef int C;` in an interface, a program,
      a generate block or a class; a variable's value (`module m; int x =
      $bits(C); typedef int C; endmodule`); and a parameter's declared type
      (`module m; localparam s_t S = 0; typedef int s_t; endmodule`).
      `typedefLater` looks only in modules and packages. Already so on devel.
      So too a type name used above its typedef in a class, an interface or
      a generate block with no type of that name further out (`class D
      extends B; localparam int W = $bits(a_t); typedef byte a_t;
      endclass`, even when `B` declares `a_t`): it takes the local type
      where slang reports `a_t` undeclared. Likewise `localparam type a_t
      = byte;` or `class C; endclass` below a use with nothing further out.
- [ ] `bugfix/array-pattern-key-type-nested`: an array pattern's key that
      names a typedef declared below is reported only in a parameter's own
      pattern or a typed one (`localparam int A [2] = '{C: 1, default: 0};
      typedef int C;`). Inside a nested untyped pattern a bare-name key is
      let be, since without the pattern's type it may be a structure member
      (LRM 10.9.1, 10.9.2, A.6.7.1).
- [x] `bugfix/enum-in-type-parameter-default`: `module m; localparam type E
      = enum {C0, C1}; localparam E V = C1; E e; endmodule` reported `C1` as
      not declared and not constant. The same cause as
      `bugfix/enum-declared-in-header`, which fixed it.
- [x] `bugfix/enum-declared-in-header`: an enum written as a type anywhere but
      in a typedef or a variable (a parameter or port list, a return type, a
      type parameter's value, `$bits(enum {A})`, a generate or loop header) did
      not declare its members. They are names of the scope around the text of
      the enum (LRM 6.19, 23.9), from their own position on (LRM 26.3), with
      the values of each instance. A struct or union, a constraint, a
      coverpoint and a with clause keep the names of an enum in them to
      themselves, as slang does, though LRM 23.9 lists none of these as scopes.
- [ ] `bugfix/enum-in-bind-and-attribute`: the members of an enum in the
      parameters or connections of a `bind` (LRM 23.11) are not declared in the
      target scope, and those of one in an attribute value (LRM 5.12) are not
      declared at all, as the tree has no attributes. Already so on devel.
- [ ] `bugfix/covergroup-argument-defaults-not-checked`: `covergroup g(int e =
      nosuch);` is accepted, so a default that uses a later name is too (LRM
      19.3, 23.9). slang reports both. Already so on devel.
- [ ] `bugfix/pattern-variable-of-a-second-matches`: in `if (a matches tagged V
      .v &&& b matches tagged V .w &&& w > v)`, `w` is reported as not declared
      (LRM 12.6). slang accepts it. Already so on devel.
- [ ] `bugfix/bits-of-a-user-defined-net`: `nettype logic [3:0] nt; module m; nt
      n1; if ($bits(n1) != 4) $error("x"); endmodule` reports the `$error` (LRM
      6.6.7, 20.6.2). slang gives 4. Already so on devel.
- [ ] `bugfix/prototype-with-an-enum-type`: an enum written in the prototype of
      an extern method or a modport import, and again in the definition, makes
      two types that do not match (LRM 6.22.1, 8.24), which is not reported.
      slang reports it (`slang/type/enum-mismatch-corner-cases`). Already so on
      devel.
- [ ] `bugfix/overridable-type-parameter-cycle`: a cycle through the default
      of a type parameter an instance could override, `module m; typedef C;
      parameter type T = C; typedef T q_t [$]; typedef q_t C; C x;
      endmodule` with `m` a top, is accepted, the types left invalid without
      a word (LRM 6.18). The name check follows only parameters no instance
      can override, since an override may close no cycle (slang accepts the
      same module given `#(.T(int))`); this needs a check per instance.
      Already so on devel.
- [x] `bugfix/qualified-typedef-of-same-name`: `typedef K::q_t q_t;` with
      `K` a class, `typedef K#(byte)::q_t q_t;`, and the interface-based
      `typedef p.n_t n_t;` (LRM 6.18) are reported as `q_t`/`n_t` used
      before its declaration: `typeName` looks up the bare name, not the
      qualified one, and finds the typedef being declared. slang accepts
      them. Already so on devel. Done in
      `bugfix/type-name-position-aware-lookup`, with `typedef q::a_t a_t;`
      and `typedef $unit::a_t a_t;`.
- [x] `bugfix/type-name-position-aware-lookup`: a type name is looked up
      among what is declared before it (LRM 26.3, 6.18), so a typedef below
      the reference, in its scope or an enclosing one, is passed over for a
      type of the same name further out (`Scope.LookupAt`). With `typedef
      int a_t;` outside, `typedef a_t a_t;`, `typedef a_t a_t [2];` and
      `typedef a_t a_t [$bits(a_t)];` in a class, interface, program,
      generate block, function, task, named block or nested module are the
      outer int, as `c_t x; typedef byte c_t;` and a parameter's default
      above the typedef are; `typedef a_t b_t; typedef b_t a_t;` is no
      cycle. In LRM 8.24's example the prototype's type and the out-of-block
      declaration's name different typedefs, which is reported. A typedef
      after a wildcard-imported use of its name is reported (LRM 26.3), and
      one in a package that thereby names the unit's type (LRM 26.2). With
      no declaration above, a use before the typedef and a typedef naming
      itself after a forward typedef are reported as before. A wildcard
      import written after a type name supplies nothing to it (LRM 26.3), an
      outer variable or parameter found for a type name is reported as no
      type (a parameter was not before, `parameter a_t = 3; module m; a_t
      x;`), `$bits` of such a variable is its width (LRM 20.6), and an
      out-of-block argument type written `C::T` is compared by declaration
      too (LRM 8.24). A local type parameter or class below a reference is
      passed over as a typedef is, and a wildcard import written after a
      reference supplies nothing to it, type or value, typedef below or not.
      The order counts only within a scope the reference is written in: a
      bind written above its target sees all the target declares (LRM
      23.11). A forward typedef declares the name from where it is written
      for a class or type parameter as for a typedef (`typedef class B;`
      ahead of mutually referring classes). The first qualifier of a class
      scope resolution (`a_t::W`, `C::T`) is ordered the same way
      (`Scope.LookupQualifiedAt`); a package name is not.
- [ ] `bugfix/type-name-position-in-macro`: `LookupAt` does not order a
      reference or a typedef written by a macro, so with `typedef int a_t;`
      outside, `` `define T a_t `` and `` `T x; typedef byte a_t; `` in a
      module give x the local byte; slang takes the outer int (LRM 26.3).
      The position of a macro's use would order it. A value is not ordered
      either: with `int x = 5;` outside, `` `define X x `` and `int y = `X; int
      x = 2;` in a module, y has the local x (`valueBelow`).
- [ ] `bugfix/struct-member-names-outer-type`: with `typedef int a_t;`
      outside, `typedef struct { a_t f; } a_t;` is still reported as a
      struct holding itself, as slang reports it, though by LRM 26.3 the
      member's `a_t`, written above the typedef's name, would be the outer
      int (slang resolves `typedef a_t a_t;` and `typedef enum a_t {...}
      a_t;` outward). Needs a reading of 6.18 and 26.3 before changing.
- [x] `bugfix/inherited-type-before-local-typedef`: a class that declares a
      name itself replaces the member of that name it inherits (LRM 8.15,
      23.9), so a reference above the class's own typedef skips the
      inherited member and the search goes outward (LRM 26.3), as slang has
      it. `class K extends B; typedef a_t a_t; endclass` with no outer
      `a_t` is now reported as defined in terms of itself (LRM 6.18).
- [ ] `bugfix/type-parameter-default-names-own-name`: `typedef int a_t;
      module m #(parameter type a_t = a_t);` is reported as a type parameter
      defined in terms of itself; slang takes the default to be the outer
      int. Already so on devel.
- [ ] `bugfix/value-declared-after-use-finds-outer`: a name in an expression
      or a type above a declaration of that name in its block now means the
      outer one (LRM 26.3), as in `int x = 5; module m; int y = x; int x =
      2; endmodule`. Left are the declaration that names itself, `parameter
      int p = 5; module m; localparam int p = p + 1;`, reported as a
      parameter that depends on itself where slang takes the outer one, the
      connection of an instance, `if (1) begin : g sub u(w); int w; end`
      with an outer `w`, reported as used before its declaration, the header of
      a loop generate whose block is named like its limit, `i < N; i++) begin :
      N`, reported as not constant, and the
      checks that look a name up for themselves (the destination of `$cast`,
      the event of an assertion, a clocking block). An instance `sub s();`
      below a use of `s.a` or `$bits(s)` hides an outer struct `s` too. Already
      so on devel.
- [ ] `bugfix/scoped-variable-in-a-constant`: a variable named with `::` or
      by a hierarchical name is not reported where a constant is needed (LRM
      11.2.1): `logic [pk::PV:0] x;`, `C#(pk::PV)::V`, `C#(C#(1)::q)::V` with
      a static property `q`, and `C#(g.K)::V` with a parameter of the block
      `g`. Nor is `C#(type(w))::V` for a value parameter (LRM 6.20.2). slang
      reports each. Already so on devel.
- [ ] `bugfix/bind-type-parameter-override-visibility`: a type name
      overriding a type parameter in a bind is to be visible and matching in
      both the scope of the bind and the target (LRM 23.11). Accepted, where
      slang reports each: `bind tgt chk #(.T(a_t)) u();` with `a_t` declared
      only in `tgt`, and the same with a `$unit` `a_t` of another type,
      whether the bind is written above or below `tgt`.
- [ ] `bugfix/bind-wildcard-candidate-import`: a bind does not import a
      wildcard candidate its target has not already imported (LRM 23.11), so
      `bind tgt chk #(.W($bits(a_t))) u();` with `module tgt; import p::*;
      endmodule` and nothing in `tgt` naming `a_t` leaves `a_t` undeclared,
      as slang reports; svparse takes `p::a_t`.
- [ ] `bugfix/bind-target-instance-relative-path`: `module top; tgt t();
      bind t chk u(); endmodule` reports that the bind target `t` matches no
      module or instance; slang binds into `top.t` (LRM 23.11:
      `bind_target_instance` is a hierarchical identifier). So does each name of
      a list, `bind tgt : t chk u();`. Needs a reading
      of where that name is resolved from. A name in a list that leads nowhere
      from the top is looked for in each instance of the module instead, which
      the LRM does not say, and which binds into an instance of another module:
      `bind mid : k chk c();` with `leaf k();` in `mid` binds into each `k`, where
      slang reports the name. Another case is a silent wrong result: with `top2 sub();
      sub s(); bind sub chk c();` in `top`, where `sub` is an instance and a
      module, `c` is bound into `top.s`, and LRM 23.11 says that such a name
      means the instance (slang: `top.sub`).
- [ ] `bugfix/forward-typedef-resolved-by-type-parameter`: `typedef T;
      localparam type T = byte;` in a module is accepted, the forward typedef
      completed by the type parameter; slang reports that the forward
      typedef does not resolve to a data type. LRM 6.18 asks that the name
      resolve to a data type within the same scope; whether a type parameter
      does needs a reading. Already so on devel.
- [ ] `bugfix/extends-names-type-declared-below`: the class an `extends`
      names is looked up without regard to position, so with `typedef C1
      a_t;` outside, `class D extends a_t; endclass typedef C2 a_t;` in a
      module takes the local C2; slang takes the outer C1 (LRM 26.3). The
      lookup runs inside the walk that resolves base classes. Likewise a
      class of the generate block, declared below the use, is taken for one
      of that name in the module, as a base or as the class of a typedef
      before `::`, so a value taken through it is wrong or unknown.
- [ ] `bugfix/type-parameter-class-scope-constant`: `module m #(type T =
      C1); localparam int W = T::W;` reports `T::W` as not constant; slang
      takes the class's parameter (LRM 8.23, 6.20.3). Already so on devel.
- [ ] `bugfix/let-in-constant-expression`: `let L = 4;` and `let L() = 4;`
      used as `localparam int W = L;` are reported as not constant; slang
      accepts both. LRM 11.12 and 11.2.1 do not say whether a let
      expression may be constant, so this needs a reading first.
- [x] `bugfix/class-typedef-of-own-specialisation-overflow`: `class C
      #(int i = 0); typedef C#(1)::A A; endclass module m; C c; endmodule`
      overflowed the stack (`svparse check` crashed): resolving the typedef
      specialises C, whose typedef resolves the specialisation again, each
      time in a new binder (`overriddenTypedef`, `classEnv`), so nothing
      saw the cycle. Found by `FuzzCheckNames`. The environments made on
      the way from one question now share what is being followed
      (`sema/specchain.go`). The same member of the same
      specialisation, by the values and types it is given, met again needs
      itself. Where the values differ every time a question is bounded, by
      1024 references into members already being followed and 65536
      different members inside one of them. Naming a finished member again,
      in a loop or a long struct, is not counted, and without recursion
      the bound is 262144 different members in one type, or 16384 typedefs
      of a class that each name the last through a specialisation.
      The name check reports a typedef of a class whose own declaration names
      itself (LRM 6.18), by following it as the binder does. A type
      written directly in that declaration is followed through a `?:`
      whatever its condition, so one that a value would end is an error too.
      For one class that is LRM 6.18: a type is declared before it is
      used. For two it was decided, as the conservative reading (see
      `feature/two-class-recursion-ended-by-a-value`). What depends on the
      values, a recursion through a constant function that runs into the
      limit or needs itself, is reported only for an elaborated instance, in
      its selected generate blocks and with its values.
- [x] `bugfix/finite-parameter-recursion`: `class F #(int n = 1); localparam
      int V = (n <= 1) ? 1 : n * F#(n-1)::V; endclass` gives `F#(4)::V` the
      value 24, under the limits of `sema/specchain.go` (LRM 8.25). slang gives
      the value and reports possibly infinite recursion.
- [x] `bugfix/interface-parameter-of-own-instance-overflow`: `interface bus
      #(W = p.W); logic [W-1:0] v; localparam int L = $bits(p.v);
      endinterface module A; if (1) begin : g bus p(); end endmodule`
      overflowed the stack. It ends now, with an error at L; slang reports
      the `W` that needs itself (LRM 6.20.1). Done in
      `bugfix/specialised-parameter-inside-parameterised-class`.
- [ ] `bugfix/type-in-an-arm-of-a-constant-function`: in a constant function
      `(i <= 0) ? 0 : $bits(C#(i-1)::A)`, or another size query, works the type
      out only if the arm is taken (LRM 11.3.5), so that the recursion ends. A
      cast to such a type, `C#(i-1)::A'(3)`, still works it out either way: the
      type is then given up, without a word, and the function has no value.
- [ ] `perf/class-body-specializations`: win back the time that lint takes
      since a class body names the specializations it means, where it was given
      the declared class for nothing. Medians of 12 runs, with devel before it
      (19bf55b4) first: riscv-dv 330 and 370 ms, 350 and 401 MB, 13.3 and 14.5 G
      instructions; uvm 220 and 250 ms, 256 and 263 MB; tnoc 490 and 500 ms, 450
      and 439 MB. In a profile of riscv-dv the largest part is
      `binder.specializeArgs`, some 15 ms of CPU a run, half of it under
      `checkSpecializations`, with the allocation and collection that its
      binders, environments and maps bring: the same `#(...)` is worked out
      again wherever it is named. The other case is a recursion asked for by
      many: 3000 instances that each name `F#(n)::V` for an n up to 800 take 5.5
      to 6.6 s (0.06 s before, without the right values), as each question
      follows its chain anew: the answers of one are not kept for the next.
- [ ] `perf/specialised-members-resolved-again`: a member named through a
      specialisation (`K#(1)::A`) is worked out at every reference, so a
      plain chain of 3000 classes, each naming the next, takes about 15 s.
      Within one question the answers are remembered once it is long, so
      classes that each name the next one twice no longer take time that
      doubles with each. slang makes each specialisation once. Already so on
      devel.
- [x] `bugfix/type-parameter-through-specialisation`: `C#(1, byte)::T` is a
      byte (LRM 8.25.1), and a default that leads to ever new specializations
      (`class C #(int i = 0, type T = C#(i+1)::T);`) is reported where a use
      needs it.
- [ ] `bugfix/typedef-through-type-parameter-scope`: the typedef case is
      covered by `bugfix/bits-of-inherited-class-typedef`. A value read as
      `localparam int V = T::V;` still needs a separate check against LRM
      8.23, which restricts selecting a type through a type parameter.
- [ ] `bugfix/member-inherited-through-type-parameter-base`: `class D3 #(type
      P = int); typedef P TT; endclass class D4 #(type B = D3#(int)) extends B;
      endclass` reports `D4#(D3#(shortint))::TT` as not declared; slang makes it
      a shortint (LRM 8.13, 8.25). Already so on devel.
- [ ] `bugfix/base-specialization-in-class-assignment`: with `class top #(int w
      = 3) extends base#(w*2);`, a `top#(5)` is assigned to a `base#(9)` without
      a word, though its base is `base#(10)` (LRM 8.14, 8.25); slang reports
      it. `Class.Super` is the base as declared. Already so on devel.
- [ ] `bugfix/virtual-interface-values-in-type-matching`: `drv#(virtual
      bus#(5))` is assigned to a `drv#(virtual bus#(4))` without a word: `Matches`
      compares virtual interfaces by name, though the parameter values are part
      of the type (LRM 25.9, 6.22.1, 8.25); slang reports it. Only a direct
      assignment of one virtual interface to another compares them. Already so
      on devel.
- [ ] `bugfix/virtual-interface-inside-its-interface`: in an instance `bus#(4)`
      of `interface bus #(int W = 8)` that declares `virtual bus v;`,
      `$bits(v.d)` is 4, that of the instance, not the 8 of the default (LRM
      25.9). Already so on devel.
- [x] `bugfix/enum-values-of-a-module-parameter`: `module s #(int n = 1);
      typedef enum {P1 = n, R1 = 1} e;` was reported for a value used twice (LRM
      6.19) though the only instance gives n the value 2, and not when the
      default is 5 and the instance gives 1. An enum that rests on a parameter
      or genvar is now judged with the values of each instance, generate block
      or class specialization, by one rule for all of them (`checkEnums` in
      `elab`), and any other once, where it is written. It makes no
      difference whether the enum is in the default of a parameter that is
      overridden: LRM 6.19 has no exception, and slang reports it too. An enum
      in a method or constraint written out of its class is judged with each
      specialization of the class (LRM 8.24, 18.5.1).
- [x] `bugfix/enum-value-of-an-earlier-member`: `typedef enum {A = 2, B = A *
      2} t;` silently gave B the value 3: a value that was not worked out was
      one more than the value before it, and that of any member that reads an
      earlier one was not, if the enum was a typedef or was asked for by the
      name of a member first. While an enum is open its members now have their
      type and value (LRM 6.19), and a value that cannot be worked out is
      unknown, with those after it (`EnumMember.Unknown`). A value is worked out
      in the bits of the base type, and extended by its own sign;
      repeats, the ends of the base type and counting past the greatest value
      are judged in all the bits of a base type of any width.
- [ ] `bugfix/enum-value-through-a-function-of-itself`: an enum value that
      depends on itself through a function gives no error: `enum int {F =
      bar()} v; function int bar(); return F; endfunction` (LRM 6.19, 13.4.3).
      slang reports a cyclic dependency. Already so on devel.
- [ ] `bugfix/enum-in-a-checker-body`: the members of an enum in the body of a
      checker are not declared, as the checker's scope is not modelled: `checker
      c; enum {A, B} v; int A; endchecker` is accepted (LRM 6.19, 17.2, 23.9).
      Nor is a value judged that is made of an earlier member: `enum {A = 1,
      B = A} v;`. slang reports both. Already so on devel.
- [x] `bugfix/enum-value-reads-its-own-name`: in `localparam int A = 3; if (1)
      begin : g typedef enum {A = A + 1, B} t;` the value read the member
      itself, and B silently had a wrong value. A member is not visible in its
      own value (LRM 6.19: "other enum named constants", 26.3), so the outer A
      is meant, and with none the use is reported (LRM 6.5).
- [ ] `bugfix/parameter-value-reads-its-own-name`: `localparam int A = A + 1;`
      in a block, with an A around the block, is reported as depending on
      itself. By LRM 26.3 the outer A is meant, as for an enum member; slang
      gives 4 for an outer 3. Already so on devel.
- [ ] `bugfix/iterator-in-inline-constraint`: `o.randomize() with { x >
      w.sum(k) with (k + 1); }` reports `k` as not declared (LRM 7.12, 18.7).
      Already so on devel.
- [ ] `bugfix/specialization-named-out-of-its-class`: a specialization named
      only in a method written out of its class is not judged: `function void
      C::f(); D #(N) d; endfunction` with `typedef enum {A = n, B = 1} e;` in D
      and `C #(1)` is accepted, and reported if the method is written in C (LRM
      8.24, 8.25, 6.19). slang reports both. Already so on devel.
- [ ] `bugfix/pasted-enum-member-declared-twice`: two members of one name in
      one scope are not reported if a macro makes both names with a double
      backtick, as both have the position of its use (LRM 22.5.1) and are
      taken for one member of an enum with several declarators (LRM 6.19).
      slang reports them. Already so on devel.
- [ ] `bugfix/self-holding-type-reported-in-some-runs`: `localparam type S =
      struct packed { struct packed { S x; } y; }; wire S w;` is always
      reported for S (LRM 6.18), and in some runs only also for the net type
      (LRM 6.7.1), depending on which check asks for the type first. Already so
      on devel.
- [ ] `bugfix/enum-method-without-parentheses`: `x.next` of a constant of an
      enum type is reported as not constant, where `x.next()` is not (LRM 6.19.5,
      13.4.1, 13.5.5). Already so on devel.
- [ ] `bugfix/clocking-skew-names`: a name in a clocking skew is not checked:
      `input #(nosuch) q;` and `default input #nosuch;` are accepted (LRM
      14.3, 23.9). slang reports both. Already so on devel.
- [ ] `bugfix/untyped-formal-is-one-bit`: an untyped formal argument of a
      property or sequence counts as one bit, not as what is given to it (LRM
      16.8), so `property p(a); ... $bits(enum logic [$bits(a)-1:0] {A = 3})` is
      reported as out of range. Already so on devel.
- [ ] `bugfix/package-class-parameter-cycle`: a localparam of a class that
      needs its own value through the class (`class C #(int i = 0); localparam
      int V = C#(i+1)::V; endclass`, or two classes whose values need each
      other) is reported (LRM 6.20.1) only where an evaluation meets it, and
      one with ever new values as a limit at the use. A
      check of the declarations was tried and taken out: value names are not
      looked up by position yet (`bugfix/value-declared-after-use-finds-outer`),
      so it reported legal code. The LRM cases
      `6.20.1-localparam-needs-itself-in-an-operand` and
      `8.25-localparam-through-next-specialization` are in the baseline.
      Already so on devel.
- [ ] `bugfix/base-argument-cycle`: `class B #(type T = int); typedef T A;
      endclass class C #(int i = 0) extends B#(C#(i+1)::A); endclass`, or a
      size so given to the base, is reported as a limit where `C#(2)::A` is
      used, not under LRM 6.18 at the extends clause, and not at all without a
      use, though the A of any C is the A of the next (LRM 6.18, 8.25); slang
      reports it. The base's name is looked up without regard to position, so
      a check of the declaration has to wait for that.
- [ ] `feature/two-class-recursion-ended-by-a-value`: decide whether to
      accept `typedef class D; class C #(int i = 0); typedef logic [((i <= 0) ?
      0 : $bits(D#(i-1)::B)):0] A; endclass class D #(int i = 0); typedef
      C#(i)::A B; endclass`, where `C#(3)::A` ends by its value. A typedef may
      refer to a type of a forward class (LRM 6.18, 8.23) and `?:` does not
      evaluate the operand it does not need (LRM 11.3.5), but the LRM does
      not address recursive specialisation. It is reported under 6.18 by
      decision; the same recursion through a constant function is accepted.
- [ ] `bugfix/class-parameter-default-cycle`: a parameter default that needs
      itself (`class C #(int i, int W = $bits(C#(i+1)::A)); typedef logic [W:0]
      A; endclass`) is reported at a use that leaves W out, and for a value
      that grows as a limit, not at W. A class whose every use gives W a value
      is left alone (LRM 6.18 does not say whether that is one; slang
      reports it).
- [ ] `bugfix/endless-member-of-an-unused-handle`: with a class whose `A`
      never ends for a negative `i`, `C#(-1) h;` in a module is accepted
      without a word though the class has a member `A v;` (LRM 6.18, 8.25);
      `$bits(h.v)` reports it only in a constant, such as a localparam
      (`bugfix/type-without-end-outside-a-constant`). The body of the
      specialisation is checked, but nothing is reported there: a body also
      names specialisations that no instance needs (`C#(i-1) next;`), whose
      types may never end in legal code.
- [x] `bugfix/function-of-a-specialisation`: `C#(3)::f()` runs `f` with the
      parameters of `C#(3)` (LRM 8.25.1), if its body is in the class. The
      out-of-block `C#(5)::f()` of LRM 8.25.1 is
      `bugfix/out-of-block-constant-method`.
- [x] `bugfix/enum-member-of-a-specialisation`: `C#(3)::X` is a member of the
      `e` of `C#(3)`, so assigning it to a `C#(3)::e` needs no cast (LRM
      6.19.3, 8.25).
- [ ] `bugfix/type-without-end-in-a-package`: a type that never ends for its
      values (`typedef C#(-1)::A t;`) is reported only in an elaborated
      instance: one written in a package or in the compilation unit has no
      type, and nothing is said, also where a module declares a variable of
      it. The Model alone, without elaboration, reports none.
- [ ] `bugfix/type-without-end-outside-a-constant`: in an elaborated instance
      too, a type that never ends, needs itself for its values (`C#(1-i)`), or
      recurses past the limit of 1024 is reported only where a constant or
      the declared type of a variable, struct member, typedef or argument needs
      it. Nothing is said, though the type is used, of `$bits(C#(N)::A)` in a
      packed or unpacked dimension of a variable, a continuous assignment, a
      variable initialiser or `$display`; `$size(C#(N)::A)` in an initialiser;
      `$bits(h.v)` through a handle in an assignment, an initialiser or a
      dimension; the return type of a function; the type of a port; a cast; or a
      type argument (`T1#(C#(N)::A)::X x;`). If a constant needs the size of
      that last one the type is reported, with a second error that `$bits` of
      `X` is not known. slang reports all of these, and a recursion through a
      function that ends as well (LRM 6.18, 8.25).
- [x] `bugfix/extern-static-constant-function`: evaluate an extern static
      function in its class specialization, using the prototype's defaults
      and the out-of-block definition's arguments and locals. Follow the
      body when checking dependencies and cycles (LRM 8.24, 13.4.3).
- [x] `bugfix/package-scoped-type-argument`: a specialization with a package
      name before it is a type where it is a type argument, `K#(p::K#(p::L))`
      (LRM 8.25, 26.3).
- [x] `bugfix/type-parameter-default-of-earlier-one`: `class P #(type X = L,
      type Y = X)` gives `P#(L)` the Y that is its X (LRM 6.20.1, 6.20.3).
- [x] `bugfix/inherited-member-through-base-parameter`: `C#(byte)::A`, which
      `class C #(type U = int) extends B#(U);` inherits, is what the base has
      with U a byte (LRM 8.13, 8.25).
- [ ] `bugfix/class-member-type-cycle`: the declared type of a class
      variable, or the return type of a method, that leads back to itself
      (`static logic [$bits(C#(i+1)::x):0] x;`, `static function logic
      [$bits(C#(i+1)::f()):0] f();`) is reported only where a constant, or a
      declaration of an elaborated instance, needs it, and one that is needed
      in an initial block alone (`$bits(C#(3)::m)`) is not; slang reports each
      declaration (LRM 6.18).
- [ ] `bugfix/cycle-without-parameters`: a type that needs itself through a
      class and an interface with no parameters (`class C; virtual lb h;
      typedef logic [$bits(h.m):0] A;` with `C::A m;` in `lb`), or through a
      hierarchical name (`logic [$bits(top.a):0] a;` in `top`), has no type and
      nothing is said (LRM 6.18); slang reports it. Already so on devel, or an
      overflow there.
- [ ] `bugfix/virtual-interface-method-type`: a function called through a
      virtual interface, an interface port or an element of an array of
      instances, `$bits(v.f())`, has no type (LRM 25.9, 25.7). Nor has a member of
      a generate block or of another instance in an interface reached through a
      virtual one (`v.g.x`, `v.jj.x`), a clocking signal whose expression names
      one, or an expression of the modport m through a port declared `interface
      j` and connected to `i.m` (LRM 25.5.4): their widths are not checked.
- [ ] `bugfix/interface-port-in-a-class-of-the-module`: with `module s(bus p);
      class C #(int j = 1); localparam int L = $bits(p.d); endclass`, `C#(2)::L`
      has the size for the defaults of `bus`, not for the instance connected to
      p (LRM 25.3, 8.25); slang gives that of the instance. Already so on devel.
- [ ] `bugfix/virtual-interface-member-qualifiers`: of the qualifiers before
      `virtual bus v;` in a class only `static` is kept, so a `local` or
      `protected` one may be named from outside and a `const` one assigned
      (LRM 8.18, 8.19). Already so on devel.
- [ ] `bugfix/inherited-value-through-type-parameter-base`: a name that a class
      inherits through a base that is its type parameter (`class E #(type P =
      B#(3)) extends P; localparam int q = N;` with an `N` in B and another
      outside) has no value where the outer one is a variable, and the value of
      the outer one where that is a constant (LRM 8.25, 23.9). slang gives the
      member of the base. A class name so inherited is judged as the outer
      class too. Already so on devel.
- [ ] `bugfix/body-of-a-specialization-named-in-an-expression`: elaboration
      checks the body of each specialization a declaration names, but not of
      one that is named only in an expression (`i = B#(6)::f();`) or before the
      `::` of a type (`B#(6)::t x;`), so an assignment or a localparam that is
      wrong for `B#(6)` alone is accepted. slang reports it (LRM 8.25). Only
      the values of its enums are judged (LRM 6.19). A localparam of a body
      that is checked, but which nothing needs, is not evaluated either:
      `localparam int L = T#(logic [D#(j)::s + 1:0])::W;` with a string `s`
      gives no error. Already so on devel.
- [ ] `bugfix/generic-class-before-scope`: the bare name of a class with
      parameters before `::`, outside the class, is illegal (LRM 8.25.1). It is
      reported in an expression, `C::q`, but not in a type, `C::t x;`, nor with
      a package or `$unit` before it, `pk::C::q`; slang reports both. Already
      so on devel.
- [ ] `bugfix/unit-scope-not-parsed`: `$unit::` before a type is a syntax error
      where nothing else says that a type follows: the base of a class, `class E
      extends $unit::C#(5);`, a declaration that begins a statement or stands in
      a function, `begin $unit::t x; end`, and the variable of a `for` loop. It
      is a package_scope (LRM A.9.3, 3.12.1), and `pk::` is read there. slang
      accepts them. Remove the exceptions in `internal/specgen/through.go` and
      `internal/driver/specprefix_test.go` with it. Already so on devel.
- [ ] `bugfix/mixed-parameter-lists-of-instances`: values given both by order
      and by name are an error (LRM 23.10.2), which is reported for a class but
      not for an instance, `sub #(1, .B(2)) u();`, or a virtual interface,
      `virtual bus #(1, .T(int)) v;`. Already so on devel.
- [ ] `bugfix/type-of-a-type-parameter-through-a-class`: `A2#(1, A2#(5))::T::t`,
      a type of the class that the type parameter `T` stands for, is reported as
      not declared (LRM 8.23, 8.25); slang accepts it. Already so on devel.
- [ ] `feature/lint-sign-of-a-vector-of-unknown-width`: in a class looked at as
      it is declared, `bit [L-1:0] b;` with an `L` that rests on a parameter has
      no type at all, so `sign-compare` says nothing of `b < s` with an `int s`,
      though `b` is unsigned whatever `L` is (LRM 6.11.3, 11.8.1). It did while
      such an `L` had the value of the defaults. The type needs a width that may
      be unknown.
- [ ] `bugfix/enum-of-another-specialization`: `A#(1)::e` and `A#(2)::e` are
      taken as one type if their members have equal values, so one is assigned
      to the other without a word, and so are two structs. Each specialization
      declares its own typedef, and one matches only itself (LRM 6.22.1 c, d,
      8.25); slang reports it. Already so on devel.
- [ ] `bugfix/static-property-in-a-constant`: `localparam int a = C::s;` with
      `static int s = 3;` is now rejected by the evaluator. With a generic
      class, `C#(2)::s` still gives no diagnostic for the invalid read
      (LRM 11.2.1, 6.20.2). Slang reports both.
- [ ] `bugfix/class-parameter-value-not-constant-through-another`: a value for
      a class parameter that is no constant only through a localparam it names,
      `D#(D#(1)::IV) x;` with `localparam int IV = $time;`, is accepted where
      nothing needs the value (LRM 6.20.2, 11.2.1); slang reports the
      localparam. Already so on devel.
- [ ] `bugfix/class-parameter-given-a-varying-function`: `C#(nf()) h;` with a
      user function `nf` that calls `$random` is accepted where nothing needs
      the value (LRM 13.4.3, 11.2.1), and so is a value for a type parameter
      named through a class, `.T(B#(3)::N)` (LRM 6.20.3); slang reports both.
      Already so on devel.
- [ ] `bugfix/sizes-in-a-class-as-declared`: the type of a member such as
      `logic [n-1:0] v;` has the shape of the defaults where the class is only
      looked at as it is declared, by an editor or for a class no instance
      uses (LRM 8.25). Nothing is reported from it. Already so on devel.
- [ ] `bugfix/nonlocal-statics-in-constant-functions`: class parameter
      evaluation, extern static methods and calls through a class reject a
      helper reading or writing a static property (LRM 13.4.3). The
      interpreter still permits work on class statics through an object,
      including the constructor counter in `TestConstantFunctionClasses`.
      A selected default `M=f()` whose function reads a static also goes
      unreported when no use needs its value, as on devel.
- [ ] `bugfix/static-property-of-another-specialization`: a constant function
      that reads or writes a static property of another specialization
      (`C#(3)::count`), or calls a method on an object of one, has no value
      (LRM 8.25: each specialization has its own static properties, 13.4.3).
- [x] `bugfix/constant-call-through-class-type-parameter`: inline and
      out-of-block static constant functions now resolve `T::h()` through
      the actual class type, including inherited methods, and use its
      specialization for defaults and evaluation (LRM 8.23, 13.4.3).
- [x] `bugfix/skipped-nonconstant-helper-by-class-name`: check helpers
      named through a class directly, as for calls through a type parameter.
      A skipped call to a helper that uses `$fopen` disqualifies the caller
      from constant evaluation (LRM 13.4.3, 11.2.1).
- [ ] `bugfix/deep-skipped-recursive-specializations`: a constant function
      with a skipped call to `R#((N>=201)?201:N+1)::f()` can miss an array
      size mismatch first reached at N=201 from N=1 (LRM 7.6, 13.4.3).
      The reference walk stops expanding recursive calls with the same
      types at the interpreter depth limit, or earlier when a branching
      recursion uses half the work budget. Also missed on devel.
- [x] `bugfix/class-type-parameter-call-without-parentheses`: evaluate
      `T::h` and `J::h` with the same defaults and skipped-call checks as
      `T::h()` and `J::h()` in inline and out-of-block constant functions.
      Directly recursive nonvoid calls and selections from a function
      result still need parentheses (LRM 13.4.1, 13.4.3, 13.5.5, A.8.2
      footnote 42).
- [x] `bugfix/class-type-parameter-constant-members`: inline and out-of-block
      static constant functions read `T::h` as a class parameter, localparam
      or enum literal in the specialization that declares it, including
      inherited constants. Check parameter reads against the original call
      even through a helper or a selected default (LRM 8.23, 8.25, 13.4.3).
- [ ] `bugfix/class-constant-call-order-across-expansions`: a macro emitting
      both `localparam int A=C#(D)::f();` and the later `localparam int h=7;`
      in D hides the forward read of `T::h` in f. Slang rejects it under
      LRM 13.4.3. The current check cannot order positions within one
      expansion or in different files.
- [ ] `bugfix/skipped-typedef-used-as-value`: a constant function accepts
      `if (0) return T::h;` when h is a typedef of the class supplied for
      T. Slang rejects the type used as a value. Already so on devel.
- [ ] `bugfix/bits-of-typedef-selected-through-type-parameter`: in a
      static function, `$bits(T::h)` gives no value when T names a class
      with `typedef bit [6:0] h;`. Slang gives 7. Check the restriction
      on selecting a type through T (LRM 8.23, 20.6.2). Already so on devel.
- [ ] `bugfix/out-of-block-matching-vectors`: the declaration check
      rejects `bit signed [31:0]` for an extern method returning or taking
      `int` even though the two types match (LRM 6.22.1 e, 8.24).
      slang accepts both forms.
- [ ] `bugfix/out-of-block-return-type-declaration`: LRM 8.24's rule that a
      name in a prototype and in the out-of-block declaration's header
      resolve to the same declaration is checked for argument types only,
      not for the return type or for names in default values.
- [ ] `bugfix/inherited-specialised-member-assign-check`: a member inherited
      from a specialised base is not type-checked where it is assigned:
      `typedef struct { int a; } A; class B #(type T = int); typedef T tq
      [$]; tq q; endclass class K extends B#(A); endclass module m; K k; int
      s; initial begin k = new; s = k.q[0]; end endmodule` is accepted (so
      is `T q [$];` in `B`), though `B#(A) k;` with the same assignment is
      reported (LRM 6.22.3); slang reports both. Already so on devel.
- [ ] `bugfix/for-init-second-type-printed`: `FuzzParseStmtNeverPanics`
      finds `for(A A=0,B A=0;;);` printed as `for (A A = 0, A = 0; ; ) ;`,
      which reads back as a different tree: the printer drops what the
      second for initialisation names before its `=` (LRM 12.7.1,
      for_variable_declaration in A.6.8). Already so on devel.
- [ ] `bugfix/or-edge-argument-printed`: `FuzzParseStmtNeverPanics` finds
      `A0(00or edge 0);` printed as `A0(00 or @(edge 0));`, which no longer
      parses (`expected an expression, found ")"`): an `or edge` operand of a
      call argument is printed as an event control. Already so on devel.
- [ ] `bugfix/upward-let-sequence-property`: a let, sequence or property
      called by a simple name declared only in a module above
      (`slang/lookup/upward-lookup-of-sequences-properties-and-lets`) is
      reported. LRM 23.8 names tasks, functions, named blocks and generate
      blocks for the upward search; slang looks these up too. Needs a
      reading of 16.8, 16.12 and 11.12 before deciding.
- [ ] `bugfix/wildcard-import-after-call`: a call of `f` that two wildcard
      imports of one scope supply, one written after the call, is reported,
      though only an import before the reference counts (LRM 26.3 Example 3,
      `slang/lookup/wildcard-import-lookup-4`). Already so on devel.
- [ ] `bugfix/takeover-env-types`: elaborated again with `Options.Previous`
      and nothing changed, the top `m` of
      `slang/parameter/type-parameters.sv` has an environment whose `Types`
      lack `asdf` and `basdf`, the type parameters its generate block
      declares, which elaborating from nothing puts there (`Dump` differs).
      Already so on devel; found comparing reuse with `DisableSharing` over
      the suites, which is otherwise the same.
- [ ] `bugfix/class-per-module-instance`: a class declared in a module is one
      generic class per instance of the module (LRM 8.25), but svparse has one
      class per declaration: with `module m; class C #(int N); ... endclass
      C #(1) h; endmodule` instantiated as `a` and `b`, `a.h = b.h` is
      accepted (slang rejects it), and a member typed by a module parameter
      takes the width of one instance only. The `Fingerprint` of a
      specialization hashes its `Generic` class by identity, so it inherits
      this: two instances' specializations hash alike.
- [ ] `chore/elab-specialization-defaults`: elaboration tells specializations
      apart by the overrides as written, so `box #(t)` and `box #(t, 1)` (1
      the default) have their body checked twice. No wrong result, only
      repeated work.
- [x] `bugfix/scoped-parameter-of-specialization`: `pkg::C#(4)::P`, `T::N` for
      a `typedef C#(7) T;`, and a parameter inherited from a specialized base
      have the values of the specialization (LRM 8.25).
- [x] `bugfix/specialization-default-from-parameter`: a default that names an
      earlier parameter is worked out with its value, so for `class C #(int N =
      4, int M = N*2)` `C#(8)` is `C#(8, 16)`, and for `class pair #(type K,
      type V = box #(K))` `pair #(int)` is `pair #(int, box #(int))` (LRM
      6.20.1, 8.25).
- [ ] `bugfix/recursive-specialization`: `class R #(type T); R #(R #(T))
      next; endclass` and `class S #(type T = S)` are accepted; slang reports
      a potentially infinitely recursive specialization. Read LRM 8.25 for
      whether that is a rule before taking it.
- [ ] `bugfix/interface-specialization-identity`: different specializations
      of one parameterized interface class are not told apart (LRM 8.26.6.3:
      each is its own interface class type, so there is no diamond and their
      method and parameter names conflict; 8.25). Two cases are accepted that
      slang reports: reached through two bases whose parameter is written the
      same (`interface class X #(type T) extends IB#(T)`, `class C implements
      X#(bit), X#(byte)`), so the spec text matches; and `interface class Bad
      extends IntfExt1, IntfExt2` where those extend `IntfBase#(bit)` and
      `IntfBase#(logic)`, the LRM's own example, as `collectMethods` reports a
      method of one owner only when its signature names a parameter, and
      `typeConflicts` compares declaration nodes, which are the same. Already
      so before `bugfix/extends-through-typedef-cycle`.
- [ ] `bugfix/extends-own-nested-through-typedef`: `typedef A::B T; class A
      extends T;` with `B` nested in `A` is accepted; slang reports that `T`
      depends on its own definition. Find the rule (LRM 6.18, 8.13, 8.23)
      before reporting it.
- [ ] `bugfix/long-base-chains`: checks that walk a chain of base classes
      follow at most `baseChainLimit` (64) classes (`unimplemented`,
      `implementsAll`, the clockvar and constraint walks, `derivesFrom`,
      `properties` and others), and a class with 64 bases or more counts as
      having an open base (`hasOpenBase`), so a legal chain that long is only
      partly checked and a missing name in it is not reported. Lookup
      through the chain has no limit since
      `bugfix/extends-through-typedef-cycle`; lifting the limit needs every
      such walk to follow the whole chain first.
- [ ] `bugfix/extends-qualified-non-class`: a package- or class-qualified
      `extends` that names something other than a class (`class B; typedef
      int T; endclass class E extends B::T;`) is not reported, nor is an
      unqualified base name that nothing declares (`class d extends
      not_here;`); LRM 8.13 asks for a class. slang reports the first.
- [x] `bugfix/type-default-line-break`: a type parameter's default written on
      the line after its `=` (`localparam type T =` then `logic [7:0];`) is
      accepted (LRM A.2.1.1 type_assignment, 5.3). A line that starts with a
      built-in type ends an unfinished `=` only when it names what it
      declares, so `localparam type T =` then `int x;` still keeps `x`.
- [x] `bugfix/escaped-identifier-lookup`: an escaped identifier is the simple
      identifier of the same characters (LRM 5.6.1) on every lookup and name
      comparison, not only in a scope's own declarations: inherited class
      members, an enum type shared by two variables, imports and package
      scopes, named port and parameter connections, defparams, struct members
      and patterns, named arguments, end labels, non-ANSI port declarations,
      out-of-block methods, hierarchical names and bind targets, modports,
      interface class and pure virtual methods, sequence formals, the std
      classes, and the lint rules that key on names. Scope and Compilation maps
      are keyed by a canonical name type, so a raw key does not compile. An
      enum member's `name()` has no backslash. Names are still shown as
      written.
- [ ] `bugfix/escaped-builtin-names`: a built-in name written escaped is not
      the built-in one (LRM 5.6.1 makes `\size ` the identifier size): the
      methods of arrays, queues, strings and enums (`q.\size ()`, `s.\len ()`),
      the methods of the std classes and covergroups (`process::\self ()`,
      `cg::\get_coverage ()`), `randomize`, `rand_mode` and their checks (a
      redefined `\rand_mode ` or `\pre_randomize ` is not reported) and
      `option`/`type_option` in a covergroup. slang accepts each.
- [ ] `bugfix/escaped-macro-names`: a text macro named escaped is not the
      macro of the plain name (`` `define \FOO 1`` then `` `FOO``), and a use
      written `` `\BAR `` is not read as a macro use at all, though LRM 22.5.1
      allows an escaped_identifier as the macro name and shows `` `\M@CRO3 ( 1 )``.
      slang accepts both.
- [ ] `bugfix/hierarchical-name-through-other-top`: a select through another
      top-level module, written in module `other`, is not checked at all:
      `top.nosuch[0].x`, `top.g[0].x` when `top` holds only `sub \g[0] ();`,
      and `top.\g[0] .x` when it holds the array `sub g[1:0] ();` are all
      accepted; slang reports each as unresolved (LRM 23.6, 23.8). Already so
      on devel.
- [ ] `bugfix/generate-select-unresolved`: a name through a generate loop
      that reaches no iteration or no member is not reported: `g[2].y` when
      the loop makes only `g[0]` and `g[1]`, and `g[0].nosuch` (LRM 23.6,
      27.4). slang reports both. Already so on devel.
- [ ] `bugfix/implicit-name-before-declaration`: an implicit `.name` port
      connection whose name is declared only later in the module
      (`sub u (.c);` then `logic c;`) is not reported, though LRM 23.3.2.3
      makes it an error unless the name is declared or imported before the
      connection. slang reports it. Already so on devel.
- [ ] `bugfix/genblk-leading-zeros`: an unnamed generate block next to an
      explicit declaration of `genblk<n>` (`logic genblk1;` then
      `if (1) begin ... end`) is reported as a duplicate declaration; LRM 27.6
      names the block `genblk01` instead (leading zeros until it does not
      conflict). slang accepts it and resolves `genblk01.q`. Already so on
      devel.
- [ ] `bugfix/bits-of-non-bit-stream`: `$bits` of a `chandle` or `event`
      (`chandle y; ... $bits(y)`) is not reported; LRM 20.6.2 refers to 6.24.3
      for the legal types, which are the bit-stream types, and these are not.
      slang reports it. Already so on devel.
- [ ] `bugfix/self-referential-type-parameter-flaky`:
      `lrm/ch6/6.18-type-parameter-struct-holds-itself-in-a-nested-struct.sv`
      reports the LRM 6.7.1 net type error in most runs only (2 of 60 runs of
      `svparse lint` on devel leave it out).
- [ ] `bugfix/open-dimension-before-list`: an unclosed `[` before a
      declaration of more than one name (`logic [` then `logic a, b;`) takes
      that declaration with it: the line is closed only when its `;` comes
      before any `,` (`endsInSemi`). One name is kept.
- [x] `bugfix/clocking-name-resolution`: `cb.x` is a clockvar only when `cb`
      looked up from where it is written is a clocking block (LRM 14.7, 23.9),
      not when it is spelled like one in the design element. These hide the
      block: a variable, argument, class property (inherited too) or generate
      block item of that name; a checker item, in the unit that declares it
      and after its declaration (LRM 6.5); an array method's iterator, named
      or the default `item`, in its `with` clause (LRM 7.12), and `item` in a
      bin's `with` clause (LRM 19.5.1.1); a class property in the constraints
      of `randomize() with` (LRM 18.7), where `local::cb` still names the
      block (LRM 18.7.1); the value of a production in the rules that
      generate it (LRM 18.17.7). The connections of a bind are looked up in
      its target (LRM 23.11). A walk of its own reaches every expression of
      the file, and a test holds that it reaches every member select of the
      suites. Where a name now hides a clocking block, a bad member of it is
      left to the type checks, which do not cover every case yet
      (`bugfix/hidden-name-member-access`). A struct member named
      `rand_mode` or `constraint_mode` may be assigned (LRM 18.8, 18.9, 7.2).
- [ ] `bugfix/inline-constraint-class-names`: the names in the constraints of
      `randomize() with` are bound in the scope of the call with the class's
      names only ignored, not looked up in the object's class first (LRM
      18.7). `c.randomize() with { s.x == 1; }`, `s` a struct property, is
      rejected as an undeclared upward name (LRM 23.8), and `cb.nosuch` with
      `cb` a struct property is not reported. slang reports only the second.
      Already so on devel. Until this is done a call in an unrestricted
      block, `h.randomize() with { x < o.v(1); }` or `randomize() with {
      ... }` in a class, is not reported as a call of a value (LRM 13.5,
      `sema.ObjectInlineConstraints`): bound in the scope of the call, a
      value there such as an instance `o` or a module's `int f` would hide
      the class's function and turn a legal call into a false report, as
      `bugfix/call-of-a-value` did before it was suppressed. So a call of the
      class's own value there, `int f; ... randomize() with { x < f(1); }`,
      is not reported yet; slang reports it.
- [ ] `bugfix/restricted-constraint-randomize-args`: in a restricted block,
      `obj.randomize(y) with (x) { y < 3; }`, the names given to `randomize`
      are still resolved into the class though only `x` is listed (LRM 18.7),
      so the undeclared `y` is not reported. slang reports it. Already so on
      devel.
- [ ] `bugfix/inline-constraint-this`: `this.y` in the constraints of
      `obj.randomize() with` written in a module is rejected as `this` outside
      a class method (LRM 8.11), though LRM 18.7 binds names qualified by
      `this` to the class of `obj`. slang accepts it. Already so on devel.
- [ ] `bugfix/scope-randomize-identifier-list`: the identifier list of
      `randomize(x) with (a) { ... }`, a scope randomize, is accepted, though
      footnote 43 of Syntax 18-10 (LRM 18.7) makes it illegal. slang reports
      it. Already so on devel.
- [ ] `bugfix/hidden-name-member-access`: a member select on a name that hides
      a clocking block is not typed, so a bad member is accepted where devel
      reported it (as a missing clockvar, the wrong reason). The names: an
      array method's iterator, named or `item` (`q.find(x) with (x.nope)`
      on an `int` queue is accepted even with no clocking block, LRM 7.12); a
      bin's `item` (LRM 19.5.1.1, reported as an undeclared upward name with
      no clocking block); an `int` class property in inline or out-of-block
      constraints (LRM 18.7, 18.5.1); a covergroup's constructor port or
      `with function sample` port (LRM 19.3, 19.8.1); the index variable of a
      `foreach` in a class constraint (LRM 18.5.7.1), where, with no clocking
      block, the name walker reports `cb.x` as an undeclared upward name
      when the class is declared in a module. slang reports each as an
      invalid member access.
- [ ] `bugfix/restricted-listed-name-outside-class`: in `c.randomize() with
      (zz) { zz.nope == 0; }` where the class declares no `zz`, `zz` hides a
      clocking block `zz`, so nothing is reported; with no clocking block it
      is an undeclared upward name. slang resolves `zz` in the calling scope
      and reports `nope` missing from the clocking block. Read LRM 18.7 for
      whether a listed name the class lacks is an error.
- [ ] `bugfix/randsequence-production-names`: the name walker treats every
      production name as declared throughout the randsequence, though LRM
      18.17.7 declares a variable only for a production that returns a value,
      and only within a rule that generates it. A void production's name, or
      one used in a rule that does not generate it, is not reported as
      undeclared. The clockvar check follows the LRM. Already so on devel.
- [ ] `bugfix/bind-connection-scope`: the name walker binds the connections of
      a bind in the scope of the bind, not the target (LRM 23.11), so
      `bind tgt chk c1 (.x(cb.a));` in a module with `logic cb`, `tgt`
      declaring clocking block `cb` with input `a`, is rejected as `logic has
      no member a`. slang accepts it. Already so on devel; the clockvar check
      already uses the target.
- [ ] `bugfix/clocking-block-assertion-items`: a property, sequence or let
      declared in a clocking block (LRM 14.3, A.6.11 assertion_item_declaration)
      is skipped by the parser, so `cb.sq` is reported as a missing clockvar and
      an assertion using it is not clocked by the block's event (LRM 16.14.7).
      slang accepts both. Baseline reason
      `svparse-clocking-block-property-not-found`.
- [ ] `bugfix/clockvar-through-interface`: a clockvar reached through an
      interface instance or port (`b.cb.nosuch`) or a virtual interface
      (`vif.cb.a = e` for an input or with a blocking assignment) is not
      checked (LRM 14.7, 14.16). slang reports both. Already so on devel.
- [ ] `bugfix/cycle-delay-default-clocking-scope`: a `##1` in a nested module
      or a generate block that declares its own default clocking is reported
      as having none (LRM 14.11, 14.12: a default clocking holds in its scope
      and the nested modules). slang accepts both. Already so on devel.
- [ ] `bugfix/rand-mode-assign-of-struct`: `s.rand_mode = 1` with `s` a
      struct that has no member `rand_mode` is reported twice, as a missing
      member and as an assignment to the method; slang reports only the
      missing member (LRM 7.2, 18.8). `c.rand_mode = 1` on a class handle is
      also reported twice, the second time as `class C has no member
      "rand_mode"`, which it has as a built-in method (LRM 18.8).
- [ ] `bugfix/checker-own-clocking`: a checker's own clocking block is never
      checked: `cb.nosuch` inside the checker that declares `clocking cb` is
      accepted, as the checker's scope is not modelled (LRM 14.7, 17.2).
      slang reports it. Already so on devel.
- [ ] `bugfix/clocking-drive-forms`: `force cb.o = 0;` and `cb.o[1] = 1'b0;`
      are not reported, though a clockvar is driven only by a nonblocking
      synchronous drive (LRM 14.16). slang reports both. Already so on devel.
- [ ] `bugfix/clocking-drive-delay`: `cb.o <= #4 r;` is accepted, though a
      synchronous drive takes no intra-assignment delay but a cycle delay
      (LRM 14.16). slang reports it. Already so on devel.
- [ ] `bugfix/clocking-drive-missing-signal`: a drive of a clockvar the block
      does not declare (`cb.e1 <= 1;`) is also reported as `clocking block
      "cb" cannot be assigned to` (LRM 10.4), beside the LRM 14.7 error.
      slang reports only the missing signal. Already so on devel.
- [ ] `bugfix/rand-mode-member-through-hierarchy`: a member named
      `rand_mode` reached through an interface instance or a hierarchical name
      (`i.rand_mode = 1`, `ifc i();` declaring `int rand_mode;`) is reported as
      an assignment to the method (LRM 18.8); slang accepts it. Already so on
      devel.
- [ ] `bugfix/randsequence-code-block-scope`: a variable declared in one code
      block of a randsequence production is in scope in the production's
      other code blocks (`main : first { int v; } second { r = v; };`); each
      code block is a scope of its own (LRM 18.17). slang reports it. Already
      so on devel.
- [ ] `bugfix/rand-mode-call-on-struct`: `s.rand_mode(1)` with `s` a struct
      is not reported; slang reports that `s_t` has no member `rand_mode`
      (LRM 7.2, 18.8). Already so on devel.
- [x] `bugfix/unpacked-array-limit`: an unpacked dimension may have 2^24
      elements (LRM 7.4.2), not 2^20, and its bounds any 32-bit integer
      (`int a [2147483645:2147483647]`); a vector stays at 2^20 bits (LRM
      6.9.1). `$bits` and bit-stream casts count past 2^20 bits. A dimension
      over the limit is reported for each instance, citing no clause (a limit
      of this tool), where it made the type invalid silently. Nested
      dimensions are not limited together, as before: what is built per
      element is. A constant aggregate of more than 2^20 values (counting
      through nested arrays and structs) is refused with a `constant-limit`
      before it is built, so `localparam logic [7:0] P [2**24] = '{default:
      0}` costs 9 MB, not gigabytes, and a 3-D `'{default: v}` localparam of
      2^28 elements no longer takes 22 s and 8 GB. A nested one between 2^20
      and 2^24 values, which devel evaluated (4096 structs of 4096 bytes in
      1.3 s and 635 MB), is now refused too; slang refuses a constant of over
      2^23 bits. An unpacked array, struct or union of more than 2^31-1 bytes
      is refused as slang refuses it (each element counts its bits, a string
      or handle one; a class handle does not count its class's properties,
      where slang does). One assignment pattern gives values to at most 2^24
      elements of unpacked arrays with the patterns nested in it, each counted
      per element of the outermost it stands for (a vector element counts
      once, whatever its bits, and a struct element as the elements of its
      unpacked array members, or once if it has none, so `s_t arr [2**24] =
      '{default: 0}` is accepted, in 523 MB); more is
      reported and not bound; a replication is not written out item by item,
      so one longer than its target is reported at no cost. `$bits` past
      2^31-1 is a limit (`bits-limit`), citing no clause, reported where the
      call is bound: in a constant expression, an assignment (a cast's width
      included), an expression statement (a task's argument included), a
      return value, an `if` condition and a port connection; and an
      override over a limit (an error, not a warning) is not also "has no
      value". A constant over the limit is refused, and so is every
      expression that needed its value, quietly, while their other operands
      are still evaluated: in `localparam int Q = P[x];` the non-constant `x`
      is still reported. `C#(4)::P` has the value and type of the
      specialization, not of the default, so a class constant over the limit
      is refused as a module one is. Every walk over the parts of a type (sizes, shapes,
      four-state, fingerprints, matching, lint's conversions) works out each
      struct or union once, so forty nested structs of two members each, which
      the raised limits let through, cost forty steps, not 2^40.
- [x] `perf/pattern-items-per-element`: a bound assignment pattern holds
      what is written in it: `BAssignPattern.Items` has a value given to many
      elements (`default:`, a type key, a replication, the stretches between
      index keys) once, and the new `Runs` say how the items repeat. `Runs`
      is nil for a struct target, whose `Items[i]` is member i, and for a
      plain list, which read as before; `Len` and `Elements` give every
      element. The value between
      index keys is bound once for all its stretches. `s_t arr [2**24]; arr =
      '{default: 0};` peaks at 10 MB, not 549 MB, and three 2^24-element
      patterns (a default, `'{8388608{a, b}}`, two index keys) at 10 MB, not
      1.6 GB. The 2^24 limit on the values of one pattern stays.
- [ ] `perf/pattern-limit-lift`: with compact runs, the 2^24 limit on the
      values one assignment pattern gives (with those nested in it) bounds
      neither memory nor binding for array patterns, so `int m [4096][4097] =
      '{default: 0};`, which slang accepts, could be allowed. What it still
      bounds: a dynamic array or queue pattern (`'{2**30{1}}`), whose
      constant would be built element by element (`constTooLarge` sees no
      size there), and the rebinding in the next item.
- [ ] `perf/struct-default-rebinding`: a struct pattern binds a member's
      value once per stretch of members of one type, so `'{default: 0}` for
      `t20` in `typedef struct { t19 a; int y; t19 b; } t20;` (and so on
      down) binds 2^20 nested patterns and peaks at 550 MB (520 MB on devel;
      slang takes 0.07 s). The limit on pattern values does not count struct
      members. A value bound once per member type would make it linear.
- [ ] `perf/real-design-test-memory`: under `-race`, as CI runs them,
      `TestSharingOnRealDesigns` and `TestIncrementalElaborationOnRealDesigns`
      (`internal/cli`) peak at 8.4 and 9.0 GB, and the compliance case
      `slang/hierarchy/generate-loops-too-many-iterations` takes 2 GB without
      it. Already so on devel (8.6, 9.2 and 2.1 GB).
- [ ] `bugfix/limit-reports-args-packed-structs`: a function or task
      argument whose unpacked dimension is over the limit is not reported at
      the argument, and a packed struct or union wider than 2^20 bits is
      silently invalid (slang allows 2^24-1 bits). Both should be reported as
      limits of this tool, citing no clause. Issue note
      `svparse-limit-unreported-args-packed-structs.md`.
- [ ] `bugfix/type-argument-width-limit`: a packed dimension over the 2^20
      bit limit in a type given as an argument (`$bits(logic [511:0]
      [2**24-1:0])`) is not reported, where the same type in a declaration is.
      slang reports it.
- [ ] `bugfix/inside-unbounded-constant`: `localparam bit Z = 3 inside
      {[1:$]};` has no value ("parameter has no value"): `$` as a bound of an
      `inside` range is not evaluated (LRM 11.4.13). slang accepts it. Already
      so on devel.
- [ ] `bugfix/package-typedef-limit-unreported`: a package constant over the
      constant limit, used only in a package typedef's dimension (`typedef
      logic [P[0]:0] t;` used as `pk::t w;`), is not reported. Already so on
      devel.
- [ ] `bugfix/bits-limit-in-other-expressions`: `$bits` past 2^31-1 is not
      reported in a case expression or item, a `while` or `for` condition, an
      index on the left-hand side of an assignment, an assertion, a
      right-hand side assignment pattern that is not typed by itself, a gate
      terminal (`and g(o, $bits(big), x[0]);`), a delay (`assign
      #($bits(big))`, `#($bits(big)) x = 1;`, `x <= #($bits(big)) 4;`), a
      `wait` condition, an event control (`@(x == $bits(big))`) or a `repeat`
      count: no check binds these and reports what binding found.
- [ ] `bugfix/bits-limit-in-dimension`: `$bits` past 2^31-1 in a
      declaration's dimension (`logic [$bits(big)-1:0] w;` with `logic
      [511:0] big [2**24];`) is not reported: the type is silently invalid.
- [ ] `bugfix/unrooted-body-checks`: the assignment checks (and so the size
      limit above) do not run on the bodies of `Design.Unrooted`: in `module u
      #(parameter int Q) (); string s = 5'b1; endmodule`, the missing cast is
      not reported. Already so on devel.
- [ ] `bugfix/array-size-of-a-top-port`: an array size of zero or less in a port
      of a top-level module (`module k (input int a [0]);`) is not reported (LRM
      7.4.2). slang reports it. Sizes in ports of other instances, variables,
      typedefs, formals and parameters are.
- [x] `bugfix/udp-overlapping-rows`: compare intersecting input levels, edges
      and current states, with `-` holding that state (LRM 29.3.4, 29.3.6).
      Level-sensitive entries can override edge-sensitive entries (LRM 29.9).
- [ ] `bugfix/udp-all-unknown-inputs`: a UDP row specifying x on every
      input must specify x as its output (LRM 29.3.4). Check the exact x
      inputs and how the rule applies to sequential hold rows.
- [x] `bugfix/macro-argument-substitution`: the tokens of a macro expansion
      keep where its text has white space and new lines, instead of taking it
      from where each token was written (LRM 22.5.1). So a macro use in an
      actual, or beside a `` `` ``, is expanded and then joined to what stands
      against it (`` `EXPAND(`PREFIX, n) `` gives `generic_and2`); a
      `` `define `` in macro text may be named by a formal, and ends at the new
      line of that text; and a formal after a `` `` `` in an escaped identifier
      is substituted. A formal after a backtick names the macro used
      (`` `define USE(x) `x ``), and a `` `""" `` string keeps its lines. In
      macro text and actuals a name written against a macro use joins it
      without a `` `` `` too. In the source itself it is joined and reported
      (`` foo`M ``): macro text "shall not be split across" an identifier, a
      keyword or a number (LRM 22.5.1), nor a time literal, which is a number
      with its unit (`` #10`U ``, LRM 5.8). Two are not reported there: a keyword
      (`` else`M ``), which is not joined either, and a number's base before
      its digits (`` 32'd`N ``, LRM 5.7.1), which is. A macro use after a
      paste with nothing on its left is expanded too. A macro use passed for a
      formal in an escaped identifier (`` \x_``NAME `` with `` `P ``) is
      expanded in it, up to the first white space; a string with
      white space in it is put in whole.
- [x] `bugfix/interface-connected-to-itself`: an interface instance connected to
      its own port (`interface bus(bus p); endinterface` with `bus s(s);`), by
      name, `.p`, `.*`, a modport or an array element, is one error at the
      connection instead of a stack overflow: by the name alone since it is not
      declared there yet (LRM 6.10, 23.3.2.3, 23.3.3.4), and in the forms the
      LRM does not name (`s(s.mp)`, `s(s.p)`, `s[2](s[0])`), which slang
      accepts, as a limit of this tool with no clause. Any interface port
      connection in a generate block, a modport's `s.mp` included, takes its
      first name from the first declaration or import before it going outward
      (LRM 6.10, 23.7, 23.9, 26.3), so a variable or an import hides an
      interface further out. `Scope.OwnBefore` orders by the items of the
      scope, so macros and includes make no difference. A specialization key
      holds a digest of each interface instance, so chains and graphs of them
      no longer take exponential time and memory.
- [ ] `bugfix/dotted-interface-connection-before-declaration`: `sub u(l.m);
      leaf l();`, a modport of an interface instance further down, is reported
      as no interface instance, though a dotted name with no declaration yet is
      a hierarchical name (LRM 23.7 d), 25.3); slang accepts it. `sub u(l);`
      there is rightly an error (LRM 6.10). It makes cycles such as `bus
      a(b.m); bus b(a.m);` possible, which `ownInstance` (`elab/interfaces.go`)
      does not look for: widen that check with it.
- [ ] `bugfix/port-connection-names-its-own-instance`: with `leaf l();` around
      the block, `if (1) begin : g d l(l.v); end` and `d l(.p(l.v))`, where `d`
      is a module with `input logic p`, report `l.v` as not resolved: the search
      starts at the instance being declared, which is not visible there yet (LRM
      23.7, "dotted name 2"); slang accepts both. Interface ports are right.
- [ ] `bugfix/nested-scope-visible-before-its-declaration`: by LRM 26.3 a) a
      name that "denotes a nested scope" is locally visible with no "prior to
      that point", as b) and c) have it, so in `leaf l(); if (1) begin : g sub
      u(l); if (1) begin : l wire z; end end` the block `l` may hide the
      interface. Unsettled: svparse and slang connect the outer `l`. Needs a
      reading before changing.
- [ ] `bugfix/implicit-net-order-in-macro`: `scopeImplicitNets` (`elab/ports.go`)
      compares positions, so with `` `define A assign w = 0; `` above the module
      and `` if (1) begin : g assign w = 1; end `A `` the net `w` of `g` is
      dropped for that of the module, implied below it (LRM 6.10); an include
      below is taken as before in the same way. No error comes of it, but
      `Node.ImplicitNets` is wrong.
- [ ] `bugfix/slice-of-interface-array-to-instance-array`: `hop s[2](l[0:1]);`
      with `leaf l[4]()` and a single interface port is reported as no interface
      instance (LRM 25.3), though a slice of the size of the instance array
      seems to be matched element by element (LRM 23.3.3.5); slang accepts it,
      and svparse the whole array, `hop s[2](m)` with `leaf m[2]()`.
- [ ] `bugfix/nested-module-connects-outer-interface`: `sub u(l);` in a module
      nested in the one that declares `leaf l()` is reported as no interface
      instance, though the outer names are visible there (LRM 23.4); slang
      accepts it.
- [ ] `bugfix/hierarchical-interface-connection`: an interface port connected to
      a hierarchical name is rejected, `bus s(b.r)` with `r` an interface
      instance in the module instance `b`, before or after `s`, and `bus s(A.l)`
      and `bus s($root.A.l)` from module `A` (LRM 25.3: such a reference "shall
      refer to an interface instance"); slang accepts all three, and `bus
      s(s.i)` with `i` an instance in `bus`. It makes cycles of several instances
      possible (`bus s(b.r); B b(s);`), which must then be reported like an
      instance connected to itself: `ownInstance` (`elab/interfaces.go`) relies
      on there being none.
- [ ] `bugfix/interface-parameter-through-two-ports`: a parameter read through
      two interface ports, `localparam int N = q.p.W` with `interface q` and
      `p` a port of the interface connected to it, is "not a constant" (LRM
      25.10); slang accepts it. `q.p.v` in an expression is right.
- [ ] `bugfix/parameter-of-failed-interface-port`: a parameter computed from a
      generic interface port whose connection is rejected (`localparam int L =
      p.L` with `bus s(nothere)`) is reported as not a constant as well.
- [ ] `bugfix/modport-of-generic-interface-port`: `assign q.v = 1` in a module
      with `interface q` connected to `b.mi`, a modport where `v` is an input,
      is accepted (LRM 25.5); slang reports it for that instance.
- [ ] `bugfix/pasted-number`: a number made with a paste is read as its parts
      if more than two tokens make it, or if a part alone is no number: with
      `` `define J(a, b) a``b ``, `` `J(1, .5) `` and `` `J(1., 5) `` are
      reported, and so are `` `J(8'h, 5) `` and `` 4'``v `` in macro text, by the
      lexer, which reads the part alone. slang and Verilator read the number (LRM
      22.5.1). An operator of three parts is read the same way: `<`, `-` and `>`
      pasted in a row give `< ->`, not `<->`, as in slang; Verilator reads `<->`.
- [ ] `bugfix/tick-in-macro-text`: a tick in macro text that neither a "(" nor a
      formal follows at once is reported where the macro is defined, used or not:
      `` int' x `` with a formal `x`, or a last `` x``' `` (LRM 22.5.1). slang and
      Verilator accept both. Test: `lrm/ch6/6.24.1-cast-to-macro-argument.sv`.
      They differ on `` 8'v `` and `` '`N ``, which svparse reports as slang does.
- [ ] `bugfix/size-before-assignment-pattern`: the lexer drops the size of
      `8'{1}`, so it is read as `'{1}` and not reported (LRM 10.9). Test:
      `lrm/ch10/10.9-size-before-assignment-pattern.sv`.
- [ ] `bugfix/macro-use-in-macro-string`: a macro use in a `` `"..`" `` string,
      written in the text or passed as an actual, is put in by name:
      `` `define S(a) `"a`" `` with `` `S(`P) `` gives `"P"`, though LRM 22.5.1
      has the string include "expansions of embedded macros". slang and
      Verilator expand it.
- [ ] `bugfix/line-in-macro-text`: `` `__LINE__ `` in macro text gives the line
      the text is written on, not the line of the use, the input line being read
      (LRM 22.13); slang and Verilator give the use's. It is what is left of the
      corpus case `macro-arg-implicit-concat-after-expansion`.
- [ ] `bugfix/pasted-keyword`: a keyword made with a paste, `` end``module ``,
      is read as an identifier (`mergeTokenPaste`); slang and Verilator read
      the keyword (LRM 22.5.1).
- [ ] `bugfix/print-for-variable-types`: `ast.StmtString` prints
      `for (A a = 0, B b = 0; ; )` without the `B`, so the text reads back as two
      variables of type `A` (LRM 12.7.1; found by `FuzzParseStmtNeverPanics`).
- [x] `bugfix/pasted-name-origin`: a name pasted from an actual written in the
      source (`` a``_n ``) has the actual's place and no macro origin, so that
      lint reports it at the argument. It is marked: `preprocessor.Token.Joined`
      and `ast.File.Joined` say that the source has another text there. sigils
      does not read the mark yet.
- [ ] `bugfix/macro-base-of-number`: a macro whose text is a base alone,
      `` `define BASE 'h ``, is reported by the lexer as a literal without
      digits, though the size, the base and the digits may each come from a macro
      (LRM 5.7.1). Test: `lrm/ch5/5.7.1-macro-base.sv`.
- [ ] `bugfix/ifdef-condition-starts-on-next-line`: an `` `ifdef `` with nothing
      after it on its line takes its condition from the next one, unreported,
      while a condition that goes on on the next line is reported (LRM 22.2,
      22.6). Test: `lrm/ch22/22.6-ifdef-name-on-next-line.sv`.
- [ ] `bugfix/macro-name-from-a-use`: a macro name completed by a macro use,
      `` `m_``a `` with `` `P `` passed for `a`, is not expanded and named, nor
      is `` `x `` with `` `P `` passed for `x` (reported; slang uses the macro
      `P` names, Verilator does not); and
      `` `define `N 5 `` with `` `define N name `` is reported, where slang and
      Verilator define `name`. Read LRM 22.5.1 on the second first: it gives
      the name as an identifier.
- [ ] `bugfix/operator-split-at-use`: an operator split at a macro use in the
      source is not reported: with `&` as the text of `A`, `` &`A `` gives two
      `&`, not `&&`. Macro text "shall not be split across" operators either
      (LRM 22.5.1), but `` a-`NEG `` with `-1` as its text is no split operator,
      so say first which are to be reported.
- [ ] `bugfix/ifdef-condition-from-a-use`: a macro use passed for the formal that
      is an `` `ifdef `` condition in macro text is reported as no condition,
      though "Macro expansion shall occur within a compiler directive" (LRM
      22.2). slang expands it.
- [ ] `bugfix/protect-data-block-outside-envelope`: a `` `pragma protect
      data_block `` outside a begin_protected block is an error (LRM 34.5.15),
      not reported.
- [ ] `feature/elaboration-total-budget`: each constant evaluation, the number
      of instances, generate loops and macro expansion have limits, but one
      elaboration has none in total, so a design of many instances that each
      run a long constant function can take minutes or hours. Give
      `elab.Options` a total step budget, well above any real design, with one
      diagnostic that says what was running and how to raise it; when it is
      spent, stop cleanly, mark the design incomplete and give no partial value
      as correct (note `elaboration-has-no-total-work-budget.md`).
      Memory has no total either: the strings of a design's parameters are
      bounded, but not those that specializations of classes hold, so
      `C#({S, $sformatf("%0d", i)}) h;` in a loop generate of 2000 takes 5 GB
      with an `S` of 1.8 MB.
- [ ] `bugfix/undeclared-call-outside-elaborated-tree`: a call of a function or
      task that nothing declares is reported by elaboration only, as it may be
      an upward call (LRM 23.8, 23.8.1, 26.3), so in a module that is never
      instantiated (`--top top` and `initial n = nosuch(1);` in `spare`), in a
      file the name check binds after elaboration, or past an elaboration limit
      it is not reported at all. A decision: accept it, report it from the name
      check when its module has no instance, or have sigils check names first
      (note `undeclared-call-outside-elaborated-tree-not-reported.md`).

## Decisions to make

- Reject hierarchical names in `$bits` and `$size`, as slang does? The LRM
  forbids them only in `type()` (6.23).
- Report unused parameters declared at `$unit` scope, as slang does?
- Add a `shift-count-overflow` rule?
- Report a struct assignment pattern that keys one member twice
  (`'{f: 1, f: 0}`), as slang does? LRM 10.9.2 makes the same index twice an
  error for an array pattern and lets the last of a repeated type key win,
  but says nothing of a repeated member key.
- Is a class property named `\new ` a redefinition of the constructor? LRM
  5.6.1 makes an escaped keyword a user-defined identifier, but does not say
  whether the constructor's name `new` is an identifier of the class scope.
  svparse and slang both report it as a redefinition.
- Are the `latch-inferred` sites only svparse reports right? There are 31 in
  cvw and 11 in rsd that nobody has checked (`scripts/cmp.py`).

Decided:

- The condition of an `` `ifdef `` does not go on on the next line, in source or
  in macro text: "Unless specified below as supporting multiple lines, compiler
  directives shall be all on one line" (LRM 22.2), and 22.6 does not specify it.
  slang and Verilator accept it.
- `` \x.NAME.y `` in macro text, with no `` `` ``, is one identifier (LRM 5.6.1),
  so a formal in it is not substituted, as in slang; Verilator substitutes it.
- A macro use written in an escaped identifier of macro text is expanded after a
  `` `` ``, as in slang, and is only characters of the name before the first one.
- White space that an empty formal leaves at the end of an actual is dropped, as
  it is when written there: `` `O(p q) `` with `xa` and nothing passes `xa`.
  Verilator agrees; slang keeps the space, but only if a formal leaves it.
- `` \NAME `` with an actual that is not one name, `a.b`, stays as written: the
  LRM does not say what it gives, and the tools differ (slang `a.b`, Verilator
  `` \a.b ``).

## Performance

- [ ] `perf`: close the gap to slang on large designs
      (`docs/speed-memory-comparison.md`; cva6 `check` 0.12 s against 0.07 s).
- [x] `perf/quadratic-checks`: non-ANSI port merging, the search for the "("
      of a ")" before an "assert", forward typedef checks, wildcard import
      checks and the typedef that owns an enum use indexes made once, not a
      scan per use: each was the square of a port list, file or scope.
- [ ] `perf/quadratic-checks-2`: the rest of the review's list, not yet done:
      loop write tracking (`sema/driverparts.go`, a 1024-entry reset loop) and
      `extentKey` formatting a string per write, `calledWrites`
      (`sema/subwrites.go`), the linear child scans of `elab/interfaces.go`
      and its neighbours (a 32,000-wide interface array), and one goroutine
      pool start per instance with an upward name (`elab/assigncheck.go`).
- [ ] `perf/drivers-of-many-specializations`: the drivers that rest on parameters
      are worked out again in each elaboration, one instance after the other
      (`Drivers.Conflicts`). 2000 instances with values of their own and six such
      variables each take 57 ms more, from scratch or after an edit. What was found
      for the same values of an unchanged module could be kept, or the instances
      judged in parallel. No design of the benchmark set shows it.
- [x] `bugfix/call-argument-reparse`: a call argument read again as a property,
      sequence or event expression (LRM 16.8.1) no longer reads every argument
      nested in it again: what each nested argument gave is kept for the
      enclosing one, so the cost is linear in the depth. Sixteen levels of
      `f((` around `a negedge` took 19 s and 26 GB, now 70 us; twenty levels
      of `f(... |-> 1)` took 540 ms, now 44 us. Past the expression depth
      limit (512) a nested argument met again keeps its first reading.
- [x] `bugfix/macro-expansion-budget`: a macro expansion is sized and charged
      to the step budget before it is built, so one over the budget is
      reported without building it, and one within it is allocated once.
      Token pastes resolve in one pass. A formal used 5000 times with a
      5000-token actual took 1.6 s and 14.9 GB, now 1 ms and 5 MB; a chain of
      8000 pastes 0.7 s and 5.4 GB, now 1 ms and 7 MB. An expanded token
      costs one step, to build it, not to read it; the tokens a relexed paste
      makes beyond the one it replaces are charged as they are made. An
      actual is charged at each level that copies it, about (d+1)*N steps for
      an N-token actual passed through d levels, and an actual an outer
      expansion builds is charged even if it is never used, where the old
      count charged neither; a single level costs what it did. The budget error is at the use
      written in the source, and cites no clause (a limit of this tool).
- [ ] `bugfix/macro-text-budget`: the step budget counts tokens, not their
      text, so a pasted or stringized token can double in length at each
      level of nested macro: 22 levels of ``` `P(x``x) ``` make one 8 MB
      identifier from 580 bytes, 30 levels would make 2 GB
      (`mergeTokenPaste`, `mergeStringize`). Charge text length too. A paste
      chain that is not an identifier (``` 1``1``1 ```...) also still makes
      a new string per paste, so is quadratic in its text: 40,000 pastes take
      1.36 s and 9.3 GB. `mergeTokenPaste` is one pass over the tokens, but
      linear in text only for identifier chains, the only ones
      `TestPasteChainLinear` covers.
- [ ] `perf/macro-formal-lookup`: each identifier of a macro body is looked
      up among the formals by a linear scan, uncharged, and `actualFor` runs
      twice per use (`expansionSize`, then `argFor`): 6000 formals, a
      6000-token body and 50 uses take 1.13 s. Keep a name to index map on
      `macroDef`.
- [ ] `bugfix/include-budget`: an `` `include `` is lexed again at each use without
      a `LexCache`, and a `` `define `` body it holds is skipped uncharged
      (`collectLogicalLine`), so a macro whose body is an `` `include `` costs the
      included file's size per one-step use: 400 uses of a 200 KB header with
      one `` `define `` allocate 7.2 GB in 1 s. Charge an included file's tokens
      when it is pushed.
- [ ] `bugfix/deep-expression-walk`: a long flat expression crashes with a
      Go stack overflow, which cannot be recovered: `ast.Walk` recurses once
      per operator of a left-deep chain, from `parser.Parse` (`fillExprs`), so
      `wire w = 1'b0 | a | a ...` with 400,000 terms (1.6 MB, legal) kills
      `svparse check` (slang 12 crashes on it too). Walk such chains with an
      explicit stack, or bound the depth and report it.
- [ ] `bugfix/budget-recovery`: when the step budget runs out, preprocessing
      stops and the rest of the file is dropped, so the parser reports the
      open design element as unclosed. Passing the rest of the root file
      through unexpanded would keep its declarations; a decision.
- [x] `bugfix/unterminated-macro-recovery`: a macro use whose argument list is
      never closed is reported and passed through as written, and preprocessing
      reads on from its `(`, so ``` `INFO("x", 1 ``` no longer drops the rest
      of the file. A `` `define `` whose formal list is never closed is
      reported, defines nothing, and ends with its logical line (LRM 22.2,
      22.5.1). A list that closes, on any line, is read as before. Once one
      list in a source is found unclosed, which positions of it no list
      closes from is worked out in one pass, so n unclosed uses cost O(n).
- [ ] `chore/define-formal-list-lines`: a formal list closed on a later line
      without a backslash (`` `define F(a,`` then `` b) a+b``) is accepted,
      as slang does and opentitan writes (`cip_base_vseq__tl_errors.svh`),
      while one continued with a backslash-newline is reported as a
      malformed parameter, as slang does too. LRM 22.2 puts a directive on
      one line unless its clause says otherwise, and 22.5.1 speaks of a
      backslash-newline only for the macro text, so neither form is plainly
      settled; a decision.
      DECIDED 2026-12-19: keep accepting a formal list closed on a later line,
      and keep reporting the backslash-continued form. Tools: the multi-line
      list is accepted by slang and Verilator 5.052 and rejected by Yosys
      0.70; the backslash form is rejected by slang, accepted by Yosys and
      read differently by Verilator. What remains: continue onto a later line
      only while the tokens still form `formal_argument {, formal_argument}`,
      and otherwise treat the list as unclosed and end it at its logical line,
      so that a stray `)` far below cannot swallow the code between (`` `define
      F(a, b`` then modules `m` and `n` holding a stray `)` leaves only the
      last module) and default text does not span lines (slang rejects that).
      Optionally, later, an off-by-default lint citing LRM 22.2.
- [ ] `bugfix/define-text-spanning-tokens`: a define's macro text ends at the
      first token on a later line than the one it started on, so text after
      a block comment spanning lines, or after a triple-quoted string spanning
      lines, is cut off and read as source (`` `define X(a) a /* c`` newline
      `` d */ + 1``), though LRM 22.5.1 says neither newline ends the text
      (`collectLogicalLine`). slang reads both.
- [ ] `bugfix/matches-guard-reparse`: a `matches` with an `&&&` guard and no
      `?` after it is read, then dropped and read on from its operand, so
      nested ones cost twice as much a level: `(a matches 1 &&& ` nested 16
      deep around `b` takes 50 ms, and in an `if` condition 101 ms
      (`tryMatchesCond`, `parseGuardFrom`). Legal forms, with a `?`, are linear.
- [ ] `perf/nested-scan-per-level`: a few scans run once per nesting level to
      the end of the group, so are quadratic in the depth, though small: an
      argument's look for an edge keyword (`argHasEdge`), and the look past
      `with (...)` for a `{` (`parseWithClause`): 400 nested `with (` take
      2.8 ms.
- [x] `perf/pattern-fill`: a pattern item given to many elements
      (`'{default: v}`, a replication) is bound, and for a constant evaluated,
      once and shared (LRM 10.9.1). `logic [7:0] mem [0:1048575] = '{default: '0};`
      peaks at 39 MB, not 270 MB.
- [x] `perf/constant-array-fill`: an array constant whose elements repeat
      (`'{default: v}`, a replication, the stretches between index keys, a
      variable's default) is compact: `Const.Elems` holds each repeated
      stretch once and the new `Runs()` says how often (as `BAssignPattern`
      does), with `Len`, `Elem` and `Elements` to read the elements. It is
      evaluated, converted, indexed, compared and hashed run by run, its runs
      kept in a normal form (`'{8{1,2}}` and `'{4{1,2,1,2}}` have one shape,
      show alike and compare in one step; the hash does not depend on the
      shape at all). A constant function writes a compact array out on its
      first store, or, past 2^20 elements, splits the run it writes; in a
      variable whose fixed-size type has more than 2^20 values (dynamic
      arrays and queues are bounded per value, as before), what it writes out or
      copies counts against 2^20 for the whole evaluation, and a run is split
      once that is spent, so `t[i][i] = i` over two `[4096][4096]` tables
      peaks under 200 MB. `maxConstElems` is now
      2^24 values (LRM 7.4.2), so `int P [2**21]` and a `[1024][2048]` byte
      table evaluate, each in under 10 MB; what builds values one by one (a
      slice, a concatenation, an array method, a bit-stream cast, `new[n]`,
      a queue method on a compact queue) stays at 2^20 (`maxConstDense`).
      A 1M-element `localparam` with `'{default: v}` peaks at 65 MB, not
      470 MB: what is left is its text in the instance's signature (below).
- [ ] `perf/instance-signature-values`: an instance's signature
      (`elab.signature`) holds the text of each parameter value, so a
      1M-element `localparam` still costs about 60 MB there (its value costs
      a few KB). A value of more than 2^20 values is shown by its runs, and
      so is each array inside it, but one at or under that is listed element
      by element, as
      `Const.String` always did; keying the signature on the values
      themselves would remove the cost. The normal form of runs is not
      canonical for every shape (a run hidden in a literal stretch is not
      found), so two such shapes of one large value still get two
      signatures; keying on `Hash` and `Identical` would share them.
- [ ] `perf/large-table-element-writes`: a constant function writing element
      by element into a table of more than 2^20 elements (`int t [2**21]`,
      `t[i] = i` in a loop) splits a run at each store, and each store copies
      all the table's items, so n stores cost O(n^2): 2000 stores take
      0.22 s, 4000 take 0.73 s, and 8000 reach the 10M-step budget in 1.75 s.
      Not a regression (devel refused the type), but a table written element
      by element past 2^20 should cost in proportion to the stores, for
      example by writing out in place a stretch of items the call owns.
      A table held in a class property or static reaches the 2^20 budget much
      sooner, since a store into an object disowns what it stores and the
      next store copies the row again: `a.t[i][i] = i` over a `[4096][4096]`
      property is refused after 129 stores (128 run in 131 MB, 130 are
      refused; the 4096 of the full loop are refused at 148 MB), where a
      local variable takes all 4096 in 203 MB.
- [ ] `perf/pattern-default-call-once`: a pattern item holding a call
      (`'{default: f(1)}`, `'{default: $sformatf("%0d", i)}`) is evaluated
      once per element, as on devel, since a call may have an effect. LRM
      10.9.1 leaves undefined how often such an item is evaluated, so a call
      known to have no effect (a constant system function, LRM 11.2.1, or a
      function that writes nothing outside itself) could be evaluated once.
      A `[4096][4096]` string table filled row by row with
      `'{default: $sformatf(...)}` reaches the 10M-step budget in 4 s (devel
      refused the type). Which calls count as having no effect is to decide.
- [ ] `bugfix/stream-cast-constant`: a streaming concatenation cast in a
      constant (`localparam wt S = wt'({>>{F}});`, F an unpacked array
      parameter) is reported as not constant (LRM 11.2.1) even for 4
      elements; slang accepts it. Already so on devel.
- [ ] `bugfix/inside-unpacked-array-constant`: `localparam bit I = 8'h3 inside
      {F};` with F an unpacked array parameter leaves I with no value
      ("parameter has no value"), even for 8 elements (LRM 11.4.13 lets an
      unpacked array stand for its elements in the set). Already so on devel.
- [ ] `perf/const-limit-counts-elements`: the 2^24 limit on a constant
      (`maxConstElems`) counts leaf values through structs and nested
      dimensions, so `localparam s_t S [2**24] = '{default: '{1, 2}};` and
      `int P [2][2**24]` are refused, though LRM 7.4.2 words its 2^24 in
      elements of a dimension. Not a regression (devel refused at 2^20).
      Counting top-level elements instead would need a bound on the time of
      what walks every leaf (comparison, hashing, `foreach`, printing) of a
      value that may then hold far more than 2^24 leaves.
- [ ] `bugfix/pattern-default-nested-pattern`: `'{default: '{default: 8'd7}}`
      for `logic [7:0] P [4][8]` gives each element 7. LRM 10.9.1 applies a
      default to a subarray only when it is a simple bit vector, matches the
      self-determined type of the value or is not an array, and an assignment
      pattern has no self-determined type, so the default descends to the
      `logic [7:0]` elements, each `'{default: 8'd7}` as a packed pattern
      (8'hff); slang reads it so. A reading of the LRM to decide. Already so
      on devel.
- [x] `perf/claim-contention`: a subroutine's return and formal argument types
      are kept once worked out at the top of a request and read without a
      claim, and a claim that staged nothing publishes without the write lock.
      A type is kept only from an ask that reported and recorded nothing, and
      a quiet ask's apart, so what is reported never depends on what was asked
      first. A repeated `Query` of a call costs 0.47 us, not 1.03 us, and no
      longer gets slower with several goroutines.
- [ ] `perf/query-allocation`: eight goroutines querying one call still do no
      better than one: what is left is allocation (632 B and 10 allocations
      per `Query`) and the read lock's shared counter.
- [x] `perf/token-stream-allocation`: token and comment texts are slices of the
      source, not one string each; the lexer's token slice doubles when it
      outgrows its first guess; a file with no backtick token is passed
      through without a second copy of its tokens. Allocations per parse fall
      by half.
- [ ] `perf/lexer-byte-index`: the lexer still copies the source into a
      `[]rune` (4 bytes per byte, about 7% of what parsing cva6 allocates);
      index the bytes and decode only a non-ASCII rune.
- [ ] `perf/lex-into-preprocessor`: the lexer's 40-byte tokens are copied into
      88-byte `preprocessor.Token`s, so the lexer's slice is thrown away at
      once (about 10% on cva6). Lexing straight into the preprocessor's slice
      needs a new lexer entry point, an API decision.
- [ ] `perf/macro-body-copy`: a carried macro body is a subslice of its
      defining file's whole token array (`preprocessor/macro.go`,
      `collectLogicalLine`), so a `Macros` map kept across files keeps every
      defining file's tokens alive: one `define` in a 2 MB file holds 39 MB
      (37 MB with token texts sliced from the source). Copy the body tokens
      when they are stored. Older than the source-sharing change and separate
      from it (note `macro-body-retains-defining-file-token-array.md`).
