package specgen

import (
	"fmt"
	"math/rand"
	"strings"
)

// Through makes a random design in which values and types go through several
// classes with parameters: by specializations named in each other's bodies,
// handles, typedefs of classes, base classes, methods, nested classes,
// defaults that name earlier parameters, and the parameters and genvars of the
// module around a class (LRM 8.25, 8.25.1, 8.13, 6.20.2, 6.20.3). Classes of
// two packages, of the compilation unit, which "$unit::" names whatever hides
// them (LRM 3.12.1), and of a module share a few names, and hold virtual interfaces of
// interfaces with parameters, whose members name classes in turn (LRM 25.9).
// Each class has the same members, its own or inherited, and names only classes
// and interfaces written before it, so every value ends. The values are worked out here, from the LRM alone. Right
// is what the checks must say, each once.
func Through(seed int64) (src string, right []string) {
	g := &through{r: rand.New(rand.NewSource(seed))}
	g.design()
	return strings.Join(g.lines, "\n") + "\n", g.right
}

type through struct {
	r       *rand.Rand
	lines   []string
	right   []string
	classes []*tClass
	handles int
	// inBlock is the names the generate loop declares, before or after.
	inBlock map[string]bool
}

// tEnv is a class with the values of its parameters, or the module or generate
// block, which has only those of around.
type tEnv struct {
	class  *tClass
	n, b   int
	t, u   int // the bits of the types T and U
	around map[string]int
	base   *tEnv
	// k is the value given to the parameter of the nested class Kn, nil for
	// its default.
	k *int
}

// tExpr is a value and how it is written, or a type and its bits.
type tExpr struct {
	text string
	val  func(*tEnv) int
}

type tClass struct {
	name, scope string // scope is the package or "$unit", or "" for the module
	block       bool   // declared in the generate loop
	iface       bool   // an interface, which has the members A, a and v alone
	n           int
	b, t, u     tExpr            // the defaults
	own         map[string]tExpr // its members; the others are the base's
	base        *tRef
	handles     map[string]*tRef // static handles, and typedefs of classes
}

// tRef is a specialization as it is written: C #(...).
type tRef struct {
	to         *tClass
	text       string
	n, b, t, u *tExpr // nil if left out
}

// tVar is the bits of the variable vw, which each package and the module has.
const (
	tVar  = 7
	tVars = "logic [6:0] vw;"
)

// tUnit is the scope of a class of the compilation unit, whose vw is one of
// tShadows: tUnitVars has the variable for its classes.
const (
	tUnit     = "$unit"
	tUnitVars = "logic [6:0] uw;"
)

// variable is the text x, which reads vw, as c writes it.
func (c *tClass) variable(x string) string {
	if c.scope == tUnit && !c.iface {
		return strings.ReplaceAll(x, "vw", "uw")
	}
	return x
}

// tShadows are variables with the names of values that classes are given. They
// are declared in the compilation unit, where those of the module hide them, and
// at the end of the generate loop, below every use of the name, which then means
// what is declared further out (LRM 23.9, 26.3).
const tShadows = "int P, M; string n, b; logic [1:0] vw;"

// The members every class has: values, types and a method, whose value is that
// for the argument 1.
var tMembers = []string{"V", "L", "f", "A", "a", "v", "g", "IV", "IT", "KV", "n", "b", "T", "U"}

func (g *through) one(of ...string) string { return of[g.r.Intn(len(of))] }

func number(n int) tExpr { return tExpr{fmt.Sprint(n), func(*tEnv) int { return n }} }

// in is the class ref names for the values of e.
func (ref *tRef) in(e *tEnv) *tEnv {
	c := ref.to
	to := &tEnv{class: c, n: c.n, around: e.around}
	if ref.n != nil {
		to.n = ref.n.val(e)
	}
	pick := func(given *tExpr, def tExpr) int {
		if given != nil {
			return given.val(e)
		}
		return def.val(to)
	}
	to.b = pick(ref.b, c.b)
	to.t = pick(ref.t, c.t)
	to.u = pick(ref.u, c.u)
	return to
}

// member is the value or the bits of a member of e.
func (e *tEnv) member(name string) int {
	switch name {
	case "n":
		return e.n
	case "b":
		return e.b
	case "T":
		return e.t
	case "U":
		return e.u
	}
	if m, ok := e.class.own[name]; ok {
		return m.val(e)
	}
	if e.base == nil {
		e.base = e.class.base.in(e)
	}
	e.base.k = e.k
	return e.base.member(name)
}

