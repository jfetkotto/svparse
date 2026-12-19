package elab

import (
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"strings"

	"github.com/jfetkotto/svparse/v2/diag"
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
		var at []*Node
		for s := r.Scope; s != nil && at == nil; s = s.Parent {
			at = nodes[s]
		}
		for _, n := range at {
			if !n.seesUpward(r.Path[0]) {
				e.errorf(diag.CodeUndeclared, "23.8", r.At, "%q is not declared, and no %q is visible above %s", strings.Join(r.Path, "."), r.Path[0], n.Path())
				break
			}
		}
	}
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

// elementOf reports whether child, the name of a node, is an element of the
// instance or block array name ("g[0]" of g), either spelled escaped or not
// (LRM 5.6.1).
func elementOf(child, name string) bool {
	i := strings.LastIndexByte(child, '[')
	for i > 0 && child[i-1] == ']' {
		i = strings.LastIndexByte(child[:i-1], '[')
	}
	return i > 0 && ident.Same(child[:i], name)
}

// seesUpward reports whether name, the first component of a hierarchical name
// used inside n, is found searching upward from n: an instance or module of
// that name at or above n, a child of one of them (an element of an instance
// or block array included), or a declaration in one.
func (n *Node) seesUpward(name string) bool {
	for scope := n; scope != nil; scope = scope.Parent {
		if scope.Kind == KindInstance && (ident.Same(scope.Name, name) || (scope.Def != nil && ident.Same(scope.Def.Name, name)) || ident.Same(scope.ModuleName, name)) {
			return true
		}
		for _, c := range scope.Children {
			if ident.Same(c.Name, name) || elementOf(c.Name, name) {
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
