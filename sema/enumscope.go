package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// The members of an enum are names of the scope the enum is written in (LRM
// 6.19: two enums with a member of one name "cannot be defined in the same
// scope"), and an enum may be written wherever a data type may (LRM A.2.2.1):
// in a parameter or port list, a return type, a type parameter's value, a
// "$bits(enum {A})" inside any expression. One rule covers them all: a member
// belongs to the innermost scope around the text of its enum (LRM 23.9), and
// is seen from its own position on (LRM 26.3), as any other value is. The scope
// of a declaration that opens one begins after its name, so the parameters and
// ports of a module are inside it, as are the arguments of a function and the
// extends clause of a class, and the return type of a function is outside: it
// is what LRM 8.24 has for the return type of an out-of-block method.
//
// The enums that are the type of a typedef or a variable are nearly all there
// are, and declareIn finds those by itself. The rest are looked for only in a
// file that has one (see inlineEnums), as it means walking every expression.

// inlineEnums counts what tells whether a file has an enum that is neither the
// type of a typedef nor that of a variable a scope declares.
type inlineEnums struct{ enums, direct, randseqs int }

func (c *inlineEnums) count(n ast.Node) {
	switch n := n.(type) {
	case *ast.Enum:
		c.enums++
	case *ast.Typedef:
		if _, ok := n.Underlying.(*ast.Enum); ok {
			c.direct++
		}
	case *ast.Variable:
		if _, ok := n.Type.Inline.(*ast.Enum); ok {
			c.direct++
		}
	case *ast.Struct:
		c.members(n.Members)
	case *ast.Union:
		c.members(n.Members)
	case *ast.RandSequence:
		c.randseqs++ // the variables of its code blocks are not in a scope's table
	}
}

// members takes back what count adds for the members of a struct or union,
// which are variables of the tree but not of a scope.
func (c *inlineEnums) members(vars []ast.Variable) {
	for i := range vars {
		if _, ok := vars[i].Type.Inline.(*ast.Enum); ok {
			c.direct--
		}
	}
}

func (c *inlineEnums) any() bool { return c.enums > c.direct || c.randseqs > 0 && c.enums > 0 }

// holderKind is the kind of scope n opens if an enum is written directly in it,
// for the nodes that open none of their own otherwise. A begin-end or fork-join
// block without declarations is a scope all the same (LRM 23.9), a let
// declaration "has a local scope" (LRM 11.12), and a randsequence, each of its
// code blocks and each of its productions creates one (LRM 18.17, 18.17.7).
//
// The LRM does not say so of the others, nor does it list every place with
// names of its own (a property, a covergroup) in 23.9: a struct or union, a
// constraint and the inline constraints of a randomize (LRM 18.5, 18.7), an
// option or coverpoint of a covergroup (LRM 19) and the with clause of a call
// (LRM 7.12).
// The members of an enum written in one are seen inside it only, as slang has
// it, and Verilator for a struct: two structs of one module may each have an
// "enum {IDLE, BUSY} state" member.
func holderKind(n ast.Node) (ScopeKind, bool) {
	switch n := n.(type) {
	case *ast.Struct, *ast.Union:
		return ScopeAggregate, true
	case *ast.Let:
		return ScopeProperty, true
	case *ast.CoverPoint, *ast.CoverOption:
		return ScopeCovergroup, true
	case *ast.Constraint, *ast.ConstraintBlock, *ast.ConstraintForeach, *ast.Block, *ast.RandSequence, *ast.RandProduction, *ast.RandCode:
		return ScopeBlock, true
	case *ast.Call:
		return ScopeBlock, n.With != nil
	}
	return 0, false
}

// walkHolder walks the children of n, which holderKind is true of: with out
// those written before what is n's own, with in the rest.
func walkHolder(out, in ast.Visitor, n ast.Node) {
	switch n := n.(type) {
	case *ast.RandProduction:
		// What it returns is written before its name, as a function's is.
		if t := (&n.ReturnType); t.Name != "" || t.Inline != nil {
			ast.Walk(out, t)
		}
		for i := range n.Args {
			ast.Walk(in, &n.Args[i])
		}
		for i := range n.Rules {
			ast.Walk(in, &n.Rules[i])
		}
	case *ast.Call:
		if n.Func != nil {
			ast.Walk(out, n.Func)
		}
		for _, list := range [][]ast.Expr{n.Args, n.WithVars} {
			for _, x := range list {
				if x != nil {
					ast.Walk(out, x)
				}
			}
		}
		ast.Walk(in, n.With)
		if n.Constraints != nil {
			ast.Walk(out, n.Constraints)
		}
	default:
		ast.Walk(childrenOf{in}, n)
	}
}

// childrenOf walks the children of the first node it visits with v.
type childrenOf struct{ v ast.Visitor }

func (c childrenOf) Visit(ast.Node) ast.Visitor { return c.v }

