package sema

import "github.com/jfetkotto/svparse/v2/ast"

// MemberSymbol returns the symbol the member of e names, as seen from scope s:
// a class or interface member (LRM 8.5, 25.9) or the last component of a
// hierarchical name through instances and blocks (LRM 23.6). It is nil for a
// struct or union member, which is not a symbol, and when the name does not
// resolve. known tells the two apart: it is true when the member was resolved
// (to a symbol, or to a field of a struct or union) and false when the model
// could not say what the select names, as when the type on its left is not
// known.
//
// Binding e does not leave a trace in the model: an upward reference it
// notices (LRM 23.8) is not recorded, so asking for the symbol of every
// member select in a design does not change what elaboration checks.
func (m *Model) MemberSymbol(s *Scope, e *ast.MemberSelect) (sym *Symbol, known bool) {
	if s == nil || e == nil {
		return nil, false
	}
	saved := m.upward
	m.upward = nil
	be, _ := m.Bind(s, e)
	m.upward = saved
	switch n := be.(type) {
	case *BMember:
		return n.Sym, n.Sym != nil || !IsInvalid(n.Type())
	case *BName:
		return n.Sym, n.Sym != nil
	}
	return nil, false
}
