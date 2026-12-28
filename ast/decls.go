package ast

// Direction is a port or function/task argument's direction.
// DirUnspecified means no direction was written -- the LRM gives this a
// resolved meaning (inheriting the previous port/arg's direction, with
// its own rule for the very first one), but the parser deliberately
// doesn't resolve that here: it records what was actually written, and
// leaves inheritance to a consumer that wants it.
type Direction string

const (
	DirUnspecified Direction = ""
	DirInput       Direction = "input"
	DirOutput      Direction = "output"
	DirInout       Direction = "inout"
	DirRef         Direction = "ref"
)

// Variable is one declared net/variable name -- "logic [7:0] a, b, c;"
// becomes three Variable nodes sharing an equal Type, one per name,
// the same way a multi-name declaration is one node per name everywhere
// else in the tree. Also doubles as a struct/union member, which has the
// identical shape (IsRand/IsRandC are set there too: a member may be
// qualified "rand" or "randc", LRM 7.2).
type Variable struct {
	declBase
	// NetType is the net type written before a data type, "wire" in "wire
	// logic a" (LRM 6.7.1); "" otherwise, also when the net type is the Type.
	NetType      string
	Type         Type
	Name         string
	UnpackedDims []Dim
	InitialExpr  Expr // nil unless "= expr", or a for loop's initializer
	IsRand       bool
	IsRandC      bool
	IsStatic     bool
	Const        bool // a class property declared "const" (LRM 8.20)
	// Automatic is set for a variable declared "automatic" (LRM 6.21), as a
	// block-local one may be; IsStatic for one declared "static".
	Automatic bool
	// TypeRefWithoutVar marks "type(x) v;": a variable declared by a type
	// reference shall have "var" before it (LRM 6.23). It is accepted, as
	// simulators accept it.
	TypeRefWithoutVar bool
	// Access is "local" or "protected" for a class property declared so (LRM
	// 8.18), "" otherwise.
	Access string

	// The following apply to a net declaration (LRM 6.7, 6.9.2) and are zero
	// for everything else.
	//
	// NetQualifier is "vectored" or "scalared" when written. DriveStrength is
	// the parenthesised strength pair, e.g. ["strong0", "pull1"], or a single
	// charge strength, e.g. ["small"]. Delay holds the one to three delay
	// values of "#10" or "#(1, 2, 3)".
	NetQualifier  string
	DriveStrength []string
	Delay         []Expr
}

// Parameter is a parameter or localparam declaration. UnpackedDims covers
// LRM 6.20.2's array-parameter shape ("localparam int A[1:0] = '{1,2};"),
// which also makes bit-/part-select of the parameter legal wherever it's
// referenced.
type Parameter struct {
	declBase
	IsLocal      bool
	IsSpecparam  bool // "specparam", a specify-block parameter (LRM 6.20.5)
	Type         Type // zero value if untyped ("parameter WIDTH = 8" -- Type.Name is "")
	Name         string
	UnpackedDims []Dim
	// Assigned is set when an "=" was written, even if nothing usable follows
	// it: a malformed default is a syntax error already reported, not a
	// parameter that has no default.
	Assigned    bool
	DefaultExpr Expr // nil without one; for a "parameter type", a type (*TypeExpr or *TypeOrExpr)
	// ErrorLimit is the second value of a pulse control specparam,
	// "specparam PATHPULSE$a$b = (reject, error);" (LRM 30.9, A.2.4), whose
	// first value is DefaultExpr. Nil otherwise.
	ErrorLimit Expr
	// Forward is the kind a type parameter is restricted to: "enum",
	// "struct", "union", "class" or "interface class" (IEEE 1800-2023 6.20.3).
	// Empty if unrestricted.
	Forward string
}

// Nettype is a user-defined net type declaration (LRM 6.6.7): "nettype
// data_type name [with resolve_function];". The alias form "nettype
// other_nettype name;" has the same shape, with Type naming the existing net
// type; telling the two apart takes name resolution.
type Nettype struct {
	declBase
	Name string
	Type Type

	// ResolveFunc is the name after "with", possibly package-qualified
	// ("pkg::resolve"), or "" if there is no resolution function.
	ResolveFunc string
}

// Typedef is a typedef. Underlying is nil for a forward declaration
// ("typedef class Foo;", "typedef struct Foo;", or a bare "typedef Foo;");
// otherwise it's a *Struct, *Union, *Enum, or *TypeAlias, whose own Name is
// empty -- it's anonymous, reachable only via this Typedef's Name.
type Typedef struct {
	declBase
	Name       string
	Underlying Decl

	// ForwardKind is the keyword of a forward declaration, "class", "struct",
	// "union" or "enum" (LRM 6.18), or "" for a bare "typedef Foo;" and for
	// every typedef that is not a forward declaration.
	ForwardKind string

	// UnpackedDims are the unpacked dimensions written after the name, which
	// make the typedef an array of its underlying type (LRM 6.18, 7.4):
	// "typedef rec_t list_t [3];".
	UnpackedDims []Dim

	// Access is "local" or "protected" for a typedef in a class written with
	// that qualifier (LRM 8.18, A.1.9), else "".
	Access string
}

