package ast

// ExternContainer is "extern module m (...);" and its interface, program and
// primitive forms (LRM 23.5): the ports of something defined elsewhere. It is
// not a definition, which is why it is not a Container.
type ExternContainer struct {
	declBase
	Kind string // "module", "interface", "program" or "primitive"
	Name string
	// Imports are the package imports of the header (LRM 23.5, A.1.2), which
	// a module written with (.*) takes with the ports.
	Imports []Decl
	Params  []Parameter
	// HasParamList and NullPorts are as in Container: a module with "(.*)" takes
	// them too.
	HasParamList bool
	Ports        []Port
	NullPorts    []int
}
