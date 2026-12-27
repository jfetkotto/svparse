package elab

import (
	"maps"

	"github.com/jfetkotto/svparse/v2/sema"
)

// A module, interface or program declared inside another (LRM 23.4) can use any
// name of the outer one, and means by it what it is in the outer instance: a
// parameter has the value that instance was given (LRM 23.10).

// outerNode is what is around the declaration of the module n is an instance
// of, or a generate block in one: the nearest instance above n whose definition
// declares it. It is nil for a module that is not nested.
func outerNode(n *Node) *Node {
	n = owningInstance(n)
	if n.Scope == nil || definitionOf(n.Scope.Parent) == nil {
		return nil
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Scope == n.Scope.Parent {
			return p
		}
	}
	return nil
}

// outerEnv is the environment of outerNode(n), for sema.Env.Outer.
func outerEnv(n *Node) *sema.Env {
	if out := outerNode(n); out != nil {
		return out.Env
	}
	return nil
}

// outerID is a number for what a nested module n is an instance of reads of the
// instance around it, the same for two outer instances only if they read the
// same; 0 if n's module is not nested. Comparing the numbers takes the place of
// comparing the outer parameters for every nested instance.
func (e *elaborator) outerID(n *Node) int {
	out := outerNode(n)
	if out == nil {
		return 0
	}
	if id, ok := e.outerIDs[out]; ok {
		return id
	}
	if e.outerIDs == nil {
		e.outerIDs, e.outers = map[*Node]int{}, map[uint64][]*Node{}
	}
	id := len(e.outerIDs) + 1
	if e.comparable(out) {
		h := hashOuter(out)
		found := false
		for _, o := range e.outers[h] {
			if found = e.sameOuter(o, out); found {
				id = e.outerIDs[o]
				break
			}
		}
		if !found {
			e.outers[h] = append(e.outers[h], out)
		}
	}
	e.outerIDs[out] = id
	return id
}

// comparable reports whether the environment of n says all that a module nested
// in it can read there. The interface instances connected to its ports do too,
// and a defparam (LRM 23.10.1) can change the instances in it.
func (e *elaborator) comparable(n *Node) bool {
	in := owningInstance(n)
	return n.Env != nil && !hasInterfacePort(in) && len(in.defparams) == 0 && len(n.defparams) == 0
}

func hashOuter(n *Node) uint64 {
	h := uint64(len(n.Env.Params))
	for _, v := range n.Env.Params {
		h += v.Hash()
	}
	for _, v := range n.Env.Genvars.All() {
		h += v.Hash()
	}
	for sym, t := range n.Env.Types {
		if !typeOfABlock(n, sym) {
			h += sema.Fingerprint(t)
		}
	}
	return h
}

func (e *elaborator) sameOuter(a, b *Node) bool {
	return a.Scope == b.Scope && sameEnv(ownEnv(a), ownEnv(b)) && maps.Equal(a.Env.Unset, b.Env.Unset) &&
		sameGenvars(a.Env.Genvars, b.Env.Genvars) && e.outerID(a) == e.outerID(b)
}

// ownEnv is the environment of n without the types of the blocks in it, which it
// has or not depending on how much of n is built.
func ownEnv(n *Node) *sema.Env {
	for sym := range n.Env.Types {
		if typeOfABlock(n, sym) {
			types := maps.Clone(n.Env.Types)
			maps.DeleteFunc(types, func(sym *sema.Symbol, _ sema.Type) bool { return typeOfABlock(n, sym) })
			return &sema.Env{Params: n.Env.Params, Types: types}
		}
	}
	return n.Env
}

func sameGenvars(a, b *sema.Genvars) bool {
	if a == b {
		return true
	}
	if a.Len() != b.Len() {
		return false
	}
	for sym, v := range a.All() {
		if w, ok := b.Lookup(sym); !ok || !v.Identical(w) {
			return false
		}
	}
	return true
}