// TypeAlias is a typedef's underlying type when it's a plain alias
// rather than an inline struct/union/enum ("typedef logic [7:0] byte_t;").
type TypeAlias struct {
	declBase
	Type Type
}

// Struct and Union share the same shape: a packed/unpacked flag and a
// member list (reusing Variable, which has the identical name+type+dims
// shape a struct/union field needs). For a typedef'd aggregate Position is
// the typedef's name; for an anonymous one written in place (Type.Inline) it
// spans from the keyword through the closing brace.
type Struct struct {
	declBase
	// Keyword is the position of the "struct" keyword, typedef'd or not, for
	// what is said of the type as a whole.
	Keyword Position
	Packed  bool
	Signed  bool // "struct packed signed": the whole vector is signed (LRM 7.2.1)
	Members []Variable
	Origin  *Position // see Enum.Origin
}

type Union struct {
	declBase
	// Keyword is the position of the "union" keyword (see Struct.Keyword).
	Keyword Position
	Soft    bool // "union soft": packed, with members of any width
	Packed  bool
	Signed  bool // "union packed signed" (LRM 7.3.1)
	Tagged  bool // "union tagged", LRM 7.3.2
	Members []Variable
	Origin  *Position // see Enum.Origin
}

// Enum is an enumerated type. BaseType is the zero value if unwritten
// (defaults to int per the LRM -- the parser records what was written,
// not the resolved default).
type Enum struct {
	declBase
	BaseType Type
	Members  []EnumMember
	// Origin is set in the copy of an anonymous type that each further variable of
	// one declaration statement has ("enum {A, B} x, y;"), to the position in the
	// first variable's: the pointer says which statement it is, which LRM 6.22.1
	// asks of the type. The value does not, as every use of a macro or an included
	// file has the same.
	Origin *Position
}

type EnumMember struct {
	declBase
	Name string
	// Range is the "[N]" or "[N:M]" after the name, which makes the member
	// stand for several constants (see Names); nil without one.
	Range     *Dim
	ValueExpr Expr // nil unless "= expr"
}

// Port is one entry in a container's own header port list: an ANSI
// declaration, a bare name, or a port expression (LRM 23.2.1, 23.2.2). Its
// Direction/Type/UnpackedDims may be filled in after the fact, from a
// non-ANSI body-level input/output/inout
// declaration (LRM 23.2.2.3) naming this same port -- see PortDecl and
// parseContainer's merge pass. A bare, not-yet-merged header entry has
// Direction == DirUnspecified and a zero Type, identical to an ANSI
// implicit-type port with no direction written; there is no way to tell
// the two apart from this struct alone once parsing is done.
type Port struct {
	declBase
	// NetType is the net type written before a data type, "wire" in "wire
	// logic a" (LRM 23.2.2.3); "" otherwise.
	NetType   string
	Direction Direction
	// Var is set by "var" after the direction: the port is a variable even
	// with an implicit type, which is then logic (LRM 6.8, 23.2.2.3).
	Var          bool
	Type         Type
	Name         string
	UnpackedDims []Dim
	DefaultExpr  Expr // nil without one
	// Ref is what a non-ANSI port expression connects to inside the module:
	// ".a(x)", "{b, c}" or "d[3:0]" (LRM 23.2.2.1). It is nil for an ordinary
	// port and for ".p()". A port that is not written ".name(...)" has no Name.
	Ref Expr
	// Explicit is set for ".name(...)": Name is only the name outside, and
	// declares nothing in the module.
	Explicit bool
	// Repeated marks a name a non-ANSI header lists again, which ties the two
	// ports to the one declaration (LRM 23.2.2.1).
	Repeated bool
	// FromBody marks a non-ANSI header port given its declaration by the body.
	FromBody bool
}

// PortDecl is one non-ANSI port declaration (LRM 23.2.2.3): "direction
// [net_type|var] data_type_or_implicit list_of_port_identifiers;",
// naming a port the container's header list already declared bare and
// supplying the direction/type that header entry is still missing. One
// comma-separated name becomes one PortDecl, sharing the statement's
// Direction/Type, mirroring how a multi-name variable declaration becomes
// several Variable nodes.
//
// Deliberately not modeled as a Port itself: unlike Port (a name being
// declared for the first time, in the header), a PortDecl references a
// name declared elsewhere and is merged into that Port's own fields by
// parseContainer once parsing finishes -- it never survives into
// Container.Body as its own declaration.
type PortDecl struct {
	declBase
	// NetType is the net type written before a data type, "wire" in "wire
	// logic a" (LRM 23.2.2.3); "" otherwise.
	NetType      string
	Direction    Direction
	Var          bool // see Port.Var
	Type         Type
	Name         string
	UnpackedDims []Dim
	// DefaultExpr is the initial value of "output reg q = 0;" (LRM 23.2.2.1). A
	// declaration that completes a header port hands it to that Port.
	DefaultExpr Expr
}

