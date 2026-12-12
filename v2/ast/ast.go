// Package ast holds the AST node types svparse/parser produces: declarations
// (Decl), data types (Type), expressions (Expr, expr.go), statements (Stmt,
// stmt.go), constraint items, assertion and covergroup constructs, generate
// constructs, gates and UDPs. It has no parsing logic of its own -- see the
// sibling token/lexer split for the same reasoning: vocabulary and algorithm
// stay separate.
//
// A sub-expression of a declaration -- a default value, an array-dimension
// bound, a parameter override's value, a port-connection expression -- is
// held twice: as the raw []preprocessor.Token span exactly as written, and as
// a parsed sibling field (InitialExpr, DefaultExpr, LeftExpr, ...) holding
// the expression tree. The raw spans are deprecated; use the parsed sibling
// (and ExprString to print it). They are kept populated because module
// versions that read them must keep working and the parser's own recovery
// uses them. A parsed sibling is nil when its span is empty, and a *BadExpr
// over the whole span when the span did not parse. A parsed sibling can also
// be set directly, with no raw span, by the statement parser (a for-loop
// declaration's initializer).
//
// Walk and Inspect traverse a tree in source order (go/ast style), and Dump
// renders one as a compact S-expression for golden tests and debugging.
package ast

import "github.com/jfetkotto/svparse/v2/preprocessor"

// Position is embedded in every node. Line/Character mark the node's
// name (or, where there's no name, its start); EndLine/EndCharacter mark
// where its span ends (its closing keyword/brace, or itself for a
// single-token construct).
//
// A node whose first token came from the body of a macro keeps that body's
// place in File, Line and Character, so navigation lands in the `define, and
// Expansion says which use of the macro produced it.
type Position struct {
	File                  string
	Line, Character       int
	EndLine, EndCharacter int
	// Expansion is the macro use the node's first token was expanded from,
	// nil if it was written where it stands (an argument of a macro counts
	// as written at the use). Every token of one use shares one Expansion.
	Expansion *Expansion
}

// Expansion is one use of a text macro (LRM 22.5.1).
type Expansion struct {
	// Macro is the name of the macro expanded.
	Macro string
	// Use is the macro's name where it was used. Its own Expansion is set if
	// that use was itself in the body of another macro being expanded.
	Use Position
}

// Outermost is where the macro use that p came from was written in the
// source, following nested uses outward; p itself when it was not expanded
// from a macro.
func (p Position) Outermost() Position {
	for n := 0; p.Expansion != nil && n < maxExpansionDepth; n++ {
		p = p.Expansion.Use
	}
	p.Expansion = nil
	return p
}

// maxExpansionDepth bounds the walk out through nested macro uses.
const maxExpansionDepth = 10000

// declBase is embedded by every concrete node type, satisfying Decl via
// an unexported marker method (sealing the interface to intentional
// implementers within this package, the same technique go/ast uses)
// plus Pos().
type declBase struct {
	Position
}

func (declBase) declNode() {}

func (b declBase) Pos() Position { return b.Position }

// Decl is implemented by every declaration node. It is a Node that can
// appear directly in a File, Container, Class, or Package body.
type Decl interface {
	Node
	declNode()
}

// File is one source file's parse result: every top-level declaration,
// in source order.
type File struct {
	Path  string
	Decls []Decl
}

