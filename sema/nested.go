package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// What a module, interface or program declared inside another (LRM 23.4) reads
// of the one around it.

// home is the environment that has the value of sym, a parameter, type
// parameter or genvar named under env. That is env itself, unless env is in an
// instance of a nested module and sym is declared around that module: then it
// is the environment of the outer instance (Env.Outer), however many modules
// further out. It is nil if that instance is not known: sym then has no value,
// and its default is not the answer.
//
// A name of a class, package or subroutine is not looked for further out: it is
// worked out under env, and what it names of the outer module is found here in
// turn.
func (env *Env) home(sym *Symbol) *Env {
	if env == nil || sym.Scope == nil {
		return env
	}
	switch sym.Scope.Kind {
	case ScopeModule, ScopeInterface, ScopeProgram, ScopeGenerate:
	default:
		return env
	}
	nested := env.nestedIn()
	if nested == nil {
		return env // almost always
	}
	own := sym.Scope.element()
	for s := nested; s != own; s = s.Parent {
		if s == nil {
			return env // not of a module around this one
		}
	}
	at := env
	for nested != nil && nested != own {
		if at = at.instance().Outer; at == nil {
			return nil
		}
		nested = at.nestedIn()
	}
	return at
}

// of reports whether env is that of an instance of the module, interface or
// program that s is in, or of a block of one.
func (env *Env) of(s *Scope) bool {
	if !env.elaborated() {
		return false
	}
	d, e := env.instance().Definition, s.element()
	return d != nil && e != nil && (d == e.Def || d == e.nestedDef)
}

// instance is the environment of the module instance env belongs to.
func (env *Env) instance() *Env {
	if env.Instance != nil {
		return env.Instance
	}
	return env
}

// nestedIn is the scope of the nested module that env is in an instance of, or
// nil if it is in one of a module that is not nested, or in none.
func (env *Env) nestedIn() *Scope {
	if d := env.instance().Definition; d != nil {
		return d.nested
	}
	return nil
}

// element is the scope of the module, interface or program s is in, or nil.
func (s *Scope) element() *Scope {
	for ; s != nil; s = s.Parent {
		switch s.Kind {
		case ScopeModule, ScopeInterface, ScopeProgram:
			return s
		}
	}
	return nil
}

// typeOf is the type env gives the type parameter sym.
func (env *Env) typeOf(sym *Symbol) (Type, bool) {
	home := env.home(sym)
	if home == nil {
		return nil, false
	}
	t, ok := home.Types[sym]
	return t, ok
}

// NestedInstantiations lists, for each module, interface and program declared
// inside root, the scopes its instantiation statements are written in, wherever
// in root that is: only what is written there can name them (LRM 23.4). A bind
// directive is not among them.
func (m *Model) NestedInstantiations(root *Definition) map[*Definition][]*Scope {
	out := map[*Definition][]*Scope{}
	if root == nil {
		return out
	}
	scope, ok := m.DefinitionScope(root)
	if !ok {
		return out
	}
	// Every scope is entered, whatever opens it: which kinds of node hold
	// instantiations, or have a scope of their own around one that does, is
	// for the syntax tree to say and not for a list here.
	var walk func(s *Scope, root ast.Node)
	walk = func(s *Scope, root ast.Node) {
		ast.Inspect(root, func(x ast.Node) bool {
			if x == nil {
				return false
			}
			if x != root {
				if inner, ok := m.ScopeOf(x); ok && inner != s {
					walk(inner, x)
					return false
				}
			}
			switch x := x.(type) {
			case *ast.Bind:
				return false
			case *ast.Instantiation:
				if def, ok := m.NestedDefinition(s, x.ModuleType); ok {
					out[def] = append(out[def], s)
				}
			}
			return true
		})
	}
	walk(scope, root.Decl)
	return out
}

// ImplicitlyInstantiable reports whether the nested element def has an instance
// if nothing instantiates it: it is a module or program (LRM 23.4, 24.3, not an
// interface: LRM 25.3), has no ports, and each of its parameters has a default
// (LRM 6.20.1).
func (m *Model) ImplicitlyInstantiable(def *Definition) bool {
	c, ok := def.Decl.(*ast.Container)
	if !ok || def.nested == nil || c.ContainerKind == ast.KindInterface {
		return false
	}
	h := m.Header(def)
	return len(h.Ports) == 0 && len(h.NullPorts) == 0 && !m.NeedsOverride(def)
}

// nestedPlaces answers, for the driver rules, which nested elements are in every
// instance of the element around them.
type nestedPlaces struct {
	m       *Model
	at      map[*Definition]map[*Definition][]*Scope
	present map[*Scope]bool
}