// visible says which classes c may name: those written before it that its scope
// has, or a package.
func (g *through) visible(c *tClass) (out []*tClass) {
	for _, o := range g.classes {
		if o == c {
			break
		}
		if o.iface {
			continue // which only a handle names (see handle)
		}
		if o.scope != "" && (c.scope == o.scope || c.scope == "" || c.scope == tUnit) || o.scope == "" && c.scope == "" {
			out = append(out, o)
		}
	}
	return out
}

func (g *through) nameOf(from, to *tClass) string {
	if to.scope != "" && !to.iface && (to.scope != from.scope || to.scope == tUnit && g.r.Intn(2) == 0) {
		return to.scope + "::" + to.name
	}
	return to.name
}

// ref names another class from the body of c, or from a check, where names
// has the values there are.
func (g *through) ref(c *tClass, depth int) *tRef {
	cs := g.visible(c)
	// A name of the module's hides none of a package's, which are qualified;
	// one of the block's hides the module's.
	var ok []*tClass
	for i, o := range cs {
		hidden := false
		for _, later := range cs[i+1:] {
			hidden = hidden || later.name == o.name && later.scope == o.scope
		}
		if !hidden && (o.name != c.name || o.scope != c.scope) {
			ok = append(ok, o)
		}
	}
	if len(ok) == 0 {
		return nil
	}
	return g.args(c, ok[g.r.Intn(len(ok))], depth)
}

// virtual names an interface written before c, for a handle of c.
func (g *through) virtual(c *tClass) *tRef {
	var ok []*tClass
	for _, o := range g.classes {
		if o.iface {
			ok = append(ok, o)
		}
	}
	if len(ok) == 0 || c.iface {
		return nil
	}
	return g.args(c, ok[g.r.Intn(len(ok))], 1)
}

// args is to with parameters that c writes.
func (g *through) args(c, to *tClass, depth int) *tRef {
	r := &tRef{to: to}
	var args []string
	named := g.r.Intn(3) == 0
	give := func(name string, x tExpr) *tExpr {
		if named {
			args = append(args, fmt.Sprintf(".%s(%s)", name, x.text))
		} else {
			args = append(args, x.text)
		}
		return &x
	}
	many := g.r.Intn(5)
	if named && many > 0 {
		if g.r.Intn(2) == 0 {
			r.n = give("n", g.value(c, depth+1))
		}
		if g.r.Intn(2) == 0 {
			r.u = give("U", g.typ(c, depth+1))
		}
		if g.r.Intn(3) == 0 {
			r.b = give("b", g.value(c, depth+1))
		}
	} else {
		if many > 0 {
			r.n = give("n", g.value(c, depth+1))
		}
		if many > 1 {
			r.t = give("T", g.typ(c, depth+1))
		}
		if many > 2 {
			r.b = give("b", g.value(c, depth+1))
		}
		if many > 3 {
			r.u = give("U", g.typ(c, depth+1))
		}
	}
	r.text = fmt.Sprintf("%s#(%s)", g.nameOf(c, r.to), strings.Join(args, ", "))
	return r
}

// through is how a member of ref is written, named through it or through a
// handle or typedef of c, and whether it is a type.
func (g *through) through(c *tClass, depth int, ref *tRef, by, handle string) (x tExpr, isType bool) {
	name := tMembers[g.r.Intn(len(tMembers))]
	val := func(e *tEnv) int { return ref.in(e).member(name) }
	if handle != "" {
		if ref.to.iface && name == "g" {
			name = "v"
		}
		switch name {
		case "g":
			return tExpr{"$bits(" + handle + ".g())", val}, false
		case "a", "v":
			return tExpr{fmt.Sprintf("$bits(%s.%s)", handle, name), val}, false
		}
		name = "a"
		return tExpr{"$bits(" + handle + ".a)", val}, false
	}
	switch name {
	case "f":
		return tExpr{by + "::f(1)", val}, false
	case "g":
		return tExpr{"$bits(" + by + "::g(0))", val}, false
	case "a", "v":
		name = "A"
		return tExpr{by + "::A", val}, true
	case "A":
		return tExpr{by + "::A", val}, true
	case "IV":
		return tExpr{by + "::In::IV", val}, false
	case "IT":
		return tExpr{by + "::In::IT", val}, true
	case "T", "U":
		return tExpr{by + "::" + name, val}, true
	case "KV":
		if depth > 1 || g.r.Intn(2) == 0 {
			return tExpr{by + "::Kn#()::KV", val}, false
		}
		k := g.value(c, depth+1)
		return tExpr{fmt.Sprintf("%s::Kn#(%s)::KV", by, k.text), func(e *tEnv) int {
			to, given := ref.in(e), k.val(e)
			to.k = &given
			return to.member(name)
		}}, false
	}
	return tExpr{by + "::" + name, val}, false
}

