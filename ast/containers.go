package ast

// ContainerKind distinguishes the three container shapes that are
// otherwise structurally identical (ports, parameter ports, a body).
type ContainerKind int

const (
	KindModule ContainerKind = iota
	KindInterface
	KindProgram
)

// Container is a module, interface, or program -- one Go type for all
// three, since their shape doesn't actually differ, matching how sigils's
// own sv.Declaration uses a Kind field rather than a type per kind.
type Container struct {
	declBase
	// WildcardPorts is set for "module m(.*);": the parameters and ports are
	// those of the extern declaration of the same name (LRM 23.5).
	WildcardPorts bool
	// Lifetime is "automatic" or "static" as written after the keyword ("module
	// automatic m"), "" if none is: the default lifetime of the variables of
	// its subroutines and procedural blocks (LRM 6.21, 23.2.1).
	Lifetime      string
	ContainerKind ContainerKind
	Name          string
	Params        []Parameter
	// HasParamList is set when a parameter port list is written, even an empty
	// one "#()": the parameters declared in the body are then local (LRM 6.20.1).
	HasParamList bool
	Ports        []Port
	// NullPorts are the places in the port list, from 0, of its empty entries,
	// as in "(a,,b)" and "(,)": ports that connect to nothing inside (LRM
	// 23.2.2.1). Ports leaves them out, but a list of connections by order
	// counts them (LRM 23.3.2.1). "()" has none, and no ports.
	NullPorts []int
	Body      []Decl
	// DefaultNettype is the `default_nettype in force where the declaration
	// begins (LRM 22.8), "none" or a net type, or "" if there was none.
	DefaultNettype string
	// UnconnectedDrive is the `unconnected_drive in force where the
	// declaration begins (LRM 22.9), "pull0" or "pull1", or "" if there was
	// none: what the instances' unconnected input ports are pulled to.
	UnconnectedDrive string
}

// Class is a class declaration. Extends and ExtendsArgExprs describe an
// "extends Base(args)" clause (ExtendsArgExprs is the constructor arguments
// passed to super, empty unless written);
// Implements lists any interface classes implemented. IsInterfaceClass
// distinguishes "interface class Foo;" (which shares this same shape --
// extends/params/body -- rather than a container's ports/body shape)
// from an ordinary class.
type Class struct {
	declBase
	Final            bool // "class :final" (IEEE 1800-2023 8.13)
	Virtual          bool
	IsInterfaceClass bool
	Name             string
	Params           []Parameter

	// Extends is the base class's bare name (a package qualifier and any
	// parameter list are dropped), "" if there is no extends clause; for an
	// interface class that extends several, the first. ExtendsTypes has the
	// full references, "pkg::Base #(5)" included, one per base.
	Extends      string
	ExtendsTypes []Type

	ExtendsArgExprs []Expr // one per argument (as in a Call's Args)

	// Implements lists the implemented interface classes' bare names, and
	// ImplementsTypes their full references, in the same order.
	Implements      []string
	ImplementsTypes []Type

	Body []Decl
}

// Package is a package declaration: a flat body of imports, variables,
// typedefs, functions/tasks, and parameters.
type Package struct {
	declBase
	// Lifetime is that of a Container: the default of the variables of the
	// package's subroutines (LRM 13.4.2, 26.2).
	Lifetime string
	Name     string
	Body     []Decl
}

// Constraint is a class constraint block (LRM 18.5). Items are its parsed
// constraint items. Prototype is true for an "extern constraint name;" or "pure
// constraint name;" declaration (LRM 18.5.1/18.5.2) -- no body at all, mirroring
// how ast.Function/Task use Prototype for their own extern/pure-virtual/DPI-import
// forms.
type Constraint struct {
	declBase
	Scope     string // class qualifier of an out-of-block definition; empty otherwise
	Name      string
	Prototype bool
	Extern    bool             // written "extern constraint": it must be defined outside the class (LRM 18.5.1)
	Pure      bool             // "pure constraint": an abstract prototype (LRM 18.5.2)
	Items     []ConstraintItem // nil for a prototype
	// Override is "initial" or "extends", and Final is set by ":final" (IEEE
	// 1800-2023 18.5.2).
	Override string
	Final    bool
}
