package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/svint"
)

// A parameter of the outer module has the value of the instance Env.Outer is
// of, and none if that is not known (LRM 23.4, 23.10): its default would be a
// guess. Without an instance the defaults are what is asked for.
func TestOuterParameterOfANestedModule(t *testing.T) {
	m, c := model(t, `module o #(int N = 1, type T = logic); module i; localparam int K = N + 1; T t; endmodule endmodule`)
	o, _ := c.Lookup("o")
	os, _ := m.DefinitionScope(o)
	inner, _ := os.Own("i")
	def, ok := m.NestedDefinition(os, "i")
	if !ok {
		t.Fatal("no nested definition")
	}
	n, _ := os.Own("N")
	k, _ := inner.Child.Own("K")
	tv, _ := inner.Child.Own("t")
	typ, _ := os.Own("T")
	outer := &Env{Params: map[*Symbol]Const{n: intConst(svint.FromInt64(32, 5))}, Types: map[*Symbol]Type{typ: typeInteger}}
	for _, c := range []struct {
		name string
		env  *Env
		want int64 // of K, or -1 for none
		typ  string
	}{
		{"in an instance", &Env{Definition: def, Outer: outer}, 6, "integer"},
		{"in a block of it", &Env{Instance: &Env{Definition: def, Outer: outer}}, 6, "integer"},
		{"with no outer instance", &Env{Definition: def}, -1, Invalid.String()},
		{"as declared", &Env{}, 2, "T"},
	} {
		v, ds := m.ParamValue(k, c.env)
		if got, ok := v.Int64(); len(ds) != 0 || ok != (c.want >= 0) || ok && got != c.want {
			t.Errorf("%s: K is %v, %v; want %d", c.name, v, ds, c.want)
		}
		ty, ds := m.NewInstance(c.env).TypeOf(tv)
		if len(ds) != 0 || ty.String() != c.typ {
			t.Errorf("%s: t is %s, %v; want %s", c.name, ty, ds, c.typ)
		}
	}
}
