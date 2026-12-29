package elab

import (
	"sync"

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
	e.design, e.placed = d, sync.OnceValue(func() map[*sema.Definition]bool { return placedDefinitions(d) })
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
// in n means, searching upward (LRM 23.8), or nil. What a module declares comes before
// the module's own name.
func startOfPath(n *Node, name string) *Node {
	for at := n; at != nil; at = at.Parent {
		if c := childNamed(at, name); c != nil {
			return c
		}
		if declared(at, name) != nil {
			return nil // a declaration, not a place in the hierarchy
		}
		if at.isCalled(name) {
			return at
		}
	}
	return nil
}

// isCalled reports whether n is an instance that name, the start of a hierarchical
// name used inside it, is the name of, or of its module (LRM 23.8).
func (n *Node) isCalled(name string) bool {
	return n.Kind == KindInstance && (ident.SamePath(n.Name, name) || n.Def != nil && ident.Same(n.Def.Name, name))
}

// declared is what n itself declares as name, or nil. A nested module, program or
// interface is left out: its name alone is no scope of the hierarchy, only that of an
// instance is (LRM 23.4, 23.8), which is a node.
func declared(n *Node, name string) *sema.Symbol {
	if sym, ok := n.Scope.Own(name); ok && !isElement(sym) {
		return sym
	}
	return nil
}

func isElement(sym *sema.Symbol) bool {
	return sym.Kind == sema.SymModule || sym.Kind == sema.SymProgram || sym.Kind == sema.SymInterface
}

// withinInstance reports whether the hierarchical name path, used in n, stays
// in the instance n belongs to: it starts at one of its generate blocks, or
// at the instance itself named by its definition's name, and reaches only its
// blocks. Such a name is decided by the body and its parameters, which a
// specialization key says; any other depends on the rest of the design (LRM
// 23.6, 23.8). That includes a name that starts with the instance's own
// name, which is not part of the key: from another instance of the same
// body, the upward search finds whatever has that name around it (LRM 23.8).
func (e *elaborator) withinInstance(n *Node, path []string) bool {
	own := owningInstance(n)
	at := startOfPath(n, path[0])
	if at == own && (own.Def == nil || !ident.Same(own.Def.Name, path[0])) {
		return false
	}
	if at != nil {
		if lacks, _ := e.lacks(at, path[1:]); lacks {
			return false // may be looked for above then, see search
		}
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
// lacks what it then names: "top.nosuch".
func (e *elaborator) hierarchyMissing(n *Node) func([]string) bool {
	return func(path []string) bool {
		found, has := e.search(n, path)
		return found && !has
	}
}

// search looks for the hierarchical name path from n up: found says that some place
// has its first name, or that none can, and has that one of them may have the rest,
// also if that is not known. An instance or block inside the instance n is in is the
// one meant (LRM 23.8 step a). A place above, or that instance by its own name, is
// passed over if it lacks what is named, and the search goes on further up (steps b
// and c), to the top-level modules last (LRM 23.9). So is a named block, a subroutine
// or an implicit instance, though step a makes no difference between them: slang passes
// over every scope, and what it accepts here is not worth an error. The blocks and
// subroutines around the name come before all of these, see sema.Scope.StartsLocally.
func (e *elaborator) search(n *Node, path []string) (found, has bool) {
	if len(path) < 2 {
		return false, false
	}
	if path[0] == "$root" {
		if len(path) == 2 {
			return false, false
		}
		return e.searchTops(nil, path[1:])
	}
	inside := true
	for at := n; at != nil; at = at.Parent {
		if c := childNamed(at, path[0]); c != nil {
			lacks, block := e.lacks(c, path[1:])
			if !lacks {
				return true, true
			}
			if found = true; inside && !block && !at.implicitlyHas(path[0]) {
				return true, false
			}
		} else if at.Scope.HasLabel(path[0]) {
			return true, true
		} else if sym := declared(at, path[0]); sym != nil {
			if !sym.Lacks(path[1:]) {
				return true, true // also for an instance of an unknown module
			}
			found = true
		}
		if at.isCalled(path[0]) {
			if lacks, _ := e.lacks(at, path[1:]); !lacks {
				return true, true
			}
			found = true
		}
		inside = inside && at.Kind == KindBlock
	}
	top, has := e.searchTops(n, path)
	return found || top || namesNoInstance(n, path[0]), has
}

// implicitlyHas reports whether the instance called name in n is an implicit one, of a
// nested element of that name (LRM 23.4).
func (n *Node) implicitlyHas(name string) bool {
	sym, ok := n.Scope.Own(name)
	return ok && isElement(sym)
}

// searchTops is search among the top-level modules, for a path that begins with the
// name of one. A module that the design has instances of is none, so that its name
// leads nowhere if n, where the path is used, is in none of them. So does one that is
// instantiated only where nothing is elaborated, but it may also be a top that was not
// asked for, or one taken for instantiated because a nested element has its name.
func (e *elaborator) searchTops(n *Node, path []string) (found, has bool) {
	for _, top := range e.design.Tops {
		if ident.SamePath(top.Name, path[0]) {
			lacks, _ := e.lacks(top, path[1:])
			return true, !lacks
		}
	}
	def := e.lookupQuiet(path[0])
	if def == nil {
		return false, false
	}
	if e.placed()[def] || len(e.opts.Tops) == 0 && !e.comp.HasNested(path[0]) {
		return true, false
	}
	return n == nil, n == nil || e.topHas(path)
}

// topHas reports whether the hierarchical name path may lead into the top-level module
// called path[0], going by the source alone.
func (e *elaborator) topHas(path []string) bool {
	def := e.lookupQuiet(path[0])
	if def == nil {
		return false
	}
	s, ok := e.model.DefinitionScope(def)
	if !ok || e.isBound(path[1]) {
		return true // maybe bound into it (LRM 23.11)
	}
	_, ok = s.Own(path[1])
	return ok
}

// placedDefinitions are the definitions that d has instances of.
func placedDefinitions(d *Design) map[*sema.Definition]bool {
	out := map[*sema.Definition]bool{}
	d.Walk(func(n *Node) bool {
		if n.Def != nil {
			out[n.Def] = true
		}
		return true
	})
	return out
}

// isBound reports whether a bind directive makes an instance called name.
func (e *elaborator) isBound(name string) bool {
	_, ok := e.boundAs[ident.Canon(name)]
	return ok
}

// lacks reports whether at is a place that is known and has nothing that path, the
// rest of a hierarchical name, names. The name of a nested element that no instance
// has leads nowhere (LRM 23.4, 23.6). block says that it is a named block or
// subroutine in at, or such an element, that ends the search.
func (e *elaborator) lacks(at *Node, path []string) (lacks, block bool) {
	for i, name := range path {
		if at.Scope == nil {
			return false, false
		}
		if next := childNamed(at, name); next != nil {
			at = next
			continue
		}
		sym, ok := at.Scope.Own(name)
		if !ok {
			// If bound, maybe an instance of an unknown module.
			return !e.boundAs[ident.Canon(name)] && !at.Scope.HasLabel(name), false
		}
		rest := path[i+1:]
		return isElement(sym) && len(rest) > 0 || sym.Lacks(rest), true
	}
	return false, false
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
		if childNamed(at, name) != nil || at.isCalled(name) {
			return false
		}
		if at.Scope == nil {
			continue
		}
		// Above the module's own name, a task or named block of it may be meant.
		if sym, ok := at.Scope.Own(name); ok {
			if !isElement(sym) {
				return false
			}
			declared = true
		}
	}
	return declared
}