// always reports whether the element of scope e is certain to have an instance
// in each instance of the element that declares it: an implicit one, or one of an
// instantiation that no generate construct decides on, itself in such an
// element. One that nothing instantiates is not in the design (LRM 23.4), and
// what a generate condition or loop makes of the others is not known here.
func (p *nestedPlaces) always(e *Scope) bool {
	if v, ok := p.present[e]; ok {
		return v
	}
	if p.present == nil {
		p.present, p.at = map[*Scope]bool{}, map[*Definition]map[*Definition][]*Scope{}
	}
	p.present[e] = false // while asked: an instance in the element itself is none
	in := definitionScope(e)
	if in == nil {
		return false // in a class or package, which is reported (LRM A.1.9, A.1.11)
	}
	root := in.Def
	at, ok := p.at[root]
	if !ok {
		at = p.m.NestedInstantiations(root)
		p.at[root] = at
	}
	if len(at[e.nestedDef]) == 0 {
		p.present[e] = p.m.ImplicitlyInstantiable(e.nestedDef) && !p.m.comp.index().named().bound[canonName(e.nestedDef.Name)]
		return p.present[e]
	}
	for _, s := range at[e.nestedDef] {
		for ; s != nil && s != e.Parent; s = s.Parent {
			if s.Kind == ScopeGenerate || s.nestedDef != nil && !p.always(s) {
				break
			}
		}
		if s == e.Parent {
			p.present[e] = true
			break
		}
	}
	return p.present[e]
}

// startsHere reports whether a hierarchical name written in s that begins with
// first is certain to begin at what LookupPath finds for it, whatever instances are
// above. It is if that is $root, declared in the design element of s and sure to be
// there, or that element itself: these are looked at before anything above (LRM
// 23.8 step a, 23.9). Any other name is looked for around each instance above (steps b
// and c), where any scope that has it may be, so there must be only one.
func (c *checker) startsHere(s *Scope, first string) bool {
	if first == "$root" {
		return true
	}
	in := s.element()
	others := 0
	if sym := s.Lookup(first).Symbol; sym != nil {
		if in != nil && (sym.Child == in || sym.Scope.element() == in && !mayBeAbsent(sym, s)) {
			return true
		}
		others = 1 // itself
	} else if in != nil && ident.Same(in.Name, first) {
		return true
	}
	return c.m.comp.index().named().scopes[canonName(first)] <= others
}

// mayBeAbsent reports whether sym is a generate block or nested design element,
// other than one that s is in, which may not be in the design (LRM 23.4, 27.5).
func mayBeAbsent(sym *Symbol, s *Scope) bool {
	switch sym.Kind {
	case SymGenerateBlock, SymModule, SymProgram, SymInterface:
		return sym.Child == nil || !sym.Child.around(s)
	}
	return false
}

// endsAt reports whether path, a hierarchical name used in s that LookupPath
// follows to its end, the symbol end, is certain to be that of an instance or
// design element: not if it starts at a nested module that has no instance of its
// name (LRM 23.4), or a generate block that may not be there (LRM 27.5).
func (c *checker) endsAt(s *Scope, path []string, end *Symbol) bool {
	switch end.Kind {
	case SymInstance, SymModule, SymProgram, SymInterface:
	default:
		return true // decided by what it is
	}
	first := 1
	if path[0] == "$root" {
		first = 2
	}
	places := &nestedPlaces{m: c.m}
	for i := first; i <= len(path); i++ {
		sym, _ := s.LookupPath(path[:i])
		switch sym.Kind {
		case SymInstance:
			if _, nested := c.m.NestedDefinition(sym.Scope, sym.Target); nested {
				if i < len(path) {
					return false // LookupPath follows the target among the top-level ones
				}
			} else if _, ok := c.m.comp.Lookup(sym.Target); !ok && !c.m.comp.index().checkers[key(sym.Target)] {
				return false // the missing module is what is reported
			}
			for t := sym.Scope.Lookup(sym.Target).Symbol; t != nil && t.Scope != nil; t = t.Scope.Parent.Lookup(sym.Target).Symbol {
				if t.Child != nil && t.Child.nestedDef != nil && i < len(path) {
					return false // maybe of this one, which a block of its name hides (LRM 3.13)
				}
			}
		case SymModule, SymProgram, SymInterface:
			if i == 1 && i < len(path) && sym.Child.nestedDef != nil && !places.implicit(sym.Child) {
				return false
			}
		case SymGenerateBlock:
			return false
		}
	}
	return true
}

// implicit reports whether the element of scope e is certain to have an instance
// of its own name (LRM 23.4).
func (p *nestedPlaces) implicit(e *Scope) bool {
	return p.always(e) && len(p.at[definitionScope(e).Def][e.nestedDef]) == 0
}