// other names a member of another class, or of c itself by one of its handles.
func (g *through) other(c *tClass, depth int, wantType bool) (tExpr, bool) {
	for range 6 {
		var x tExpr
		var isType bool
		if len(c.handles) > 0 && g.r.Intn(2) == 0 {
			k := g.r.Intn(len(c.handles))
			for i := 0; ; i++ {
				name := fmt.Sprintf("h%d", i)
				ref, ok := c.handles[name]
				if !ok {
					name = fmt.Sprintf("H%d", i)
					ref, ok = c.handles[name]
				}
				if !ok {
					continue
				}
				if k--; k < 0 {
					if name[0] == 'h' {
						x, isType = g.through(c, depth, ref, "", name)
					} else {
						x, isType = g.through(c, depth, ref, name, "")
					}
					break
				}
			}
		} else if ref := g.ref(c, depth); ref != nil {
			x, isType = g.through(c, depth, ref, ref.text, "")
		} else {
			return x, false
		}
		if isType && !wantType {
			return tExpr{"$bits(" + x.text + ")", x.val}, true
		}
		if isType == wantType {
			return x, true
		}
	}
	return tExpr{}, false
}

// value is an expression of small numbers that c may write.
func (g *through) value(c *tClass, depth int) tExpr {
	k := g.r.Intn(8)
	if depth < 3 && k >= 4 {
		if x, ok := g.other(c, depth, false); ok {
			if k < 6 {
				y := g.value(c, depth+1)
				return tExpr{fmt.Sprintf("(%s + %s) %% 53", x.text, y.text), func(e *tEnv) int { return (x.val(e) + y.val(e)) % 53 }}
			}
			return x
		}
	}
	add := g.r.Intn(9)
	plus := func(name string, val func(*tEnv) int) tExpr {
		if add == 0 {
			return tExpr{name, val}
		}
		return tExpr{fmt.Sprintf("%s + %d", name, add), func(e *tEnv) int { return val(e) + add }}
	}
	if c.scope == "" && (c.name == "" || k%2 == 0) {
		names := []string{"P", "M"}
		if c.block {
			names = append(names, "q")
		}
		name := g.one(names...)
		return plus(name, func(e *tEnv) int { return e.around[name] })
	}
	if c.name == "" || k == 0 {
		if g.r.Intn(3) == 0 {
			return tExpr{fmt.Sprintf(c.variable(g.one("type(vw)'(%d)", "($bits(vw) - 7 + %d)", "((type(vw) == type(logic [6:0])) - 1 + %d)")), add), func(*tEnv) int { return add }}
		}
		return number(add)
	}
	switch g.r.Intn(4) {
	case 0:
		return plus("b", func(e *tEnv) int { return e.b })
	case 1:
		return plus("$bits(T)", func(e *tEnv) int { return e.t })
	}
	return plus("n", func(e *tEnv) int { return e.n })
}

// typ is a type that c may write.
func (g *through) typ(c *tClass, depth int) tExpr {
	k := g.r.Intn(5)
	if k < 2 && depth < 3 {
		if x, ok := g.other(c, depth, true); ok {
			return x
		}
	}
	if k == 2 && c.name != "" {
		if g.r.Intn(2) == 0 {
			return tExpr{"T", func(e *tEnv) int { return e.t }}
		}
		return tExpr{"U", func(e *tEnv) int { return e.u }}
	}
	if k == 3 && c.scope == "" {
		return tExpr{"Q", func(e *tEnv) int { return e.around["Q"] }}
	}
	if g.r.Intn(5) == 0 {
		// The type of a variable, which is not read (LRM 6.23).
		return tExpr{c.variable(g.one("type(vw)", "type(vw + vw)", "type(vw)")), func(*tEnv) int { return tVar }}
	}
	x := g.value(c, depth+1)
	return tExpr{fmt.Sprintf("logic [%s:0]", x.text), func(e *tEnv) int { return x.val(e) + 1 }}
}

// later reports whether ref, written in the generate loop, names a class of the
// module though the loop has one of that name further down. svparse looks up the
// base of a class, and the class a typedef stands for before "::", without
// regard to position (bugfix/extends-names-type-declared-below on the roadmap).
func (g *through) later(ref *tRef) bool {
	return g.inBlock[ref.to.name] && ref.to.scope == "" && !ref.to.block
}

