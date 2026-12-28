package elab

import (
	"encoding/binary"
	"slices"

	"github.com/jfetkotto/svparse/v2/sema"
)

// checkNestedDrivers reports the variables that a nested module writes from
// inside and something else drives too (LRM 6.5), where only elaboration tells
// whether the module has an instance (LRM 23.4). A variable is one of the instance
// or generate block that declares it, so what is under each of those is judged by
// itself: two iterations of a loop have a variable each (LRM 27.4).
func (e *elaborator) checkNestedDrivers(d *Design) {
	nd := e.model.NestedDrivers(e.cancelled)
	if nd == nil {
		return
	}
	// The scopes by number, and the numbers of those that have an instance or a
	// generated block under each node that declares such a variable.
	ids := map[*sema.Scope]uint32{}
	under := map[*Node][]uint32{}
	var order []*Node
	add := func(o *Node, id uint32) {
		have, ok := under[o]
		if !ok {
			order = append(order, o)
		}
		if len(have) == 0 || have[len(have)-1] != id {
			under[o] = append(have, id)
		}
	}
	outside := nd.Has(nil)
	d.Walk(func(n *Node) bool {
		if e.cancelled() {
			return false
		}
		if n.Scope == nil {
			return true
		}
		id, ok := ids[n.Scope]
		if !ok {
			id = uint32(len(ids))
			ids[n.Scope] = id
			if outside {
				add(nil, id) // once for each scope: the whole design is one place
			}
		}
		for o := around(n); o != nil; o = around(o) {
			if nd.Has(o.Scope) {
				add(o, id)
			}
		}
		return true
	})
	seen := map[string]bool{}
	var key []byte
	for _, o := range order {
		if e.cancelled() {
			return
		}
		var home *sema.Scope
		key = key[:0]
		if o != nil {
			home = o.Scope
			key = binary.LittleEndian.AppendUint32(key, ids[home])
		}
		here := under[o]
		slices.Sort(here)
		here = slices.Compact(here)
		for _, id := range here {
			key = binary.LittleEndian.AppendUint32(key, id)
		}
		if seen[string(key)] {
			continue
		}
		seen[string(key)] = true
		e.addAll(nd.Conflicts(home, func(s *sema.Scope) bool {
			id, ok := ids[s]
			if !ok {
				return false
			}
			_, ok = slices.BinarySearch(here, id)
			return ok
		}))
	}
}

// around is the node whose names n sees: that of the enclosing block or instance
// for a generate block, that of the declaration of the module for an instance.
func around(n *Node) *Node {
	if n.Kind == KindBlock {
		return n.Parent
	}
	return outerNode(n)
}