// holderNames reports whether n, which holderKind is true of, declares names
// that are seen inside it only: the iterator of a with clause (LRM 7.12), the
// loop variables of a foreach constraint (LRM 18.5.7.1), the arguments of a let
// (LRM 11.12) or of a production, or the variables of a code block (LRM 18.17).
// A constraint written out of its class is inside it (LRM 18.5.1).
func holderNames(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.Call, *ast.ConstraintForeach:
		return true
	case *ast.Constraint:
		return n.Scope != "" // those of its class (LRM 18.5.1)
	case *ast.Let:
		return len(n.Ports) > 0
	case *ast.RandProduction:
		return len(n.Args) > 0
	case *ast.RandCode:
		return len(n.Decls) > 0
	}
	return false
}

// enumHolders adds to out the nodes of holderKind in n that open a scope: those
// that hold an enum directly, and those around one that bring names of their own
// (see holderNames), such as a call with the iterator of its with clause. Such a
// name is seen in all of its holder (LRM 7.12), whatever is nested in it, so the
// values of the enum must find it on their way out.
func enumHolders(n ast.Node, out map[ast.Node]bool) {
	ast.Walk(&holderFinder{out: out}, n)
}

type holderFinder struct {
	out    map[ast.Node]bool
	holder ast.Node
	// naming is the holders with names of their own that the walk is in.
	naming *namingHolder
}

type namingHolder struct {
	node  ast.Node
	outer *namingHolder
}

func (v *holderFinder) Visit(n ast.Node) ast.Visitor {
	if _, ok := holderKind(n); ok {
		in := &holderFinder{v.out, n, v.naming}
		if holderNames(n) {
			in.naming = &namingHolder{n, v.naming}
		}
		walkHolder(v, in, n)
		return nil
	}
	switch n := n.(type) {
	case *ast.Enum:
		for h := v.naming; h != nil && !v.out[h.node]; h = h.outer {
			v.out[h.node] = true // and those around one that is in out already are
		}
		if v.holder != nil {
			v.out[v.holder] = true
		}
	case *ast.For:
		if len(n.InitDecls) > 0 {
			return &holderFinder{out: v.out, naming: v.naming} // a scope already (LRM 12.7.1)
		}
	case *ast.Foreach:
		return &holderFinder{out: v.out, naming: v.naming}
	}
	return v
}

// holdersIn adds the nodes in n that hold enums (see enumHolders).
func (m *Model) holdersIn(n ast.Node) {
	if m.holders == nil {
		m.holders = map[ast.Node]bool{}
	}
	enumHolders(n, m.holders)
}

// outerPart is the part of d in which an enum belongs to the scope d is
// written in, or nil: all of d, unless d opens a scope.
func outerPart(d ast.Decl) ast.Node {
	switch n := d.(type) {
	case *ast.Function:
		return &n.ReturnType
	case *ast.Container, *ast.Class, *ast.Package, *ast.Task, *ast.Covergroup, *ast.PropertyDecl,
		*ast.SequenceDecl, *ast.Let, *ast.Clocking:
		return nil // declared in the scope they open
	case *ast.GenerateRegion, *ast.GenerateBlock, *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase:
		return nil // see genConstruct
	case *ast.Initial, *ast.Final, *ast.Always, *ast.AssertionItem:
		return nil // see stmtScanner
	case *ast.Checker, *ast.ExternContainer, *ast.Bind, *ast.Config, *ast.UDP:
		// The scope of a checker is not modelled, an extern declaration is read
		// in the module that takes it, and a bind in its target (LRM 23.11).
		return nil
	}
	return d
}

// declareEnums declares in s the members of the enums written in n, outside
// any part of it that is a scope for its own (see holderKind).
func (m *Model) declareEnums(s *Scope, n ast.Node) { m.declareEnumsFrom(s, s, n) }

// declareEnumsFrom is declareEnums for a part of the scope s from where the
// names of the scope from are seen too: the header of a loop generate (see
// HeaderScope).
func (m *Model) declareEnumsFrom(s, from *Scope, n ast.Node) {
	if m.inline {
		ast.Walk(&enumDeclarer{m, s, from}, n)
	}
}

type enumDeclarer struct {
	m       *Model
	s, from *Scope
}

func (v *enumDeclarer) Visit(n ast.Node) ast.Visitor {
	if e, ok := n.(*ast.Enum); ok {
		v.m.declareEnumFrom(v.s, v.from, e)
	}
	if in := v.m.holderScope(v.from, n); in != v.from {
		walkHolder(v, &enumDeclarer{v.m, in, in}, n)
		return nil
	}
	return v
}

