package sema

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