// Type is a data type reference: a builtin (logic, bit, int, ...) or a
// user-defined typedef name, optionally package-qualified -- the parser
// doesn't resolve or distinguish these, it just records the name and
// dimensions as written.
//
// Position covers the type's name token only, not its dimensions or
// parameter overrides, so the bound expressions of PackedDims lie outside it
// (the range a consumer wants for hover and go-to-definition on the name).
//
// An anonymous aggregate written in place, as in "struct packed {...} s;" or
// "enum {A, B} state;", is a Type whose Name is the keyword ("struct",
// "union" or "enum") and whose Inline holds the *Struct, *Union or *Enum with
// its members. Position is then the keyword token. A typedef'd aggregate is
// not Inline: the Typedef owns the body and the Type just names it.
//
// "struct {int x;} a, b;" declares one anonymous type for two variables, but
// each Variable gets its own copy of the aggregate so the tree has no shared
// nodes; the copies keep the same Position, which is how to tell they are one
// type.
type Type struct {
	Position
	Signed           bool
	Unsigned         bool
	PackageQualifier string // "" unless Pkg::Type or Class#(...)::Type; "a::b" when nested
	Modport          string // "" unless IfaceName.modport / interface.modport
	Name             string
	PackedDims       []Dim

	// Plain is set when Name was written as an ordinary identifier although
	// it spells a built-in type: a keyword that `begin_keywords left out of the
	// set in force (LRM 22.14). It then names a type only if one is declared.
	Plain bool

	// Inline is the anonymous aggregate this type is, or nil for every other
	// type. Name is "struct", "union" or "enum" when it is set.
	Inline Decl

	// Virtual marks a virtual interface type, "virtual [interface] Name" or
	// "virtual Name.modport" (LRM 25.9): Name is then the interface and Modport
	// the modport, if written.
	Virtual bool

	// TypeRef is the operand of the type reference operator, "type(a + b)"
	// (LRM 6.23), when the type is written that way; Name is "type" then.
	// nil for every other type.
	TypeRef *TypeRef

	// ParamOverrides carries a parameterized type reference's "#( ... )"
	// arguments -- the class-type half of the same syntax an Instantiation
	// uses, e.g. the "#(8)" in "my_class #(8) obj;". nil for the ordinary
	// unparameterized case.
	ParamOverrides []ParamOverride

	// QualifierOverrides carries the "#( ... )" of a parameterized class used
	// as the scope of the type, as in "my_class #(8)::inner_t": there
	// PackageQualifier is "my_class", Name is "inner_t", and these are the
	// overrides of the qualifier (ParamOverrides stays nil, since inner_t is
	// not itself parameterized).
	QualifierOverrides []ParamOverride

	// QualifierSegment is the index, among the "::"-separated names of
	// PackageQualifier, of the class QualifierOverrides belongs to: 0 for
	// "C #(8)::t", 1 for "pkg::C #(8)::t".
	QualifierSegment int

	// ScopeOverrides carries the "#( ... )" of the other classes of a chain,
	// "A #(1)::B #(2)::t": QualifierOverrides is the first, A's, and here
	// entry 1 (the segment of B) is [2]. It is indexed like the segments of
	// PackageQualifier, with nil where a class has none and at
	// QualifierSegment; nil altogether when no class after the first has any
	// (IEEE 1800-2023 A.2.2.1 class_type).
	ScopeOverrides [][]ParamOverride

	// InterfacePort is the interface port or instance a typedef takes its type
	// from, as in "typedef bus.data_t data_t;" (LRM 6.18, A.2.1.3):
	// InterfacePort is "bus" and Name is "data_t". "" for every other type.
	InterfacePort string
	// InterfaceSelect holds the selects before the dot where InterfacePort is
	// an array, "typedef bus[0].data_t data_t;": one Dim per "[...]", with
	// the index in LeftExpr.
	InterfaceSelect []Dim
}

// Dim is one array/bit-range dimension: [Left:Right] (a range) or
// [Left] alone (an unsized/queue-style dimension, Right nil). Left/Right
// are raw expression token spans -- see the package doc comment.
//
// LeftExpr and RightExpr are the parsed forms of Left and Right: nil when the
// bound is absent, a *BadExpr covering the tokens if they did not parse. A
// lone bound that is just a name ("[N]") is wrapped in a *TypeOrExpr, since in
// a declarator it is a size or, for an associative array, an index type.
// Wildcard marks the "[*]" index of a wildcard associative array (LRM 7.8.1),
// which is not an expression; Left holds its "*" token and LeftExpr is nil.
type Dim struct {
	// Deprecated: use LeftExpr and RightExpr (and Wildcard for "[*]").
	Left, Right []preprocessor.Token

	LeftExpr, RightExpr Expr
	Wildcard            bool
}
