package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
)

// An enum is judged (LRM 6.19: its base type, and values that fit it and
// differ) with what each instance of the design element it is in, or each
// specialization of the class, gives the parameters and genvars it rests on. So
// two passes share the work. checkEnums judges once, where the enum is written,
// what rests on none of them; the elaborator asks OpenEnums for the rest and
// has Instance.CheckDeclaration judge it, for all kinds of element alike.
//
// It makes no difference where the enum is written. One in the default of a
// parameter is judged also where an override replaces the default: LRM 6.19 has
// no exception for it, and its members are names of the instance all the same.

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
	s = m.enumScope(s, e)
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
