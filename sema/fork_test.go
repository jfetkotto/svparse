package sema

import (
	"fmt"
	"sync"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// cacheSize counts what a type cache holds.
func cacheSize(tc *typeCache) int {
	if tc == nil {
		return 0
	}
	return len(tc.byNode) + len(tc.byPos) + len(tc.classes) + len(tc.symTypes) + len(tc.params) + len(tc.boundExprs) + len(tc.boundCases)
}

const forkSrc = `module top #(parameter W = 4, parameter type T = logic [W-1:0]);
  typedef struct packed { logic [W-1:0] a; T b; } pair_t;
  pair_t p;
  logic [W*2-1:0] v;
  localparam int N = $bits(pair_t);
endmodule`

func forkEnv(t *testing.T) (*Model, *Scope, *Env) {
	m, c := model(t, forkSrc)
	sc := defScope(t, m, c, "top")
	env := &Env{Params: map[*Symbol]Const{sc.Lookup("W").Symbol: mustEval(t, m, sc, "6")}}
	return m, sc, env
}

// A fork binds as its original does, reading what the original worked out and
// writing nothing into it.
func TestEnvForkMatchesOriginal(t *testing.T) {
	m, sc, env := forkEnv(t)
	orig := m.NewInstance(env)
	exprs := []string{"p", "v", "p.a + v", "N", "$bits(p)"}
	want := map[string]string{}
	for _, src := range exprs[:2] {
		be, _ := orig.Query(sc, parseExprText(t, src))
		want[src] = be.Type().String()
	}
	before := cacheSize(env.tc)
	fork := NewEnvForks().Env(env)
	in := m.NewInstance(fork)
	for _, src := range exprs {
		be, ds := in.Query(sc, parseExprText(t, src))
		fresh, fds := m.NewInstance(&Env{Params: env.Params}).Query(sc, parseExprText(t, src))
		if be.Type().String() != fresh.Type().String() || fmt.Sprint(ds) != fmt.Sprint(fds) {
			t.Errorf("%s: the fork gives %s %v, a fresh environment %s %v", src, be.Type(), ds, fresh.Type(), fds)
		}
		if w, ok := want[src]; ok && be.Type().String() != w {
			t.Errorf("%s: the fork gives %s, the original %s", src, be.Type(), w)
		}
	}
	if after := cacheSize(env.tc); after != before {
		t.Errorf("binding under the fork wrote into the original's cache: %d entries, then %d", before, after)
	}
	if cacheSize(fork.tc) >= cacheSize(env.tc)+5 {
		t.Errorf("the fork kept %d entries, though the original had %d to read", cacheSize(fork.tc), cacheSize(env.tc))
	}
}

// Several goroutines, each with its own forks, bind under one original at once
// (run with -race).
func TestEnvForksConcurrent(t *testing.T) {
	m, sc, env := forkEnv(t)
	m.NewInstance(env).Query(sc, parseExprText(t, "p"))
	var exprs []ast.Expr
	for _, src := range []string{"p", "v", "p.a + v", "N", "p.b"} {
		exprs = append(exprs, parseExprText(t, src))
	}
	var wg sync.WaitGroup
	got := make([]string, 8)
	for g := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			in := m.NewInstance(NewEnvForks().Env(env))
			for _, e := range exprs {
				be, _ := in.Query(sc, e)
				got[g] += be.Type().String() + ";"
			}
		}()
	}
	wg.Wait()
	for g := range got {
		if got[g] != got[0] {
			t.Errorf("goroutine %d got %s, goroutine 0 %s", g, got[g], got[0])
		}
	}
}

// A fork's links lead to forks: the enclosing instance's environment and an
// interface's are forked once each, the same fork every time.
func TestEnvForkLinks(t *testing.T) {
	inst := &Env{}
	inst.Instance = inst
	iface := &Env{}
	block := &Env{Instance: inst, Interface: func(*Symbol) *Env { return iface }}
	f := NewEnvForks()
	b := f.Env(block)
	if b.Instance == inst || b.Instance != f.Env(inst) || b.Instance.Instance != b.Instance {
		t.Error("the enclosing instance's environment is not forked once")
	}
	if got := b.Interface(nil); got == iface || got != f.Env(iface) {
		t.Error("an interface's environment is not forked once")
	}
	if f.Env(nil) != nil {
		t.Error("the fork of nil is not nil")
	}
}
