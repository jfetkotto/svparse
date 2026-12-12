package ast

// Specify is a specify block (LRM clauses 30 and 31). Its items are
// *Parameter (specparam), *PulseStyle, *PathDecl and *TimingCheck.
type Specify struct {
	declBase
	Items []Decl
}

// PulseStyle is "pulsestyle_onevent", "pulsestyle_ondetect", "showcancelled"
// or "noshowcancelled" with the outputs it applies to (LRM 30.7.4).
type PulseStyle struct {
	declBase
	Keyword string
	Outputs []Expr
}

// PathDecl is a module path declaration (LRM 30.4), such as
// "if (en) (posedge clk *> (q : d)) = (1, 2);".
type PathDecl struct {
	declBase
	Cond     Expr // of "if (cond)", nil without
	IfNone   bool
	Edge     string // "posedge", "negedge", "edge" or ""
	Inputs   []Expr
	Polarity string // "+", "-" or "", before "=>" or "*>"
	Full     bool   // "*>"; "=>" otherwise
	Outputs  []Expr
	// DataPolarity and DataSource are those of an edge-sensitive path's
	// "(outputs [+|-] : data)".
	DataPolarity string
	DataSource   Expr
	Delays       []Expr
}

// TimingCheck is a system timing check (LRM 31.1), such as "$setup".
type TimingCheck struct {
	declBase
	Name string
	Args []TimingArg
}

// TimingArg is one argument of a timing check; an omitted one has a nil X.
type TimingArg struct {
	declBase
	Edge        string   // "posedge", "negedge", "edge" or ""
	Descriptors []string // of "edge [01, 10]"
	X           Expr
	Cond        Expr // after "&&&"
}

// Checker is a checker declaration (LRM clause 17). Its body is read as the
// items it shares with a module; what only a checker allows is not checked.
type Checker struct {
	declBase
	Name  string
	Ports []Arg
	Body  []Decl
}
