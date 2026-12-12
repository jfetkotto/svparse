package sema

import "testing"

func TestInstanceBindsLikeBindIn(t *testing.T) {
	m, c := model(t, "module top #(parameter W = 4); logic [W-1:0] v; logic [W:0] w; endmodule")
	sc := defScope(t, m, c, "top")
	widthOf := func(env *Env) []int {
		in := m.NewInstance(env)
		var out []int
		// The same Instance serves several expressions, and a second binding of
		// the same name finds its type cached.
		for _, src := range []string{"v", "w", "v + w", "v"} {
			be, ds := in.Bind(sc, parseExprText(t, src))
			if len(ds) != 0 {
				t.Fatalf("%s: %v", src, ds)
			}
			ref, _ := m.BindIn(sc, parseExprText(t, src), env)
			bw, _ := Bits(be.Type())
			rw, _ := Bits(ref.Type())
			if bw != rw {
				t.Errorf("%s: Instance gives %d bits, BindIn %d", src, bw, rw)
			}
			out = append(out, bw)
		}
		return out
	}
	if got := widthOf(nil); got[0] != 4 || got[1] != 5 || got[2] != 5 {
		t.Errorf("defaults: %v", got)
	}
	param := sc.Lookup("W").Symbol
	env := &Env{Params: map[*Symbol]Const{param: mustEval(t, m, sc, "12")}}
	if got := widthOf(env); got[0] != 12 || got[1] != 13 || got[3] != 12 {
		t.Errorf("W=12: %v", got)
	}
}

// Two instances of one module may differ: the cache must not leak between
// Instances.
func TestInstancesDoNotShareTypes(t *testing.T) {
	m, c := model(t, "module top #(parameter W = 4); logic [W-1:0] v; endmodule")
	sc := defScope(t, m, c, "top")
	param := sc.Lookup("W").Symbol
	a := m.NewInstance(&Env{Params: map[*Symbol]Const{param: mustEval(t, m, sc, "3")}})
	b := m.NewInstance(&Env{Params: map[*Symbol]Const{param: mustEval(t, m, sc, "9")}})
	ba, _ := a.Bind(sc, parseExprText(t, "v"))
	bb, _ := b.Bind(sc, parseExprText(t, "v"))
	wa, _ := Bits(ba.Type())
	wb, _ := Bits(bb.Type())
	if wa != 3 || wb != 9 {
		t.Fatalf("widths %d and %d, want 3 and 9", wa, wb)
	}
}

// A module parameter's default is kept for the model once an environment that
// sets nothing has evaluated it, since CheckNames binds every expression in a
// fresh one; an environment with an override still evaluates its own.
func TestDefaultParamsKeptAcrossEnvironments(t *testing.T) {
	m, c := model(t, `module top #(parameter int W = inc(4));
  function automatic int inc(int k); return k + 1; endfunction
  localparam int D = W * 2;
endmodule`)
	sc := defScope(t, m, c, "top")
	evalIn := func(env *Env, src string) int64 {
		t.Helper()
		v, ds := m.NewInstance(env).Eval(sc, parseExprText(t, src))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", src, ds)
		}
		n, ok := v.Int64()
		if !ok {
			t.Fatalf("%s: %v is not an integer", src, v)
		}
		return n
	}
	if got := evalIn(nil, "D"); got != 10 {
		t.Fatalf("default D = %d, want 10", got)
	}
	d := sc.Lookup("D").Symbol
	if _, ok := m.defaultParams.Load(d); !ok {
		t.Fatal("the default of D was not kept")
	}
	if got := evalIn(&Env{}, "D"); got != 10 {
		t.Errorf("D in a second environment = %d, want 10", got)
	}
	w := sc.Lookup("W").Symbol
	if got := evalIn(&Env{Params: map[*Symbol]Const{w: mustEval(t, m, sc, "7")}}, "D"); got != 14 {
		t.Errorf("D with W=7 = %d, want 14", got)
	}
	if got := evalIn(nil, "D"); got != 10 {
		t.Errorf("default D after an override = %d, want 10", got)
	}
}
