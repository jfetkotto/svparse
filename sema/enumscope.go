package sema

import (
	"slices"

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

// enumHolders adds to out the nodes of holderKind in n that hold an enum
// directly, and so open a scope.
func enumHolders(n ast.Node, out map[ast.Node]bool) {
	ast.Walk(&holderFinder{out: out}, n)
}

type holderFinder struct {
	out    map[ast.Node]bool
	holder ast.Node
}

func (v *holderFinder) Visit(n ast.Node) ast.Visitor {
	if _, ok := holderKind(n); ok {
		walkHolder(v, &holderFinder{v.out, n}, n)
		return nil
	}
	switch n := n.(type) {
	case *ast.Enum:
		if v.holder != nil {
			v.out[v.holder] = true
		}
	case *ast.For:
		if len(n.InitDecls) > 0 {
			return &holderFinder{out: v.out} // a scope already (LRM 12.7.1)
		}
	case *ast.Foreach:
		return &holderFinder{out: v.out}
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
		// of the enum may be made of: "enum {A = $bits(item)}".
		name := "item"
		if len(n.Args) > 0 {
			if id, ok := n.Args[0].(*ast.Ident); ok {
				name = id.Name
			}
		}
		m.declare(in, SymLoopVar, name, n, nil)
	}
	return in
}

// noteEnum records that the names in e are looked up from s.
func (m *Model) noteEnum(e *ast.Enum, s *Scope) {
	if m.enumsIn == nil {
		m.enumsIn = map[*ast.Enum]*Scope{}
	}
	m.enumsIn[e] = s
}

// iteratorType is the type of the iterator of the array method call e, whose
// with clause is read in scope s (LRM 7.12.4).
func (b *binder) iteratorType(e *ast.Call, s *Scope) Type {
	f, ok := e.Func.(*ast.MemberSelect)
	if !ok || s.Parent == nil || b.depth > maxDepth {
		return Invalid
	}
	var t Type = Invalid
	b.depth++
	b.withScope(s.Parent, func() {
		if be := b.bindSelf(f.X); be != nil {
			if elem, _, ok := arrayElemIndex(be.Type()); ok {
				t = elem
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

// HeaderEnum is an enum written in the parameters or ports of a design element,
// and the scope it is in.
type HeaderEnum struct {
	EnumDecl
	// Default is the parameter whose default value the enum is written in, nil
	// for one that is anywhere else: an instance that overrides the parameter
	// leaves the default unused (LRM 6.20.1), though it still declares the names.
	Default *ast.Parameter
}

// HeaderEnums is the enums written in the header of the design element that s
// is the scope of, whose rules an instance decides where they rest on its
// parameters (see Instance.CheckDeclaration). Nearly all have none.
func (m *Model) HeaderEnums(s *Scope) []HeaderEnum {
	if s == nil {
		return nil
	}
	return s.headerEnums
}

// noteHeaderEnums adds the enums in d, a parameter or port, to those of s; def
// is its default value, if d is a parameter with one.
func (m *Model) noteHeaderEnums(s *Scope, d ast.Decl, def ast.Expr) {
	if !m.inline {
		return
	}
	var walk func(s *Scope, root ast.Node, p *ast.Parameter)
	walk = func(s0 *Scope, root ast.Node, p *ast.Parameter) {
		ast.Inspect(root, func(n ast.Node) bool {
			if n == nil {
				return true
			}
			if x, ok := n.(ast.Expr); ok && def != nil && x == def && p == nil {
				walk(s0, n, d.(*ast.Parameter))
				return false
			}
			if in := m.within(s0, n); in != s0 && n != root {
				walk(in, n, p)
				return false
			}
			if e, ok := n.(*ast.Enum); ok {
				s.headerEnums = append(s.headerEnums, HeaderEnum{EnumDecl{s0, e}, p})
			}
			return true
		})
	}
	walk(s, d, nil)
}

// NamesMember reports whether the design element whose scope is s uses a member
// of the enum e, by its name.
func (m *Model) NamesMember(s *Scope, e *ast.Enum) bool {
	if s == nil || s.Node == nil {
		return false
	}
	found := false
	var walk func(s *Scope, root ast.Node)
	walk = func(s *Scope, root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			if n == nil || found {
				return !found
			}
			if in := m.within(s, n); in != s && n != root {
				walk(in, n)
				return false
			}
			if id, ok := n.(*ast.Ident); ok {
				if sym := s.valueAt(id.Name, id.Pos()); sym != nil && sym.Owner == ast.Node(e) {
					found = true
				}
			}
			return !found
		})
	}
	walk(s, s.Node)
	return found
}

// UsedBySpecialization reports whether the specialization c of the class whose
// scope is cs uses the enum e, written in that class. One in the default of a
// parameter is used if the parameter has that type or a member of the enum is
// named in the class: another value leaves the default unused (LRM 8.25).
func (m *Model) UsedBySpecialization(c *Class, cs *Scope, e *ast.Enum) bool {
	cl, ok := cs.nodeClass()
	if !ok {
		return true
	}
	for i := range cl.Params {
		def := cl.Params[i].DefaultExpr
		if def == nil {
			continue
		}
		in := false
		ast.Inspect(def, func(n ast.Node) bool {
			in = in || n == ast.Node(e)
			return !in
		})
		if !in {
			continue
		}
		_, types, _ := c.Specialization()
		if sym, ok := cs.Own(cl.Params[i].Name); ok && holdsEnum(types[sym], e, map[Type]bool{}) {
			return true
		}
		return m.NamesMember(cs, e)
	}
	return true
}

// holdsEnum reports whether t is the enum type e declares, or an array, struct
// or union with one in it.
func holdsEnum(t Type, e *ast.Enum, seen map[Type]bool) bool {
	r := Resolve(t)
	if r == nil || seen[r] {
		return false
	}
	seen[r] = true
	member := func(m Member) bool { return holdsEnum(m.Type, e, seen) }
	switch r := r.(type) {
	case *Enum:
		return r.decl == ast.Node(e)
	case *PackedArray:
		return holdsEnum(r.Elem, e, seen)
	case *UnpackedArray:
		return holdsEnum(r.Elem, e, seen)
	case *DynamicArray:
		return holdsEnum(r.Elem, e, seen)
	case *Queue:
		return holdsEnum(r.Elem, e, seen)
	case *AssocArray:
		return holdsEnum(r.Elem, e, seen) || holdsEnum(r.Index, e, seen)
	case *Struct:
		return slices.ContainsFunc(r.Members, member)
	case *Union:
		return slices.ContainsFunc(r.Members, member)
	}
	return false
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
