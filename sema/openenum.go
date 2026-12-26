package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
)

// An enum is judged (LRM 6.19: its base type, and values that fit it and
// differ) with what each instance of the design element it is in, or each
// specialization of the class, gives the parameters and genvars it rests on. So
// two passes share the work. checkEnums judges once, where the enum is written,
// what rests on none of them; the elaborator asks OpenEnums for the rest and
// has Instance.CheckDeclaration judge it, for all kinds of element alike.
//
// An enum in the default of a parameter is judged where that default is in use:
// where the parameter is not overridden, or a member of the enum is named. The
// LRM says that a parameter may have a default and that an instance may override
// its value (LRM 6.20), and not whether what is declared in a default that is
// not used must be right for that instance. That it is left alone is this
// tool's choice; slang reports it.

// EnumDecl is an enum and the scope its base type and values are read in.
type EnumDecl struct {
	Scope *Scope
	Enum  *ast.Enum
}

// openEnum is what of an enum rests on what an instance or specialization
// decides: the values of the members in values, by index, and the base type if
// base is set, and with it whether any value fits.
type openEnum struct {
	values map[int]bool
	base   bool
}

func (o *openEnum) any() bool { return o.base || len(o.values) > 0 }

var closedEnum = &openEnum{}

// enumOwner is the innermost scope around s whose instances or specializations
// have values of their own, nil if there is none. The scope of a loop generate
// header is none: the header is elaborated with what is around the loop.
func enumOwner(s *Scope) *Scope {
	for ; s != nil; s = s.Parent {
		if _, loop := s.Node.(*ast.GenerateFor); !loop && givesValues(s) {
			return s
		}
	}
	return nil
}

// noteOpenEnum adds e, declared in s and read from from, to the enums of the
// owner of s, unless its text shows that nothing in it can rest on a parameter.
func (m *Model) noteOpenEnum(s, from *Scope, e *ast.Enum) {
	if literalEnum(e) {
		return
	}
	if owner := enumOwner(s); owner != nil {
		if m.ownEnums == nil {
			m.ownEnums = map[*Scope][]EnumDecl{}
		}
		m.ownEnums[owner] = append(m.ownEnums[owner], EnumDecl{from, e})
	}
}

// openEnum finds what of the enum e, written in scope s, is not decided where
// it is written. It is the same for everyone who asks, so it is kept without a
// claim.
func (m *Model) openEnum(s *Scope, e *ast.Enum) *openEnum {
	if literalEnum(e) {
		return closedEnum
	}
	if o, ok := m.openEnums.Load(e); ok {
		return o.(*openEnum)
	}
	if in, ok := m.enumsIn[e]; ok {
		s = in
	}
	open := closedEnum
	if owner := enumOwner(s); owner != nil {
		rests := func(n ast.Node) bool {
			w := dependWalk{m: m, from: s, seen: map[*Symbol]bool{}, final: true}
			w.walk(s, n)
			w.run()
			return len(w.params) > 0 || w.away && owner.Kind != ScopeClass
		}
		open = &openEnum{base: rests(&e.BaseType)}
		for i := range e.Members {
			x := e.Members[i].ValueExpr
			if x == nil {
				continue
			}
			if _, ok := unparen(x).(*ast.Literal); !ok && rests(x) {
				if open.values == nil {
					open.values = map[int]bool{}
				}
				open.values[i] = true
			}
		}
	}
	o, _ := m.openEnums.LoadOrStore(e, open)
	return o.(*openEnum)
}

// OpenEnums is the enums of the design element, generate block or class with
// parameters whose scope is s that each instance or specialization of it has to
// judge (see Instance.CheckDeclaration). Most have none.
func (m *Model) OpenEnums(s *Scope) []EnumDecl {
	var out []EnumDecl
	for _, en := range m.ownEnums[s] {
		if m.openEnum(en.Scope, en.Enum).any() {
			out = append(out, en)
		}
	}
	return out
}

// SpecializedEnums is OpenEnums of each class with parameters that has any.
func (m *Model) SpecializedEnums() map[*ast.Class][]EnumDecl {
	var out map[*ast.Class][]EnumDecl
	for cs := range m.bases {
		decl, ok := cs.nodeClass()
		if !ok || len(decl.Params) == 0 {
			continue
		}
		if open := m.OpenEnums(cs); len(open) > 0 {
			if out == nil {
				out = map[*ast.Class][]EnumDecl{}
			}
			out[decl] = open
		}
	}
	return out
}

// DefaultWith is the parameter of the design element or class with scope s that
// has the enum e in its default, nil if e is anywhere else.
func (s *Scope) DefaultWith(e *ast.Enum) *Symbol {
	for _, sym := range s.order {
		p, ok := sym.declParam()
		if !ok || p.DefaultExpr == nil || ParamIsLocal(sym) {
			continue
		}
		in := false
		ast.Inspect(p.DefaultExpr, func(n ast.Node) bool {
			in = in || n == ast.Node(e)
			return !in
		})
		if in {
			return sym
		}
	}
	return nil
}

// NamesMember reports whether the text of the design element or class with
// scope s names a member of the enum e, other than in the default of p, where e
// is written.
func (m *Model) NamesMember(s *Scope, p *Symbol, e *ast.Enum) bool {
	if s == nil || s.Node == nil {
		return false
	}
	var own ast.Expr
	if d, ok := p.declParam(); ok {
		own = d.DefaultExpr
	}
	found := false
	is := func(sym *Symbol) { found = found || sym != nil && sym.Owner == ast.Node(e) }
	var walk func(in *Scope, root ast.Node)
	walk = func(in *Scope, root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			if n == nil || found {
				return !found
			}
			if x, ok := n.(ast.Expr); ok && x == own {
				return false
			}
			if inner := m.within(in, n); inner != in && n != root {
				walk(inner, n)
				return false
			}
			switch x := n.(type) {
			case *ast.Ident:
				is(in.valueAt(x.Name, x.Pos()))
			case *ast.ScopedName:
				// "C::A" in C is of the specialization itself (LRM 8.25.1).
				if _, other := x.Scope.(*ast.ParameterizedName); other {
					break
				}
				if path, ok := scopedPath(x); ok {
					is(in.LookupQualifiedAt(path, x.Pos()).Symbol)
				}
			}
			return !found
		})
	}
	walk(s, s.Node)
	return found
}

// Overrides reports whether the reference that made the specialization t gave
// the parameter p of its class a value, rather than leave it the default. That
// is no part of the type: "C#()" and "C#(5)" of "int P = 5" are one (LRM 8.25).
func (t *Class) Overrides(p *Symbol) bool {
	decl, ok := t.scope.nodeClass()
	if !ok {
		return false
	}
	i := 0
	for k := range decl.Params {
		q := &decl.Params[k]
		if q.IsLocal {
			continue
		}
		if q == p.Decl {
			// ".P()" names P and leaves it the default (LRM 23.10.2.2).
			return slices.ContainsFunc(t.overrides, func(po ast.ParamOverride) bool {
				return po.ValueExpr != nil && canonName(po.Name) == canonName(q.Name)
			}) || i < len(t.overrides) && t.overrides[i].Name == ""
		}
		i++
	}
	return false
}