// holderScope opens the scope of n in s if an enum is written directly in n
// (see holderKind), and is s otherwise. The tree may be walked twice where a
// declaration of a block is, which finds the scope made the first time.
func (m *Model) holderScope(s *Scope, n ast.Node) *Scope {
	if !m.holders[n] {
		return s
	}
	if in, ok := m.nodes[n]; ok {
		return in
	}
	kind, _ := holderKind(n)
	in := m.newScope(kind, "", s, n)
	in.held = true
	switch n := n.(type) {
	case *ast.Constraint:
		if n.Scope != "" {
			m.pending = append(m.pending, pendingMethod{in, n.Scope}) // "constraint C::c {...}" (LRM 18.5.1)
		}
	case *ast.Call:
		// The iterator is a name of the with clause (LRM 7.12), which a value
		// of the enum may be made of: "enum {A = $bits(item)}". It is the one
		// arrayMethodWith binds the clause with, so that it has its value.
		m.declare(in, SymLoopVar, iteratorNames(n)[0], n, nil)
	case *ast.ConstraintForeach:
		for _, name := range n.Vars {
			m.declare(in, SymLoopVar, name, n, nil)
		}
	case *ast.Let:
		for i := range n.Ports {
			m.declare(in, SymArg, n.Ports[i].Name, &n.Ports[i], nil)
		}
	case *ast.RandProduction:
		m.declareArgs(in, n.Args)
	case *ast.RandCode:
		m.declareAll(in, n.Decls)
	}
	return in
}

// enclosesNames reports whether what opens s brings names that the LRM does not
// say share one scope with an enum written directly inside: an iterator, a loop
// or pattern variable, or an argument of a let, property, sequence or production.
func enclosesNames(s *Scope) bool {
	switch s.Node.(type) {
	case *ast.Call, *ast.ConstraintForeach, *ast.Let, *ast.PropertyDecl, *ast.SequenceDecl, *ast.RandProduction,
		*ast.For, *ast.Foreach, *ast.If, *ast.Conditional, *ast.CaseItem:
		return true
	}
	return false
}

// shadowScope is the scope that the values of the enum e are read in, where e is
// declared in s, which enclosesNames is true of. It is from, unless a member has
// the name of something s brings, as in "with (item > $bits(enum {item}))". That
// is not reported, as no rule forbids it. The later values of e mean the
// member, which is declared in a scope for them, and all else the name of s.
func (m *Model) shadowScope(s, from *Scope, e *ast.Enum) *Scope {
	for i := range e.Members {
		for _, name := range e.Members[i].Names() {
			if prev, ok := s.syms[key(name)]; !ok || prev.Kind == SymEnumMember {
				continue
			}
			if in, ok := m.nodes[e]; ok {
				return in
			}
			in := m.newScope(ScopeBlock, "", from, e)
			in.held = true
			m.noteEnum(e, in)
			return in
		}
	}
	return from
}

// noteEnum records that the names in e are looked up from s.
func (m *Model) noteEnum(e *ast.Enum, s *Scope) {
	if m.enumsIn == nil {
		m.enumsIn = map[*ast.Enum]*Scope{}
	}
	m.enumsIn[e] = s
}

// enumScope is the scope the names in e, written in scope s, are looked up from.
func (m *Model) enumScope(s *Scope, e *ast.Enum) *Scope {
	if in, ok := m.enumsIn[e]; ok {
		return in
	}
	return s
}

// iteratorNames is the names of the iterator of the array method call e and of
// the method that gives its index: "find(x, i)", or "item" and "index" (LRM
// 7.12, 7.12.4).
func iteratorNames(e *ast.Call) [2]string {
	names := [2]string{"item", "index"}
	for i, a := range e.Args {
		if id, ok := a.(*ast.Ident); ok && i < len(names) {
			names[i] = id.Name
		}
	}
	return names
}

// iteratorType is the type of sym, the iterator of the array method call e or
// its index (see Model.indexOf), whose with clause is read in scope s (LRM
// 7.12.4).
func (b *binder) iteratorType(sym *Symbol, e *ast.Call, s *Scope) Type {
	f, ok := e.Func.(*ast.MemberSelect)
	if !ok || s.Parent == nil || b.depth > maxDepth {
		return Invalid
	}
	var t Type = Invalid
	b.depth++
	b.withScope(s.Parent, func() {
		if be := b.bindSelf(f.X); be != nil {
			if elem, index, ok := arrayElemIndex(be.Type()); ok {
				if t = elem; s.syms[key(sym.Name)] != sym {
					t = index
				}
			}
		}
	})
	b.depth--
	return t
}

// within is the scope the inside of n, written in s, is read in.
func (m *Model) within(s *Scope, n ast.Node) *Scope {
	if in, ok := m.nodes[n]; ok {
		return in
	}
	return s
}

// unitEnums calls f for each enum whose members d, written in a compilation
// unit, declares there.
func unitEnums(d ast.Decl, f func(*ast.Enum)) {
	part := outerPart(d)
	if part == nil {
		return
	}
	ast.Inspect(part, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Enum:
			f(n)
		}
		_, holds := holderKind(n)
		return !holds
	})
}

// enumNames adds to ignore the members of the enums declared directly in the
// scope n opens: names a check that reads n from outside that scope must know.
func (m *Model) enumNames(n ast.Node, ignore map[string]bool) {
	if s, ok := m.nodes[n]; ok {
		for _, sym := range s.order {
			if sym.Kind == SymEnumMember {
				ignore[ident.Canon(sym.Name)] = true
			}
		}
	}
}
