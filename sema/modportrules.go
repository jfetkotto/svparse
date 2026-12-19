package sema

import (
	"fmt"
	"github.com/jfetkotto/svparse/v2/internal/ident"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// throughModport finds the modport that member access on x goes through: x
// is an interface port or virtual interface (or an element of an array of
// them) whose type selects a modport. It returns the modport and the scope of
// its interface, or nil.
func (m *Model) throughModport(s *Scope, x ast.Expr) (*ast.Modport, *Scope) {
	for {
		ix, ok := unparen(x).(*ast.Index)
		if !ok {
			break
		}
		x = ix.X
	}
	id, ok := unparen(x).(*ast.Ident)
	if !ok || s == nil {
		return nil, nil
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil || sym.Kind != SymPort && sym.Kind != SymVariable && sym.Kind != SymArg {
		return nil, nil
	}
	bx, _ := m.Query(s, id)
	if bx == nil {
		return nil, nil
	}
	t := Resolve(bx.Type())
	for a, ok := t.(*UnpackedArray); ok; a, ok = t.(*UnpackedArray) {
		t = Resolve(a.Elem)
	}
	vi, ok := t.(*VirtualInterface)
	if !ok || vi.Modport == "" {
		return nil, nil
	}
	def, ok := m.comp.Lookup(vi.Interface)
	if !ok {
		return nil, nil
	}
	ds, ok := m.DefinitionScope(def)
	if !ok {
		return nil, nil
	}
	msym, ok := ds.Own(vi.Modport)
	if !ok {
		return nil, nil
	}
	mp, ok := msym.Decl.(*ast.Modport)
	if !ok {
		return nil, nil
	}
	return mp, ds
}

// modportDirection is how modport mp lists name: its direction for a plain
// port, DirUnspecified for a subroutine, clocking block or expression port,
// and listed false when it does not list it.
func modportDirection(mp *ast.Modport, name string) (dir ast.Direction, listed bool) {
	for _, p := range mp.Ports {
		if ident.Same(p.Name, name) {
			return p.Direction, true
		}
	}
	for _, o := range mp.Others {
		if ident.Same(o.Name, name) {
			return o.Direction, true
		}
	}
	return ast.DirUnspecified, false
}

// modportMember checks "p.member" where p is seen through a modport: only
// what the modport lists can be reached that way (LRM 25.5). Parameters and
// types of the interface are not objects a modport lists, and stay reachable.
func (m *Model) modportMember(set *diag.Set, s *Scope, e *ast.MemberSelect) {
	mp, ds := m.throughModport(s, e.X)
	if mp == nil {
		return
	}
	sym, ok := ds.Own(e.Member)
	if !ok {
		return // an unknown member is reported where it is bound
	}
	switch sym.Kind {
	case SymParameter, SymTypeParam, SymTypedef, SymModport:
		return
	}
	if _, listed := modportDirection(mp, e.Member); !listed {
		set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "25.5", Severity: diag.Error, Range: e.Pos(),
			Message: fmt.Sprintf("%q is not listed in modport %s, so it cannot be reached through it", e.Member, mp.Name)})
	}
}

// modportWrite checks an assignment target "p.member" seen through a modport:
// a member the modport lists as an input is read only there (LRM 25.5).
func (m *Model) modportWrite(set *diag.Set, s *Scope, lhs ast.Expr) {
	for {
		switch x := unparen(lhs).(type) {
		case *ast.Index:
			lhs = x.X
			continue
		case *ast.RangeSelect:
			lhs = x.X
			continue
		case *ast.MemberSelect:
			if mp, _ := m.throughModport(s, x.X); mp != nil {
				if dir, listed := modportDirection(mp, x.Member); listed && dir == ast.DirInput {
					set.Add(diag.Diagnostic{Code: diag.CodeAssignToInput, Clause: "25.5", Severity: diag.Error, Range: x.Pos(),
						Message: fmt.Sprintf("%q is an input of modport %s and cannot be written through it", x.Member, mp.Name)})
				}
				return // whether it is listed at all is checked with every name (valueNames)
			}
			lhs = x.X
			continue
		}
		return
	}
}

// rootSelect is the member access nearest the start of a chain: "b.x" of
// "b.x.y[0].z", or nil when the chain starts with no plain member access.
func rootSelect(e ast.Expr) *ast.MemberSelect {
	var last *ast.MemberSelect
	for {
		switch x := unparen(e).(type) {
		case *ast.MemberSelect:
			last, e = x, x.X
		case *ast.Index:
			e = x.X
		case *ast.RangeSelect:
			e = x.X
		default:
			return last
		}
	}
}