// class writes a class in scope, which names those before it.
func (g *through) class(name, scope string, block bool) {
	c := &tClass{name: name, scope: scope, block: block, n: 1 + g.r.Intn(9), own: map[string]tExpr{}, handles: map[string]*tRef{}}
	g.classes = append(g.classes, c)
	add := g.r.Intn(5)
	c.b = tExpr{fmt.Sprintf("n * 2 + %d", add), func(e *tEnv) int { return e.n*2 + add }}
	c.t = tExpr{fmt.Sprintf("logic [n + %d:0]", add), func(e *tEnv) int { return e.n + add + 1 }}
	c.u = tExpr{"T", func(e *tEnv) int { return e.t }}
	if g.r.Intn(3) == 0 {
		c.b, c.t, c.u = number(4), tExpr{"byte", func(*tEnv) int { return 8 }}, tExpr{"shortint", func(*tEnv) int { return 16 }}
	}
	if scope == "" && g.r.Intn(3) == 0 {
		c.b = tExpr{"n + P", func(e *tEnv) int { return e.n + e.around["P"] }}
	}
	head := fmt.Sprintf("class %s #(int n = %d, type T = %s, int b = %s, type U = %s)", name, c.n, c.t.text, c.b.text, c.u.text)
	if g.r.Intn(3) == 0 {
		if c.base = g.ref(c, 1); c.base != nil && g.later(c.base) {
			c.base = nil
		}
		if c.base != nil && strings.HasPrefix(c.base.text, tUnit) {
			// svparse has no "$unit::" there yet
			// (bugfix/unit-scope-not-parsed on the roadmap).
			c.base = nil
		}
		if c.base != nil {
			head += " extends " + c.base.text
		}
	}
	body := []string{head + ";"}
	put := func(format string, args ...any) { body = append(body, " "+fmt.Sprintf(format, args...)) }
	owns := func() bool { return c.base == nil || g.r.Intn(3) == 0 }
	for i := range g.r.Intn(3) {
		if ref := g.virtual(c); ref != nil && g.r.Intn(3) == 0 {
			put("static virtual %s h%d;", ref.text, i)
			c.handles[fmt.Sprintf("h%d", i)] = ref
			continue
		}
		ref := g.ref(c, 1)
		if ref == nil {
			break
		}
		// Not one of the base's names, which its members may have to do with.
		if g.r.Intn(2) == 0 || g.later(ref) {
			put("static %s h%d;", ref.text, i)
			c.handles[fmt.Sprintf("h%d", i)] = ref
		} else {
			put("typedef %s H%d;", ref.text, i)
			c.handles[fmt.Sprintf("H%d", i)] = ref
		}
	}
	if owns() {
		x := g.value(c, 0)
		put("localparam int V = %s;", x.text)
		c.own["V"] = x
	}
	bare := func(name string) tExpr {
		return tExpr{name, func(e *tEnv) int { return e.member(name) }}
	}
	if owns() {
		x := g.typ(c, 0)
		put("typedef %s A;", x.text)
		c.own["A"] = x
	}
	// Its own name before "::" is the class being looked at (LRM 8.25.1).
	self := func(name string) tExpr {
		x := bare(name)
		if g.r.Intn(3) == 0 {
			x.text = c.name + "::" + x.text
		}
		return x
	}
	if owns() {
		x := bare("V")
		if _, own := c.own["V"]; !own {
			// slang finds no inherited name here, which is a fault of its own.
			x = tExpr{"n", func(e *tEnv) int { return e.n }}
		}
		put("typedef enum int {K%d = 0, L = 200 + %s} e%d;", len(g.classes), x.text, len(g.classes))
		c.own["L"] = tExpr{"", func(e *tEnv) int { return 200 + x.val(e) }}
	}
	if owns() {
		x := self("A")
		put("%s a;", x.text)
		c.own["a"] = x
	}
	if owns() {
		put("U v;")
		c.own["v"] = tExpr{"U", func(e *tEnv) int { return e.u }}
	}
	if owns() {
		x, y := self("V"), g.value(c, 1)
		put("static function int f(int x); return x * 2 + n + %s + (%s); endfunction", x.text, y.text)
		c.own["f"] = tExpr{"", func(e *tEnv) int { return 2 + e.n + x.val(e) + y.val(e) }}
	}
	if owns() {
		x := self("A")
		put("static function %s g(int x = 0); return 0; endfunction", x.text)
		c.own["g"] = x
	}
	if owns() {
		x, y := g.value(c, 1), g.typ(c, 1)
		put("class In; localparam int IV = V + %s; typedef %s IT; endclass", x.text, y.text)
		c.own["IV"] = tExpr{"", func(e *tEnv) int { return e.member("V") + x.val(e) }}
		c.own["IT"] = y
	}
	if owns() {
		x := g.value(c, 1)
		put("class Kn #(int k = n + %d); localparam int KV = V + k * 3 + %s; endclass", add, x.text)
		c.own["KV"] = tExpr{"", func(e *tEnv) int {
			k := e.n + add
			if e.k != nil {
				k = *e.k
			}
			return e.member("V") + k*3 + x.val(e)
		}}
	}
	g.lines = append(g.lines, strings.Join(body, "\n"), "endclass")
}