// Modport is one interface modport declaration (LRM 25.5): "modport name
// (direction port [, ...]);" -- one comma-separated name in a possibly
// multi-name modport statement becomes one Modport, mirroring how a
// multi-name variable declaration becomes several Variable nodes. Only
// the simple "direction port_identifier" port form is in Ports; an
// import/export task-based port, a clocking-block port, and a ".name(expr)"
// connection are in Others.
type Modport struct {
	declBase
	Name  string
	Ports []ModportPort
	// Others are the entries that are not a plain signal with a direction.
	// They are kept apart so that Ports stays a list of signals.
	Others []ModportItem
}

// ModportItem is a modport entry other than a simple port (LRM 25.5): an
// imported or exported subroutine, a clocking block, or ".name(expr)".
type ModportItem struct {
	declBase
	Kind      string    // "import", "export", "clocking" or "expression"
	Direction Direction // of an expression port
	Name      string
	Expr      Expr // of ".name(expr)", nil for ".name()"
}

// ModportPort is one direction+identifier entry inside a modport's own
// port list. Not a Decl itself -- Position alone (not declBase) is enough
// for a consumer that wants its span, the same way Dim isn't a Decl
// either.
type ModportPort struct {
	Position
	Direction Direction
	Name      string
}

// Arg is one function/task argument.
type Arg struct {
	declBase
	Static    bool // "ref static" (IEEE 1800-2023 13.5.2)
	Direction Direction
	// Const marks "const ref" (LRM 13.5.2): the subroutine cannot change the
	// argument it was passed by reference.
	Const bool
	// Local marks a local variable formal argument of a sequence or property,
	// "local input int a" (LRM 16.8.2, 16.12.19): a local variable, not a
	// name substituted by its actual.
	Local        bool
	Type         Type
	Name         string
	UnpackedDims []Dim
	DefaultExpr  Expr // nil without one
}

// Function and Task are near-identical: a name, an argument list, and
// whether this is a prototype (extern/pure virtual/DPI import -- no
// body). Function additionally has a return type.
//
// A body, when there is one, is split as in a Block: Decls are the local
// declarations (variables, typedefs, parameters) and Stmts the statements, in
// source order within each list. Args holds the arguments written in the
// header and, for the older style "function f; input int a; ...", the ones
// declared in the body, after the header's.
type Function struct {
	declBase
	// DefaultArgs is set by "default" in a constructor's arguments: it stands
	// for the base class's (IEEE 1800-2023 8.17).
	DefaultArgs bool
	// Override is "initial" or "extends", and Final is set by ":final" (IEEE
	// 1800-2023 8.20).
	Override string
	Final    bool
	// Interface is the "p" of "function p.name", a subroutine defined outside
	// the interface that declares it (LRM 25.7).
	Interface string
	// CName is the C name of a DPI import that gives one (LRM 35.4).
	CName string
	// DPIImport is set for 'import "DPI-C" function ...' (LRM 35.4), whose
	// arguments may be open arrays (LRM 35.5.6.1).
	DPIImport  bool
	Scope      string // class qualifier of an out-of-block definition, "C" in "C::m"; empty otherwise
	Name       string
	ReturnType Type
	Args       []Arg
	Prototype  bool
	Pure       bool   // "pure virtual": an abstract method with no body anywhere (LRM 8.21)
	Virtual    bool   // a "virtual" class method (LRM 8.20); set for "pure virtual" too
	Static     bool   // a "static" class method (LRM 8.10)
	Access     string // "local" or "protected" for a class method declared so (LRM 8.18), "" otherwise
	// Lifetime is "automatic" or "static" as written after "function", ""
	// if none is (LRM 13.4.2); it is the default of its arguments and
	// variables (LRM 6.21).
	Lifetime string
	Decls    []Decl
	Stmts    []Stmt
}

type Task struct {
	declBase
	// Override is "initial" or "extends", and Final is set by ":final" (IEEE
	// 1800-2023 8.20).
	Override string
	Final    bool
	ForkJoin bool // "extern forkjoin task" (LRM 25.7.3)
	// Interface is the "p" of "task p.name", a subroutine defined outside
	// the interface that declares it (LRM 25.7).
	Interface string
	// CName is the C name of a DPI import that gives one (LRM 35.4).
	CName string
	// DPIImport is set for 'import "DPI-C" task ...' (LRM 35.4).
	DPIImport bool
	Scope     string // class qualifier of an out-of-block definition; empty otherwise
	Name      string
	Args      []Arg
	Prototype bool
	Pure      bool   // "pure virtual", see Function.Pure
	Virtual   bool   // see Function.Virtual
	Static    bool   // see Function.Static
	Access    string // see Function.Access
	Lifetime  string // see Function.Lifetime
	Decls     []Decl // local declarations of the body
	Stmts     []Stmt // the body's statements
}
