package sema

// EnvForks makes copies of environments for one goroutine. An Env, and the
// cache of types worked out under it, may not be shared between goroutines
// (see concurrent.go); a fork has the original's values and reads the types
// the original has already worked out, but keeps what it works out itself.
// The environments an original leads to (the enclosing instances', those of
// the interfaces connected to it and those its hierarchical names reach) are
// forked too, each once, so binding under a fork never touches an original.
//
// Forking is for environments that nothing writes any more, such as those of
// a finished elaboration: several goroutines, each with its own EnvForks, can
// then bind under the same instance's values at once without working out
// again what elaboration did (slang's AnalysisManager likewise analyses a
// frozen compilation from a pool of threads). An EnvForks is for one
// goroutine.
type EnvForks struct {
	made map[*Env]*Env
}

// NewEnvForks returns an EnvForks with nothing forked yet.
func NewEnvForks() *EnvForks { return &EnvForks{made: map[*Env]*Env{}} }

// Env is this goroutine's fork of r, made on first use; nil for nil.
func (f *EnvForks) Env(r *Env) *Env {
	if r == nil {
		return nil
	}
	if s, ok := f.made[r]; ok {
		return s
	}
	s := &Env{Params: r.Params, Vars: r.Vars, Genvars: r.Genvars, Types: r.Types, Unset: r.Unset, MaxSteps: r.MaxSteps, Missing: r.Missing, Subroutines: r.Subroutines, Definition: r.Definition}
	if r.tc != nil {
		s.tc = newTypeCache()
		s.tc.base = r.tc
	}
	f.made[r] = s
	s.Instance, s.Outer, s.Within = f.Env(r.Instance), f.Env(r.Outer), f.Env(r.Within)
	if lookup := r.Interface; lookup != nil {
		s.Interface = func(sym *Symbol) *Env { return f.Env(lookup(sym)) }
	}
	if block := r.Block; block != nil {
		s.Block = func(name string) (*Env, *Scope) {
			env, sc := block(name)
			return f.Env(env), sc
		}
	}
	if h := r.Hierarchy; h != nil {
		s.Hierarchy = func(path []string) (*Symbol, []string, *Env, bool) {
			sym, rest, env, ok := h(path)
			return sym, rest, f.Env(env), ok
		}
	}
	return s
}