// iface writes an interface, which names the classes before it.
func (g *through) iface(name string) {
	c := &tClass{name: name, scope: tUnit, iface: true, n: 1 + g.r.Intn(9)}
	g.classes = append(g.classes, c)
	c.b = tExpr{"n * 2", func(e *tEnv) int { return e.n * 2 }}
	c.t = tExpr{"logic [n:0]", func(e *tEnv) int { return e.n + 1 }}
	c.u = tExpr{"T", func(e *tEnv) int { return e.t }}
	a := g.typ(c, 0)
	c.own = map[string]tExpr{"A": a, "a": a, "v": {"U", func(e *tEnv) int { return e.u }}}
	g.lines = append(g.lines, fmt.Sprintf("interface %s #(int n = %d, type T = %s, int b = %s, type U = %s);\n %s\n typedef %s A;\n A a;\n U v;\nendinterface",
		name, c.n, c.t.text, c.b.text, c.u.text, tVars, a.text))
}

func (g *through) design() {
	names := []string{"A1", "B1", "C1", "D1"}
	g.lines = append(g.lines, tShadows)
	for _, pkg := range []string{"p", "r"} {
		g.lines = append(g.lines, "package "+pkg+";", tVars)
		for _, n := range g.r.Perm(len(names))[:2+g.r.Intn(3)] {
			g.class(names[n], pkg, false)
		}
		g.lines = append(g.lines, "endpackage")
		for i := range g.r.Intn(3) {
			g.iface(fmt.Sprintf("I%s%d", pkg, i))
		}
	}
	g.lines = append(g.lines, tUnitVars)
	for _, n := range g.r.Perm(len(names))[:g.r.Intn(4)] {
		g.class(names[n], tUnit, false)
	}
	for i := range g.r.Intn(2) {
		g.iface(fmt.Sprintf("Iu%d", i))
	}
	g.lines = append(g.lines, "module s #(int P = 1, type Q = bit);", "localparam int M = P * 2 + 1;", tVars)
	for _, n := range g.r.Perm(len(names))[:g.r.Intn(4)] {
		g.class(names[n], "", false)
	}
	type inst struct{ p, q int }
	insts := []inst{{3, 7}, {6, 5}, {1, 1}}
	envs := func(block bool) (out []map[string]int) {
		for _, in := range insts {
			for q := range 2 {
				if q == 0 || block {
					out = append(out, map[string]int{"P": in.p, "Q": in.q, "M": in.p*2 + 1, "q": q + 2})
				}
			}
		}
		return out
	}
	id := 0
	checks := func(block bool, n int) {
		at := &tClass{block: block}
		for range n {
			x, ok := g.other(at, 0, false)
			if !ok {
				continue
			}
			id++
			g.lines = append(g.lines, fmt.Sprintf("localparam int X%d = %s;", id, x.text))
			for _, a := range envs(block) {
				is := fmt.Sprintf("P == %d", a["P"])
				label := fmt.Sprintf("%d.%d", id, a["P"])
				if block {
					is += fmt.Sprintf(" && q == %d", a["q"])
					label += fmt.Sprintf(".%d", a["q"])
				}
				g.lines = append(g.lines, fmt.Sprintf(`if (%s) begin if (X%d == %d) $warning("right %s"); else $error("wrong %s"); end`, is, id, x.val(&tEnv{around: a}), label, label))
				g.right = append(g.right, "$warning: right "+label)
			}
		}
	}
	checks(false, 3+g.r.Intn(4))
	if g.r.Intn(2) == 0 {
		g.lines = append(g.lines, "for (genvar q = 2; q < 4; q++) begin : gen")
		in := g.r.Perm(len(names))[:1+g.r.Intn(2)]
		g.inBlock = map[string]bool{}
		for _, n := range in {
			g.inBlock[names[n]] = true
		}
		for _, n := range in {
			g.class(names[n], "", true)
		}
		checks(true, 2+g.r.Intn(3))
		if g.r.Intn(2) == 0 {
			g.lines = append(g.lines, tShadows)
		}
		g.lines = append(g.lines, "end")
	}
	g.lines = append(g.lines, "endmodule", "module m; s #(3, logic [6:0]) u3(); s #(.P(6), .Q(logic [4:0])) u6(); s u1(); endmodule")
}
