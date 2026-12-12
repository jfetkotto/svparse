package sema

import "iter"

// Genvars is the values the generate loops around a place give their genvars
// (LRM 27.4), innermost first. A chain, not a map: each loop iteration adds
// one value in front of what encloses it and shares the rest, where a map
// would copy every outer value into each nested block. Never changed once
// built; With makes a new head.
type Genvars struct {
	Sym   *Symbol
	Value Const
	Outer *Genvars
}

// With is g with sym given v, in front of what g already gives.
func (g *Genvars) With(sym *Symbol, v Const) *Genvars {
	return &Genvars{Sym: sym, Value: v, Outer: g}
}

// Lookup is the value g gives sym, the innermost if several do.
func (g *Genvars) Lookup(sym *Symbol) (Const, bool) {
	for ; g != nil; g = g.Outer {
		if g.Sym == sym {
			return g.Value, true
		}
	}
	return Const{}, false
}

// All yields each symbol g gives a value, once, with its innermost value.
func (g *Genvars) All() iter.Seq2[*Symbol, Const] {
	return func(yield func(*Symbol, Const) bool) {
		for at := g; at != nil; at = at.Outer {
			if g.shadowed(at) {
				continue
			}
			if !yield(at.Sym, at.Value) {
				return
			}
		}
	}
}

// shadowed reports whether a link before at gives at's symbol a value.
func (g *Genvars) shadowed(at *Genvars) bool {
	for p := g; p != at; p = p.Outer {
		if p.Sym == at.Sym {
			return true
		}
	}
	return false
}

// Len is how many symbols g gives a value.
func (g *Genvars) Len() int {
	n := 0
	for range g.All() {
		n++
	}
	return n
}
