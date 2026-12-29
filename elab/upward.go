package elab

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkUpward reports the hierarchical names sema could not place (see
// sema.Model.UpwardRefs) whose first component is not found upward from an
// instance that contains them (LRM 23.8): not the name of an instance or
// module above, a child of one, or a declaration in one. A module that is
// never instantiated is not checked, since what is above it is unknown.
func (e *elaborator) checkUpward(d *Design) {
	if !e.awaitBound() {
		return
	}
	refs := e.model.UpwardRefs()
	if len(refs) == 0 {
		return
	}
	nodes := map[*sema.Scope][]*Node{}
	d.Walk(func(n *Node) bool {
		if n.Scope != nil {
			nodes[n.Scope] = append(nodes[n.Scope], n)
		}
		return true
	})
	for _, r := range refs {
		if len(r.Path) > 1 && r.Scope.InLabel(r.Path[0]) {
			continue // what is in it is not known
		}
		var at []*Node
		ignored := false // in a nested element that has no instance
		s := r.Scope
		for ; s != nil; s = s.Parent {
			if at = nodes[s]; at != nil {
				break
			}
			switch s.Kind {
			case sema.ScopeModule, sema.ScopeInterface, sema.ScopeProgram:
				ignored = true
			}
		}
		if ignored && at != nil && (declaresWithin(s, r.Path[0], 0) || slices.ContainsFunc(at, func(n *Node) bool {
			if r.Call != nil && len(r.Path) == 1 {
				return n.subroutineAbove(r.Path[0]) != nil
			}
			return n.seesUpward(r.Path[0])
		})) {
			// No instance is there to look from. The name is wrong only if
			// one could not find it wherever it were.
			continue
		}
		if r.Call != nil && len(r.Path) == 1 {
			e.checkUpwardCall(r, at)
			continue
		}
		checked := map[*sema.Symbol]bool{}
	nodes:
		for _, n := range at {
			if !n.seesUpward(r.Path[0]) {
				e.errorf(diag.CodeUndeclared, "23.8", r.At, "%q is not declared, and no %q is visible above %s", strings.Join(r.Path, "."), r.Path[0], n.Path())
				break
			}
			if r.Call == nil {
				continue
			}
			sym := n.calleeUpward(r.Path)
			if sym == nil || checked[sym] {
				continue
			}
			checked[sym] = true
			switch sym.Kind {
			case sema.SymFunction, sema.SymTask:
				e.addAll(e.model.CheckUpwardCall(r, sym))
			case sema.SymVariable, sema.SymNet, sema.SymParameter, sema.SymPort, sema.SymGenvar, sema.SymEnumMember,
				sema.SymInstance, sema.SymGenerateBlock, sema.SymBlock:
				// Only a task or function is called (LRM 13.5, Syntax
				// 13-3: a tf_call names a tf_identifier). A sequence,
				// property or let is instantiated with arguments too.
				e.errorf(diag.CodeInvalidExpression, "13.5", r.At, "%q is not a task or function, and cannot be called", strings.Join(r.Path, "."))
				break nodes
			}
		}
	}
}

// declaresWithin reports whether a design element or generate block declared in
// s is called name or declares it, or s is. An instance of an element nested in
// s, wherever it is written, has only those and what is above s around it (LRM
// 23.4), so with none of them a name means there what it does in s itself.
func declaresWithin(s *sema.Scope, name string, depth int) bool {
	if ident.Same(s.Name, name) || depth > 64 {
		return true
	}
	for _, sym := range s.Symbols() {
		c := sym.Child
		if c == nil || c == s {
			continue
		}
		switch c.Kind {
		case sema.ScopeModule, sema.ScopeInterface, sema.ScopeProgram, sema.ScopeGenerate:
		default:
			continue
		}
		if ident.Same(sym.Name, name) || declaresWithin(c, name, depth+1) {
			return true
		}
		if _, ok := c.Own(name); ok {
			return true
		}
	}
	return false
}

// calleeUpward is what the callee path of a call inside n, "u.f" or "u.g.f",
// reaches when its first component is the name of an instance or block found
// upward from n (LRM 23.8 steps b and c): the first scope at or above n with a
// child of that name, then down through children, and the declaration of the
// last name there, whatever it is. It is nil when the path cannot be followed
// this way (a declaration that is not a node, an array without an index, an
// unresolved instance) or the last name is not declared there: a name that is
// not there is reported where hierarchical names are resolved.
func (n *Node) calleeUpward(path []string) *sema.Symbol {
	var cur *Node
	for scope := n; scope != nil; scope = scope.Parent {
		if cur = scope.Child(path[0]); cur != nil {
			break
		}
		for _, c := range scope.Children {
			if ident.ElemOf(c.Name, path[0]) {
				return nil
			}
		}
		if scope.Scope != nil {
			if _, ok := scope.Scope.Own(path[0]); ok {
				return nil
			}
		}
	}
	if cur == nil {
		return nil
	}
	for _, name := range path[1 : len(path)-1] {
		if cur = cur.Child(name); cur == nil {
			return nil
		}
	}
	if cur.Scope == nil {
		return nil
	}
	sym, _ := cur.Scope.Own(path[len(path)-1])
	return sym
}

// checkUpwardCall reports the call r.Call of a task or function that no scope
// around it declares, if one of the instances at, those containing it, finds
// none above (LRM 23.8.1), and otherwise checks its arguments against each
// task or function found.
func (e *elaborator) checkUpwardCall(r sema.UpwardRef, at []*Node) {
	checked := map[*sema.Symbol]bool{}
	for _, n := range at {
		sym := n.subroutineAbove(r.Path[0])
		if sym == nil {
			e.errorf(diag.CodeUndeclared, "23.8.1", r.At, "task or function %q is not declared, here or in a module above %s", r.Path[0], n.Path())
			return
		}
		if !checked[sym] {
			checked[sym] = true
			e.addAll(e.model.CheckUpwardCall(r, sym))
		}
	}
}

// subroutines is a node as the sema.SubroutineFinder of its environment: a
// pointer kept in an interface, so setting it allocates nothing.
type subroutines Node

// Subroutine is the task or function a call of name reaches upward from the
// node (see subroutineAbove).
func (s *subroutines) Subroutine(name string) *sema.Symbol {
	return (*Node)(s).subroutineAbove(name)
}

// subroutineAbove is the task or function called name that a call inside n,
// not declared where it is written, reaches (LRM 23.8, 23.8.1): the first one
// declared in a scope enclosing n, looking outward through blocks and then
// through the instances above, up to the root. Only tasks and functions
// declared in those scopes count, not other names, imports or the contents of
// instances beside them. nil if there is none.
func (n *Node) subroutineAbove(name string) *sema.Symbol {
	for scope := n; scope != nil; scope = scope.Parent {
		if scope.Scope == nil {
			continue
		}
		if sym, ok := scope.Scope.Own(name); ok && (sym.Kind == sema.SymFunction || sym.Kind == sema.SymTask) {
			return sym
		}
	}
	return nil
}

// awaitBound waits for Options.Bound, and reports false if the context was
// cancelled first.
func (e *elaborator) awaitBound() bool {
	if e.opts.Bound == nil {
		return true
	}
	var cancelled <-chan struct{}
	if e.ctx != nil {
		cancelled = e.ctx.Done()
	}
	select {
	case <-e.opts.Bound:
		return true
	case <-cancelled:
		return false
	}
}

// seesUpward reports whether name, the first component of a hierarchical name
// used inside n, is found searching upward from n: an instance or module of
// that name at or above n, a child of one of them (an element of an instance
// or block array included), or a declaration in one.
func (n *Node) seesUpward(name string) bool {
	for scope := n; scope != nil; scope = scope.Parent {
		if scope.Kind == KindInstance && (ident.SamePath(scope.Name, name) || (scope.Def != nil && ident.Same(scope.Def.Name, name)) || ident.Same(scope.ModuleName, name)) {
			return true
		}
		for _, c := range scope.Children {
			if ident.SamePath(c.Name, name) || ident.ElemOf(c.Name, name) {
				return true
			}
		}
		if scope.Scope != nil {
			if _, ok := scope.Scope.Own(name); ok {
				return true
			}
		}
	}
	return false
}
