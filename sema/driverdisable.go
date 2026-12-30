package sema

import (
	"slices"
	"strings"
	"sync"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// A disable may also be in another process than the block it names, or in another branch of
// a fork: "Execution shall resume at the statement following the block" (LRM 9.6.2). Where
// the block lets time pass or another process run, such a disable may come, so what is
// after the block is come to even if the block never ends by itself. Where it does not,
// nothing else is run while it is, and it is left only by its own statements.

// disabling is what a design element has that ends other processes or blocks.
type disabling struct {
	once sync.Once
	by   map[nameKey][]disabler // by the last name of what each disables
	// kills is set if there is a call of kill (LRM 9.7): the process it ends is not known.
	kills bool
}

// disabler is one disable statement, written in s.
type disabler struct {
	target ast.Expr
	s      *Scope
	in     []ast.Node // the blocks and labelled statements around it
	thread thread
}

// thread is a procedure, subroutine or branch of a fork, without the branches in it.
type thread struct {
	n ast.Node
	// again is set if two of it may be run at a time.
	again bool
	// held is n and the threads that go no further while it runs: those that wait for it at
	// a join (LRM 9.3.2).
	held []ast.Node
}

// procedure is the thread of n, a procedure, or a subroutine, which several processes may
// be in.
func procedure(n ast.Node) thread {
	_, sub := n.(*ast.Function)
	return thread{n, sub, []ast.Node{n}}
}

// inFork is the thread of a branch n of f, in the thread t. inLoop is set if a
// loop holds f, or the procedure is one (LRM 9.2.2).
func (t thread) inFork(n ast.Node, f *ast.Block, inLoop bool) thread {
	in := thread{n, t.again, []ast.Node{n}}
	if f.Join == "join" {
		in.held = append(slices.Clip(t.held), n)
	} else if inLoop {
		in.again = true
	}
	return in
}

// disablers is what the text of the element el disables. It is read once, when it is first
// asked for: few elements have a write that takes it.
func (m *Model) disablers(el *elementDrivers) *disabling {
	d := &el.disabling
	d.once.Do(func() {
		type open struct {
			n      ast.Node
			s      *Scope
			blocks []ast.Node
			thread thread
			loop   bool
		}
		around := []open{{s: el.scope}}
		for _, decl := range el.decls {
			ast.Inspect(decl, func(x ast.Node) bool {
				if x == nil {
					around = around[:len(around)-1]
					return false
				}
				p := around[len(around)-1]
				in := p
				in.n = x
				if own, ok := m.ScopeOf(x); ok {
					in.s = own
				}
				if b, ok := p.n.(*ast.Block); ok && b.Fork {
					in.thread = p.thread.inFork(x, b, p.loop)
				}
				switch n := x.(type) {
				case *ast.Initial, *ast.Final, *ast.Always, *ast.Function:
					in.thread = procedure(x)
				case *ast.Block, *ast.Labeled:
					in.blocks = append(slices.Clip(p.blocks), x)
				case *ast.Disable:
					if path := namesBack(n.Target); len(path) > 0 {
						if d.by == nil {
							d.by = map[nameKey][]disabler{}
						}
						last := key(path[0])
						d.by[last] = append(d.by[last], disabler{n.Target, p.s, p.blocks, p.thread})
					}
				case *ast.MemberSelect:
					d.kills = d.kills || n.Member == "kill"
				}
				_, always := x.(*ast.Always)
				in.loop = in.loop || always || isLoop(x)
				around = append(around, in)
				return true
			})
		}
	})
	return d
}

// disabling is that of the design element around s, or nil if it has none that is known.
func (c *checker) disabling(s *Scope) *disabling {
	if c.el != nil {
		return c.m.disablers(c.el)
	}
	var el *elementDrivers
	for ; s != nil; s = s.Parent {
		if x, ok := c.m.drivers.Load(s); ok {
			if made := x.(*driversEntry).el.Load(); made != nil {
				el = made
			}
		}
	}
	if el == nil {
		return nil
	}
	return c.m.disablers(el)
}

// disables reports whether a disable that is not in the block or labelled statement b may
// come while b waits. b is in the thread t and the scope s, and called name.
func (d *disabling) disables(b ast.Node, name string, s *Scope, t thread) bool {
	return d != nil && slices.ContainsFunc(d.by[key(name)], func(by disabler) bool {
		if slices.Contains(by.in, b) || !t.again && slices.Contains(t.held, by.thread.n) {
			return false // it is not come to until b is done
		}
		return by.names(b, name, s)
	})
}

// names reports whether d may name b, a block or labelled statement in scope s called name.
// It is said to where that is not known.
func (d disabler) names(b ast.Node, name string, s *Scope) bool {
	path := namesBack(d.target)
	if len(path) == 0 || !ident.Same(path[0], name) {
		return false
	}
	if len(path) == 1 {
		for in := d.s; in != nil; in = in.Parent {
			if in.labels[key(name)] {
				_, is := b.(*ast.Labeled)
				return is && in == s
			}
			if sym, ok := in.Own(name); ok {
				return sym.Decl == b
			}
		}
		return true
	}
	// Each name before the last is that of a scope around b, up to the design element: that
	// one may go by the name of an instance.
	for i, part := range path[1:] {
		for s != nil && s.Kind == ScopeBlock && s.Name == "" {
			s = s.Parent
		}
		last := i == len(path)-2
		var head *Symbol
		if last && d.s != nil {
			head = d.s.Lookup(part).Symbol
		}
		switch {
		case s == nil:
			return true
		case s.Kind != ScopeBlock && s.Kind != ScopeGenerate && s.Kind != ScopeSubroutine:
			if own, ok := s.Own(part); ok && own.Child != nil {
				return false // a block or the like next to b
			}
			return head == nil || head.Kind != SymInstance || ident.Same(head.Target, s.Name)
		case s.Name != "" && !ident.Same(s.Name, part), head != nil && head.Kind == SymBlock && head.Child != s:
			return false
		}
		s = s.Parent
	}
	return true
}

// namesBack is the names of the hierarchical name e without its indexes, the last first.
func namesBack(e ast.Expr) (path []string) {
	for {
		switch x := unparen(e).(type) {
		case *ast.Ident:
			return append(path, x.Name)
		case *ast.MemberSelect:
			path, e = append(path, x.Member), x.X
		case *ast.Index:
			e = x.X
		default:
			return path
		}
	}
}

// waiting stands for that a wait lets others run, as a guard: it does not where its
// condition is true at once (LRM 9.4.3).
type waiting struct{ *ast.Wait }

// suspends reports whether n, a statement in scope s, may let time pass or another process
// run before what is in it, or after it, is done. It is said to where that is not known. A
// function does not (LRM 13.4), and a task may.
func (c *checker) suspends(s *Scope, n ast.Node) bool {
	switch n := n.(type) {
	case *ast.TimedStmt, *ast.Wait, *ast.WaitFork, *ast.WaitOrder, *ast.RawStmt, *ast.BadStmt:
		return true
	case *ast.ConcurrentAssert:
		return n.Kind == "expect" // LRM 16.17
	case *ast.Block:
		return n.Fork && n.Join != "join_none"
	case *ast.Assign:
		return n.Control != nil && n.Op != "<=" // LRM 9.4.5
	case *ast.ExprStmt:
		return c.callSuspends(s, n.X)
	}
	return false
}

// callSuspends is suspends for a statement that is the expression e.
func (c *checker) callSuspends(s *Scope, e ast.Expr) bool {
	call, ok := unparen(e).(*ast.Call)
	if !ok {
		switch f := unparen(e).(type) {
		case *ast.Ident, *ast.MemberSelect, *ast.ScopedName: // a call with no parentheses
			call = &ast.Call{Func: f}
			call.SetPos(f.Pos())
		default:
			return false
		}
	}
	if f, ok := call.Func.(*ast.Ident); ok && strings.HasPrefix(f.Name, "$") {
		return false
	}
	sym, _, randomizes := c.callee(s, call)
	switch {
	case randomizes:
		return false
	case sym != nil:
		return sym.Kind == SymTask
	}
	f, ok := call.Func.(*ast.MemberSelect)
	if !ok {
		return true
	}
	x, ds := c.m.Query(s, f.X)
	if len(ds) > 0 || x == nil || unknownType(x.Type()) {
		return true
	}
	t := Resolve(x.Type())
	if cl, ok := t.(*Class); ok {
		if builtinClasses[cl.Name] != cl.declared() {
			return true
		}
		switch f.Member { // LRM 9.7, 15.3, 15.4
		case "get", "peek", "await", "suspend":
			return true
		case "put":
			return cl.Name == "mailbox"
		}
		return false
	}
	_, virtual := t.(*VirtualInterface)
	return virtual // and else a built-in method of a value
}
