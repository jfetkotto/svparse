# svparse

An error-tolerant SystemVerilog front end for Go, built for language-server
style tooling: it never panics or stops on malformed or mid-edit source.
It parses the whole language (IEEE 1800-2023), resolves names and types,
elaborates a design and lints it, as a library (`github.com/jfetkotto/svparse/v2`)
or a command-line tool. The [sigils](https://github.com/jfetkotto/sigils)
language server is built on it.

## Capabilities

From source text svparse produces:

- a **syntax tree** of the whole language (`ast`, `parser`): declarations,
  expressions, statements, `always`/`initial`/`assign`, generate constructs,
  gate and UDP primitives, assertions and sequences, constraints, covergroups,
  clocking blocks, `bind`, `defparam` and configurations. Declaration
  boundaries and error recovery are the same as in earlier versions, so a
  malformed construct is reported and the next one still parses. Errors inside
  function and task bodies, procedural blocks and expressions are reported too;
- a **semantic model** (`sema`): types and their LRM 6.22 relations, scopes and
  name lookup (imports, packages, classes, hierarchy), typed expressions with
  width and sign propagation, constant evaluation (parameters, system
  functions, constant functions), statement checks (assignable targets,
  break/continue/return, timing in functions, driver conflicts) and a check for
  names that are not declared;
- an **elaborated design** (`elab`): the instance hierarchy with resolved
  parameters, generate unrolling, port bindings, interfaces, `bind`,
  hierarchical names and implicit nets;
- **lint diagnostics** (`lint`): 19 rules with per-rule severity, ignore globs
  and `// svparse: disable=rule` comments, all reported as `diag.Diagnostic`.

| Package        | Role                                                             |
|----------------|-------------------------------------------------------------------|
| `token`        | Token vocabulary (`Token{Kind, Text, Line, Character}`)          |
| `lexer`        | Scans source into a token stream                                 |
| `preprocessor` | Macro expansion, conditional compilation, `` `include`` resolution, with source maps back to real positions |
| `parser`, `ast`| The syntax tree, with `Walk`, `Inspect`, `Dump` and expression/statement printers |
| `svint`        | Arbitrary-width four-state integers with the LRM 11 operators    |
| `sema`         | Types, scopes, binding, constant evaluation, statement and name checks |
| `elab`         | Instance hierarchy, parameters, generate, ports                  |
| `lint`         | Rule framework, configuration, suppression                       |
| `diag`         | The diagnostic type every stage reports                          |

## Command line

```sh
go install github.com/jfetkotto/svparse/v2/cmd/svparse@latest

svparse check    [flags] files...   syntax, semantic checks and elaboration
svparse lint     [flags] files...   check, plus lint rules
svparse elab     [flags] files...   print the elaborated instance hierarchy
svparse dump-ast [flags] files...   print the syntax tree
svparse init     [flags] [dir]      write a default .svparse.yaml
```

| Flag | Meaning |
|---|---|
| `-I dir` | add an include directory (repeatable) |
| `-D name[=value]` | define a macro (repeatable) |
| `--top module` | elaborate this module as a root (repeatable); by default every module nothing instantiates |
| `-f listfile` | read a file list: sources, nested `-f` lists, `+incdir+` and `+define+`; paths are relative to the list |
| `--config file` | lint configuration (default: `.svparse.yaml` if present) |
| `--format text\|json` | output format |
| `--werror` | warnings fail the run |
| `--mfcu` | make the files one compilation unit: one `$unit` scope, and macros carry from file to file |
| `--default-nettype wire\|none` | the default net type |
| `--keep-unresolved` | keep an instance of an undefined module as a black box (`elab` prints it as `(name, unresolved)`); the error is still reported |
| `--list-rules` | (`lint`) print the available rules and exit |

The exit status is 0 without errors, 1 with errors, 2 for a usage or file
problem. Files are read and parsed in parallel (one at a time, in order, with
`--mfcu`).

```sh
svparse lint --top soc_top -f filelists/soc.f
```

### Lint

`svparse lint --list-rules` prints every rule. The default levels are:

| Rule | Level | Finds |
|---|---|---|
| `blocking-in-sequential` | warning | a blocking assignment in a clocked `always` block |
| `nonblocking-in-combinational` | warning | a nonblocking assignment in `always_comb` or `always @*` |
| `case-no-default` | warning | a `case` with no `default` and no `unique` or `priority` |
| `latch-inferred` | warning | a signal not assigned on every path of a combinational block |
| `incomplete-sensitivity` | warning | a signal read by `always @(list)` but missing from the list |
| `unreachable-code` | warning | statements after `return`, `break`, `continue` or `disable` |
| `unused-signal` | warning | a net or variable never read, or assigned but never read |
| `undriven-signal` | warning | a net or variable read but never driven |
| `unused-port` | warning | an input never read, or an inout never used, inside its module |
| `undriven-port` | warning | an output never driven, or an inout read but never driven, inside its module |
| `unused-parameter` | info | a parameter or localparam never referenced |
| `width-truncation` | warning | an assignment that drops the upper bits of a wider value |
| `width-extension` | info | an assignment that pads a narrower value to a wider target |
| `sign-mixing` | warning | an arithmetic or bitwise operator mixing signed and unsigned operands |
| `sign-compare` | warning | a comparison of signed and unsigned vectors, which compares both as unsigned |
| `arith-op-mismatch` | hint | an arithmetic operator on operands of different types, where one value does not fit the other's width |
| `bitwise-op-mismatch` | hint | a bitwise operator on operands of different types, where one value does not fit the other's width |
| `case-type` | hint | a case or inside item whose type differs from the expression it is compared with |
| `case-redundant-default` | info | a unique or priority case with a default item |
| `packed-array-conv` | hint | an assignment or port connection between packed arrays of different shape |
| `implicit-conv` | info | an assignment or port connection between unrelated enums, packed structs or unions |
| `unused-def` | info | a module, interface or program nothing instantiates that is not a top |
| `unused-typedef` | info | a typedef in a module, interface or program that nothing names |
| `unused-package-parameter` | info | a package parameter nothing elaborated references |
| `unused-wildcard-import` | info | an `import pkg::*` through which no name is found |
| `implicit-net` | warning | a net declared by use, such as a misspelt name in a port connection |
| `overlapping-drivers` | warning | two processes driving overlapping bits of one variable |
| `shadowed-declaration` | warning | a declaration hiding one in an enclosing scope |
| `unconnected-input` | error | an instance leaving an input with no default value out of its connection list, outside `` `unconnected_drive ``: it floats |
| `unconnected-input-explicit` | warning | an instance connecting an input to nothing with `.port()`: it floats (or is pulled by `` `unconnected_drive ``), and a default value is not used |
| `unconnected-input-default` | info | an instance leaving out an input that has a default value, which it then takes, or that `` `unconnected_drive `` pulls |
| `unconnected-output` | warning | an instance leaving an output or inout out of its connection list (`.port()` leaves one open on purpose) |

A configuration maps a rule to `error`, `warning`, `info`, `hint` or `off`, and
lists ignore globs (`**` crosses directories). The command reads it from
`.svparse.yaml`, or the file `--config` names. `svparse init [dir]` writes one
with every rule at its default level (`--print` shows it instead, and
`--force` replaces an existing file):

```yaml
rules:
  implicit-net: error
  unused-signal: off
ignore:
  - third_party/**
  - "**/generated/*.sv" # a glob starting with * has to be quoted
```

A single finding is silenced in the source with `// svparse: disable=<rule>`
on its line, `disable-next-line=<rule>` or `disable-file=<rule>`.

A finding in the body of a macro is reported where the macro was used, with
the place in the `` `define `` as a related note, so each use is reported (and
suppressed) on its own. The unused-declaration rules fold all a macro use
leaves unused into one finding that counts them.

## Install

```sh
go get github.com/jfetkotto/svparse/v2
```

## Usage

```go
import (
    "github.com/jfetkotto/svparse/v2/parser"
    "github.com/jfetkotto/svparse/v2/preprocessor"
)

toks, ppErrs := preprocessor.Preprocess(path, text, resolver)
file, parseErrs := parser.Parse(path, toks)
```

- `lexer.Lex(src string) ([]token.Token, []Error)`: tokenize only.
- `preprocessor.Preprocess(path, text string, resolver IncludeResolver) ([]Token, []Error)`:
  tokenize, expand macros, and resolve `` `include``s. `PreprocessWithOptions`
  takes an `Options` struct for finer control.
- `parser.Parse(path string, toks []preprocessor.Token) (*ast.File, []Error)`:
  parse preprocessed tokens into an `ast.File`. The errors include those found
  inside bodies and expressions.
- `parser.ParseTokens(path string, toks []token.Token) (*ast.File, []Error)`:
  parse raw lexer tokens directly, skipping preprocessing.
- `parser.ParseExpr(toks)` and `parser.ParseStmt(toks)`: parse tokens as one
  expression or one statement. Each returns a tree that is never nil: what it
  cannot read becomes a `BadExpr` or `BadStmt` plus an error, and parsing
  carries on. `ast.ExprString` and `ast.StmtString` print a tree back as
  source.
- `ast.Walk`, `ast.Inspect` and `ast.Dump`: traverse a tree in source order, or
  print it as a compact S-expression.
- `lexer.LexWithComments(src)`: `Lex` that also returns the comments it skipped
  (`token.Comment`: text, position, and whether it sits alone on its line).
- `preprocessor.PreprocessDetailed(path, text, resolver, opts)`: like
  `PreprocessWithOptions` but returns a `Result` that includes `Comments`
  (set `Options.KeepComments`), with file attribution through `` `include``.
  `preprocessor.NewCommentIndex(result.Comments)` answers "what doc comment is
  above line N" (`Leading`) and "what trails line N" (`Trailing`); `DocText`
  joins comment bodies. Keeping comments never changes the tokens.

None of these functions ever panic; malformed input is recorded in the
returned `[]Error` and parsing/lexing continues.

### Semantic analysis, elaboration and lint

```go
import (
    "context"

    "github.com/jfetkotto/svparse/v2/elab"
    "github.com/jfetkotto/svparse/v2/lint"
    "github.com/jfetkotto/svparse/v2/sema"
)

comp := sema.NewCompilation(sema.Options{})
comp.AddFile(file) // for each parsed file

model := comp.Model()
diags := append(comp.Diagnostics(), model.Diagnostics()...)
diags = append(diags, model.CheckStatements()...)
diags = append(diags, model.CheckNames()...)

design, elabDiags := elab.Elaborate(ctx, comp, elab.Options{Tops: []string{"top"}})
findings := lint.Run(ctx, lint.Input{Comp: comp, Design: design, Comments: comments}, lint.Config{})
```

- Every stage reports `diag.Diagnostic` values (code, severity, range, message,
  related locations) with stable kebab-case codes such as `undeclared-identifier`.
  `Clause` names the IEEE 1800-2023 clause to look the rule up in; `String()`
  and the command line end each one with it, as `(LRM 6.22.3)`, and
  `--format json` gives it as `clause`. Only the tool's own limits have none.
- `model.Bind` types an expression in a scope, `model.Eval` evaluates a
  constant one, and `model.NewInstance(env)` binds many expressions of one
  elaborated instance, resolving parameter-dependent types once.
- `model.CheckNamesIn(files)`, `model.CheckStatementsIn(files)` and
  `lint.Input.Files` limit the work and the findings to some files, for an
  editor that has changed one file of a large design.
- `elab.Elaborate` and `lint.Run` take a `context.Context` and stop early when
  it is cancelled.

## Known differences

Accepted, though the LRM does not allow it (the
[roadmap](docs/roadmap.md) tracks the fixes):

- An output port or output argument of an integral type driving an enum
  variable.
- A queue given to `$readmemh`, a string given to `$urandom_range`, a bad
  `$dumpvars` argument, and `s.putc(null, ...)`.
- A member of a type name (`st.a` where `st` is a typedef), a member of an
  `int` iterator item (`item.zz`), and an unknown `std::` name.
- A public method overriding a protected virtual one.
- A dimension that is not constant is found from the names in it: a variable, a
  net, or a hierarchical name into a module. Anything else that stops it being
  constant is found only if something uses the type.
- A hierarchical name inside `$bits` and the other type queries, where a
  constant is wanted.
- Some rarer syntax: a repeated name in a checker's formals, `super.new( ,
  default)`, and `default` among a constructor's other formals.
- Undeclared names inside primitives (UDPs) and checkers.

`defparam` paths with indices are not followed.

Where svparse and slang disagree and svparse follows the LRM:

- A constant index out of bounds is accepted: it is not an error (LRM 7.4.6).
- `assign` and `force` of a whole unpacked array are rejected: it is not a
  singular variable (LRM 6.4, 10.6).
- `` `ifdef (!!B)`` is accepted: LRM 22.6 allows `!` before any condition.
- A value on its own after a delay, `#1 1;`, is rejected: no statement is a
  bare value (LRM A.6.4).
- An undeclared name in the parameters of a base class is reported even if the
  class is never used.

Where svparse follows slang and other tools beyond the LRM:

- `$sformatf` and `$psprintf` are constant functions when their arguments are
  (`LoggerName($sformatf("m_%0d", i))`), though LRM 11.2.1 does not list
  them. `%m`, `%v`, `%u`, `%z`, `%p` and `%l` still need a simulation.
- A type reached through an interface port can be used where it stands,
  `$bits(p.T)` or `$bits(p.i.u_t)`, though LRM 6.18 asks for a `typedef` of it
  first.

## Testing

```sh
go test ./...
```

This runs the unit and integration tests of every package, and fuzz tests
asserting that the lexer, preprocessor, parser and the semantic stages never
panic on arbitrary input.

Compliance with IEEE 1800-2023 is tested separately, over the suites in
[compliance/](compliance/README.md):

```sh
cd compliance && go run . verify
```

## Upgrading from v0.1.x

`v0.1.x` parsed declarations only. To move to v2:

- Add `/v2` to every import path.
- Expressions and statements are trees (`ast.Expr`, `ast.Stmt`). The raw token
  span fields (`Variable.Initial`, `Parameter.Default`, `Dim.Left` and the
  like) are gone: use `InitialExpr`, `DefaultExpr`, `LeftExpr` and so on, and
  print one with `ast.ExprString`.
- Containers hold more kinds of declaration. A switch over declaration types
  should ignore the ones it does not know.
- `parser.Parse` also reports errors inside bodies and expressions, so a file
  that parsed without errors before may report some now.

## Releases

`v2.0.1` is the first release of the full front end (`v2.0.0` was tagged in
error and is retracted): a syntax tree of the whole language, a semantic model,
elaboration, lint and the `svparse` command. It passes its own [LRM test
suite](compliance/README.md) of 1,988 cases.

`v2.1.0` reads parameters, types and nested interfaces through interface ports.
It also reports errors that earlier versions missed (types that contain or refer
to themselves, illegal `force` and `assign` targets, a bare replication among
assignment pattern items), so a file that was clean before may report some now,
and lint may warn about signals reached through those ports. `sema.Env` has two
new fields, `Definition` and `Block`.

`v2.2.0` fixes many parse and check gaps found against the LRM and slang, among
them `&&&` predicates, `@*` and `@(*)` clocking events, type parameters in port
lists, net and enum rules checked per instance, `void` members of packed tagged
unions, and DPI and extern module forms. Some files that were clean before may
report errors now, and files that reported false errors may be clean. Parsing,
binding and checking allocate far less and avoid several quadratic scans. A
token's text is now a slice of its source string, so a program that keeps one
for long should copy it with `strings.Clone`. `ast` has new fields
`Container.HasParamList`, `Dim.Incomplete`, `ExternContainer.Imports`,
`Function.DPIImport`, `Task.DPIImport`, `Parameter.Assigned` and
`UDP.WildcardPorts`; `elab` has `Design.Unrooted`; `sema` has
`(*Compilation).UDPPorts`, `(*Instance).CheckDeclaration`, `Env.Unset` and
`ParamIsLocal`.

Releases are tagged on `main`; development happens on `devel`, one branch per
change, merged with a merge commit.

## License

BSD 3-Clause. See [LICENSE](LICENSE).
