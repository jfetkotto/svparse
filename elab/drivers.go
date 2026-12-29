package elab

import (
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkDrivers reports the variables and uwire nets with drivers that the LRM
// does not allow together (LRM 6.5, 9.2.2), as far as that rests on what the
// instances give the parameters (LRM 23.10), on which generate blocks there are
// (LRM 27.4, 27.5) and on which nested modules have an instance (LRM 23.4).
// CheckStatements reports the others.
//
// A variable is one of the instance or generate block that declares it, so what
// writes it is gathered for each of those: two iterations of a loop have a
// variable each. Those that would find the same are judged once.
func (e *elaborator) checkDrivers(d *Design) {
	dr := e.model.Drivers(e.cancelled)
	if dr == nil {
		return
	}
	type home struct {
		at     *Node // nil for what is declared in no design element
		same   bool  // as one before it
		places []sema.DriverPlace
	}
	outside := &home{}
	homes := map[*Node]*home{}
	var order []*home
	judged := map[string]bool{}
	var keyer Keyer
	d.Walk(func(n *Node) bool {
		if e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		if dr.Declares(n.Scope) {
			h := &home{at: n}
			if dr.ByValues(n.Scope) {
				if key := keyer.Key(n); key != "" {
					h.same = judged[key]
					judged[key] = true
				}
			}
			homes[n] = h
			order = append(order, h)
		}
		for _, s := range dr.Homes(n.Scope) {
			h := outside
			if s != nil {
				at := n
				for at != nil && at.Scope != s {
					at = around(at)
				}
				h = homes[at]
			}
			if h != nil && !h.same {
				h.places = append(h.places, sema.DriverPlace{Scope: n.Scope, Env: n.Env})
			}
		}
		return true
	})
	for _, h := range append(order, outside) {
		if e.cancelled() {
			return
		}
		var s *sema.Scope
		if h.at != nil {
			s = h.at.Scope
		}
		if len(h.places) > 0 {
			e.addAll(dr.Conflicts(s, h.places))
		}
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
