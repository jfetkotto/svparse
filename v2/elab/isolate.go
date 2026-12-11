package elab

import "github.com/jfetkotto/svparse/v2/sema"

// isolation gives one goroutine environments of its own in place of the
// nodes': an Env is not safe to share (sema/concurrent.go), and binding fills
// its caches. The copy of an environment has its values, and the environments
// it leads to (the enclosing instance's, the interfaces' and those
// hierarchical names reach) are copies too, each made once.
type isolation struct {
	e    *elaborator
	made map[*sema.Env]*sema.Env
}

func newIsolation(e *elaborator) *isolation {
	return &isolation{e: e, made: map[*sema.Env]*sema.Env{}}
}

// env is this goroutine's copy of r.
func (iso *isolation) env(r *sema.Env) *sema.Env {
	if r == nil {
		return nil
	}
	if s, ok := iso.made[r]; ok {
		return s
	}
	s := iso.e.newEnv(r.Params, r.Genvars, r.Types)
	iso.made[r] = s
	s.Instance = iso.env(r.Instance)
	iso.leads(s, r)
	return s
}

// leads gives s the lookups of r, returning copies.
func (iso *isolation) leads(s, r *sema.Env) {
	if f := r.Interface; f != nil {
		s.Interface = func(sym *sema.Symbol) *sema.Env { return iso.env(f(sym)) }
	}
	if h := r.Hierarchy; h != nil {
		s.Hierarchy = func(path []string) (*sema.Symbol, []string, *sema.Env, bool) {
			sym, rest, env, ok := h(path)
			return sym, rest, iso.env(env), ok
		}
	}
	s.Missing = r.Missing
}

// nodeEnv is elaborator.nodeEnv with copies: a scratch environment for checking
// n, with n's values, whose instance's environment is a copy.
func (iso *isolation) nodeEnv(n *Node) *sema.Env {
	env := iso.e.newEnv(n.Env.Params, n.Env.Genvars, n.Env.Types)
	env.Instance = iso.env(instanceEnv(n.Env))
	iso.leads(env, n.Env)
	return env
}
