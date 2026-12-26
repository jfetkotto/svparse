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

// notedEnum is an enum declared in a scope.
type notedEnum struct {
	in *Scope
	EnumDecl
}

// noteOpenEnum notes that e is declared in s and read from from, unless its text
// shows that nothing in it can rest on a parameter.
func (m *Model) noteOpenEnum(s, from *Scope, e *ast.Enum) {
	if !literalEnum(e) {
		m.noted = append(m.noted, notedEnum{s, EnumDecl{from, e}})
	}
}

// ownNotedEnums gives each enum noted to the owner of its scope. What a class
// has out of its block is inside it only once resolvePending has run (LRM 8.24).
func (m *Model) ownNotedEnums() {
	for _, n := range m.noted {
		if owner := enumOwner(n.in); owner != nil {
			if m.ownEnums == nil {
				m.ownEnums = map[*Scope][]EnumDecl{}
			}
			m.ownEnums[owner] = append(m.ownEnums[owner], n.EnumDecl)
		}
	}
	m.noted = nil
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
		open = m.findOpen(s, owner, e)
	}
	o, _ := m.openEnums.LoadOrStore(e, open)
	return o.(*openEnum)
}

// findOpen is openEnum for an enum whose names are looked up from s, with the
// given owner. It goes through the members once: what a value takes from an
// earlier member is what was found for that one, and what it takes from another
// declaration is worked out once for all the values that name it.
func (m *Model) findOpen(s, owner *Scope, e *ast.Enum) *openEnum {
	places := m.placesIn(e)
	// rests is whether the value of each member rests on what an instance gives.
	rests := make([]bool, len(e.Members))
	decided := func(w *dependWalk) bool { return len(w.params) == 0 && (!w.away || owner.Kind == ScopeClass) }
	found := map[any]bool{}
	names := func(n ast.Node) bool {
		w := dependWalk{m: m, from: s, seen: map[*Symbol]bool{}, final: true}
		w.walk(s, n)
		open := !decided(&w)
		for _, sym := range w.todo {
			if open {
				break
			}
			var k any = sym
			if of, ok := sym.Owner.(*ast.Enum); ok && sym.Kind == SymEnumMember {
				if of == e {
					open = rests[places[sym.Decl]]
					continue
				}
				k = of // they all rest on what their enum does
			}
			is, ok := found[k]
			if !ok {
				on := dependWalk{m: m, from: s, seen: map[*Symbol]bool{sym: true}, todo: []*Symbol{sym}, final: true}
				on.run()
				is = !decided(&on)
				found[k] = is
			}
			open = is
		}
		return open
	}
	open := &openEnum{base: names(&e.BaseType)}
	for i := range e.Members {
		x := e.Members[i].ValueExpr
		if x == nil {
			rests[i] = i > 0 && rests[i-1] // one more than it
			continue
		}
		if _, ok := unparen(x).(*ast.Literal); !ok && names(x) {
			rests[i] = true
			if open.values == nil {
				open.values = map[int]bool{}
			}
			open.values[i] = true
		}
	}
	return open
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
