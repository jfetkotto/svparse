package elab

import (
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A name that leads into another instance ("u.sig", "top.cfg", "g.sig" from
// below g) has the type the parameters of the instance it reaches give it, not
// those of the module's declaration (LRM 23.6, 23.8). Only the elaborated
// design knows which instance that is.

// setHierarchy gives every node's environment its sema.Env.Hierarchy and
// Subroutines. It runs once the whole tree is there: a name may reach anywhere
// in it. The same walk
// notes what freeze has to do, which it returns.
func (e *elaborator) setHierarchy(d *Design) *freezer {
	f := &freezer{e: e, ifcs: map[*sema.Scope][]*sema.Symbol{}}
	d.Walk(func(n *Node) bool {
		if n.Env != nil {
			n.Env.Hierarchy = e.hierarchyLookup(n)
			n.Env.Subroutines = (*subroutines)(n)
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
		env.Subroutines = at.Env.Subroutines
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

// withinInstance reports whether the hierarchical name path, used in n, stays
// in the instance n belongs to: it starts at one of its generate blocks, or
// at the instance itself named by its definition's name, and reaches only its
// blocks. Such a name is decided by the body and its parameters, which a
// specialization key says; any other depends on the rest of the design (LRM
// 23.6, 23.8). That includes a name that starts with the instance's own
// name, which is not part of the key: from another instance of the same
// body, the upward search finds whatever has that name around it (LRM 23.8).
func withinInstance(n *Node, path []string) bool {
	own := owningInstance(n)
	at := startOfPath(n, path[0])
	if at == own && (own.Def == nil || !ident.Same(own.Def.Name, path[0]) || lacks(own, path[1:])) {
		return false // looked for above then, see hierarchyMissing
	}
	for i := 1; at != nil; i++ {
		if owningInstance(at) != own {
			return false
		}
		if i >= len(path)-1 {
			return true
		}
		next := childNamed(at, path[i])
		if next == nil {
			return true // a member of the place reached, or missing from it
		}
		at = next
	}
	return false
}

// owningInstance is n, or the instance whose generate block n is.
func owningInstance(n *Node) *Node {
	for n.Kind == KindBlock && n.Parent != nil {
		n = n.Parent
	}
	return n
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
// lacks what it then names: "top.nosuch". A place in the instance n is in is the one
// meant (LRM 23.8 step a). One above, or that instance by its own name, is passed over
// if it lacks what is named, and the search goes on further up (steps b and c).
func (e *elaborator) hierarchyMissing(n *Node) func([]string) bool {
	return func(path []string) bool {
		if len(path) < 2 || path[0] == "$root" {
			return false
		}
		found, inside := false, true
		for at := n; at != nil; at = at.Parent {
			c := childNamed(at, path[0])
			if c == nil && at.Kind == KindInstance && (ident.SamePath(at.Name, path[0]) || at.Def != nil && ident.Same(at.Def.Name, path[0])) {
				c = at
			}
			if c != nil {
				if !lacks(c, path[1:]) {
					return false
				}
				if found = true; inside && c != at {
					return true
				}
			} else if at.Scope != nil {
				if sym, ok := at.Scope.Own(path[0]); ok && sym.Kind != sema.SymInstance {
					// A declaration, not a place in the hierarchy.
					return !found && !e.topHas(n, path) && namesNoInstance(n, path[0])
				}
			}
			inside = inside && at.Kind == KindBlock
		}
		return !e.topHas(n, path) && (found || namesNoInstance(n, path[0]))
	}
}

// topHas reports whether the hierarchical name path may lead into the top-level module
// called path[0], the last place looked at (LRM 23.8, 23.9), also where nothing was
// elaborated of it. One that n, where the path is used, is inside of was passed over.
func (e *elaborator) topHas(n *Node, path []string) bool {
	def := e.lookupQuiet(path[0])
	if def == nil {
		return false
	}
	for at := n; at != nil; at = at.Parent {
		if at.Kind == KindInstance && at.Def == def {
			return false
		}
	}
	s, ok := e.model.DefinitionScope(def)
	if !ok || e.boundAs[ident.Canon(path[1])] {
		return true // maybe bound into it (LRM 23.11)
	}
	_, ok = s.Own(path[1])
	return ok
}

// lacks reports whether at is a place that is known and has nothing that path, the
// rest of a hierarchical name, names.
func lacks(at *Node, path []string) bool {
	if at.Scope == nil {
		return false
	}
	i := 0
	for ; i < len(path)-1; i++ {
		next := childNamed(at, path[i])
		if next == nil {
			break
		}
		at = next
	}
	if at.Scope == nil || len(path) == 0 {
		return false
	}
	_, ok := at.Scope.Own(path[i])
	return !ok
}

// namesNoInstance reports whether name, the start of a hierarchical name used in
// n, is that of a nested module, program or interface declared around n of which no instance
// has that name: such a name finds an instance above by the name of its module
// (LRM 23.8), and one beside or below only by the name of the instance, which is
// the module's for an implicit one alone (LRM 23.4), which an interface never has
// (LRM 25.3).
func namesNoInstance(n *Node, name string) bool {
	declared := false
	for at := n; at != nil; at = at.Parent {
		if childNamed(at, name) != nil || at.Kind == KindInstance && (ident.SamePath(at.Name, name) || at.Def != nil && ident.Same(at.Def.Name, name)) {
			return false
		}
		if at.Scope == nil {
			continue
		}
		// Above the module's own name, a task or named block of it may be meant.
		if sym, ok := at.Scope.Own(name); ok {
			if sym.Kind != sema.SymModule && sym.Kind != sema.SymProgram && sym.Kind != sema.SymInterface {
				return false
			}
			declared = true
		}
	}
	return declared
}
