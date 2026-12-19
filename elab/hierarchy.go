package elab

import (
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A name that leads into another instance ("u.sig", "top.cfg", "g.sig" from
// below g) has the type the parameters of the instance it reaches give it, not
// those of the module's declaration (LRM 23.6, 23.8). Only the elaborated
// design knows which instance that is.

// setHierarchy gives every node's environment its sema.Env.Hierarchy. It runs
// once the whole tree is there: a name may reach anywhere in it. The same walk
// notes what freeze has to do, which it returns.
func (e *elaborator) setHierarchy(d *Design) *freezer {
	f := &freezer{e: e, ifcs: map[*sema.Scope][]*sema.Symbol{}}
	d.Walk(func(n *Node) bool {
		if n.Env != nil {
			n.Env.Hierarchy = e.hierarchyLookup(n)
			n.Env.Missing = e.hierarchyMissing(n)
		}
		f.note(n)
		return true
	})
	return f
}

func (e *elaborator) hierarchyLookup(n *Node) func([]string) (*sema.Symbol, []string, *sema.Env, bool) {
	return func(path []string) (*sema.Symbol, []string, *sema.Env, bool) {
		at, i := startOfPath(n, path[0]), 1
		if path[0] == "$root" && len(path) > 1 {
			top := n
			for top.Parent != nil {
				top = top.Parent
			}
			if !ident.SamePath(top.Name, path[1]) {
				return nil, nil, nil, false // another top, which n cannot see from here
			}
			at, i = top, 2
		}
		if at == nil {
			return nil, nil, nil, false
		}
		for ; i < len(path)-1; i++ {
			next := childNamed(at, path[i])
			if next == nil {
				break
			}
			at = next
		}
		if i >= len(path) || at.Scope == nil || at.Env == nil {
			return nil, nil, nil, false
		}
		sym, ok := at.Scope.Own(path[i])
		if !ok {
			return nil, nil, nil, false
		}
		// An environment of the caller's own: an Env is not safe to share, and
		// the nodes' may be read by several queries at once.
		env := e.newEnv(at.Env.Params, at.Env.Genvars, at.Env.Types)
		env.Instance, env.Interface, env.Block, env.Hierarchy = instanceEnv(at.Env), at.Env.Interface, at.Env.Block, at.Env.Hierarchy
		env.Definition = at.Env.Definition
		return sym, path[i+1:], env, true
	}
}

// startOfPath is the node that the first component of a hierarchical name used
// in n means, searching upward (LRM 23.8), or nil.
func startOfPath(n *Node, name string) *Node {
	for at := n; at != nil; at = at.Parent {
		if c := childNamed(at, name); c != nil {
			return c
		}
		if at.Kind == KindInstance && (ident.SamePath(at.Name, name) || at.Def != nil && ident.Same(at.Def.Name, name)) {
			return at
		}
		if at.Scope != nil {
			if sym, ok := at.Scope.Own(name); ok && sym.Kind != sema.SymInstance {
				return nil // a declaration, not a place in the hierarchy
			}
		}
	}
	return nil
}

// childNamed is the instance or block called name directly inside n, "u[1]"
// for an element of an array or an iteration of a loop.
func childNamed(n *Node, name string) *Node {
	for _, c := range n.Children {
		if ident.SamePath(c.Name, name) {
			return c
		}
	}
	return nil
}

// hierarchyMissing says whether a name leads into the design, to a place that
// lacks what it then names: "top.nosuch".
func (e *elaborator) hierarchyMissing(n *Node) func([]string) bool {
	return func(path []string) bool {
		if len(path) < 2 || path[0] == "$root" {
			return false
		}
		at, i := startOfPath(n, path[0]), 1
		if at == nil || at.Scope == nil {
			return false
		}
		for ; i < len(path)-1; i++ {
			next := childNamed(at, path[i])
			if next == nil {
				break
			}
			at = next
		}
		if at.Scope == nil {
			return false
		}
		_, ok := at.Scope.Own(path[i])
		return !ok
	}
}
