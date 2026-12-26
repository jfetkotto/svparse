// Package specgen makes random designs, for tests, of classes of a few names,
// declared at several levels, before and after their uses, with and without
// forward typedefs, and imported. What each design should be reported for is
// worked out here from the LRM alone: names by position (26.3), specializations
// by value (8.25), generate blocks as selected (27.5). svparse is not asked.
package specgen

import (
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

type genClass struct {
	name      string
	in        *genScope
	line      int // where it is written, all on a line of its own
	form      int
	w         int
	ref       *genClass // the class its A needs, as its name means there
	arg       string    // the value it gives that: i, i+1, i-1 or a number
	named     *genClass // ref, or what a class whose A needs none gives its base
	valueRef  *genClass // the class its V needs, nil for none
	def       int
	inherited bool // A comes from the base, which is given it
	loops     int  // how often its function names the class its A needs
}

const (
	formLeaf   = iota
	formNamed  // typedef X#(e)::A A;
	formSized  // typedef logic [$bits(X#(e)::A):0] A;
	formGuard  // a constant function that stops at 0, and typedef logic [f():0] A;
	formBase   // extends Base#(X#(e)::A), with an A of its own or the base's
	formAround // formGuard that stops at the K of the module around
	formLoop   // a constant function that asks for the size in a loop, with no guard
	forms
)

type genScope struct {
	up      *genScope
	module  bool
	decl    []*genClass
	forward map[string]int // the line of "typedef class C;"
	imports []genImport
}

type genImport struct {
	line int
	from *genScope
	name string // empty for a wildcard
}

// Ref says that the body of the class on line At names the one on line To.
type Ref struct{ At, To int }

// Design is one of the designs and what is to be reported for it.
type Design struct {
	r     *rand.Rand
	lines []string
	k     int // the K that every instance of the module has
	// Want is the errors by line, Right the checks that must say so, Maybe the
	// lines where an error is right but none is promised.
	Want  map[int]string
	Maybe map[int]bool
	Right []string
	// all is every class. Quiet counts the uses that have no size and are not
	// to be reported, Hidden the names a later class of the same name was passed
	// over for, and later fills in the uses.
	all    []*genClass
	Quiet  int
	Hidden int
	// Instances is how many there are of the module, if many.
	Instances int
	// Refs are the classes the classes name, but for Base.
	Refs  []Ref
	later []func()
}

func (g *Design) line() int { return len(g.lines) + 1 }

func (g *Design) add(format string, args ...any) int {
	g.lines = append(g.lines, fmt.Sprintf(format, args...))
	return len(g.lines)
}

// find is what name means at line in s (LRM 26.3).
func (g *Design) find(s *genScope, name string, line int) *genClass {
	for ; s != nil; s = s.up {
		for _, c := range s.decl {
			if f, fwd := s.forward[name]; c.name == name && (c.line <= line || fwd && f < line) {
				return c
			}
		}
		for _, wild := range []bool{false, true} {
			for _, im := range s.imports {
				if im.line < line && (im.name == "") == wild && (wild || im.name == name) {
					for _, c := range im.from.decl {
						if c.name == name {
							return c
						}
					}
				}
			}
		}
	}
	return nil
}

var genNames = []string{"C", "D", "E"}

// classes makes n classes in s. What they name is chosen once all of them have
// a place (write).
func (g *Design) classes(s *genScope, n int) {
	s.forward = map[string]int{}
	names := slices.Clone(genNames)
	g.r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	names = names[:n]
	for _, name := range names {
		if g.r.Intn(3) == 0 {
			s.forward[name] = g.add("typedef class %s;", name)
		}
	}
	for _, name := range names {
		c := &genClass{name: name, in: s, w: 10 + g.r.Intn(200), def: []int{0, 5, -1, 1500}[g.r.Intn(4)]}
		c.line = g.add("")
		s.decl = append(s.decl, c)
		g.all = append(g.all, c)
	}
}

// write fills in the class c.
func (g *Design) write(c *genClass) {
	pick := func() (string, *genClass) {
		var names []string
		for _, n := range genNames {
			if g.find(c.in, n, c.line) != nil {
				names = append(names, n)
			}
		}
		n := names[g.r.Intn(len(names))]
		to := g.find(c.in, n, c.line)
		for s := c.in; s != nil; s = s.up {
			for _, o := range s.decl {
				if o.name == n && o != to && o.line > c.line {
					g.Hidden++ // a later one is passed over
				}
			}
		}
		return n, to
	}
	c.form, c.inherited, c.valueRef = g.r.Intn(forms), false, nil
	around := c.in
	for around != nil && !around.module {
		around = around.up
	}
	if c.form == formAround && around == nil {
		c.form = formGuard
	}
	name, to := pick()
	c.ref, c.named = to, to
	c.arg = []string{"i", "i", "i+1", "i-1", "2"}[g.r.Intn(5)]
	value := strconv.Itoa(c.w)
	if g.r.Intn(3) == 0 {
		n, v := pick()
		c.valueRef = v
		value = n + "#(i)::V + 1"
	}
	own := fmt.Sprintf("typedef logic [%d+i:0] A;", c.w)
	var base, body string
	switch c.form {
	case formLeaf:
		c.ref, c.named = nil, nil
		body = own
	case formNamed:
		body = fmt.Sprintf("typedef %s#(%s)::A A;", name, c.arg)
	case formSized:
		body = fmt.Sprintf("typedef logic [$bits(%s#(%s)::A):0] A;", name, c.arg)
	case formBase:
		base = fmt.Sprintf(" extends Base#(%s#(%s)::A)", name, c.arg)
		if c.inherited = g.r.Intn(2) == 0; !c.inherited {
			body = own
			c.ref = nil
		}
	case formLoop:
		c.loops = []int{0, 1, 3, 40, 300}[g.r.Intn(5)]
		if g.r.Intn(20) == 0 && g.Instances == 0 {
			c.loops = 70000 // for each instance it would take minutes
		}
		loop := fmt.Sprintf("for (int k = 0; k < %d; k++)", c.loops)
		if c.loops == 300 {
			loop = "for (int j = 0; j < 20; j++) for (int k = 0; k < 15; k++)"
		}
		q := fmt.Sprintf("$bits(%s#(%s)::A)", name, c.arg)
		fn := []string{"%s s = %s; return s;", "%s s += %s; return s / " + strconv.Itoa(max(c.loops, 1)) + ";"}[g.r.Intn(2)]
		body = "typedef logic [f():0] A; static function int f(); int s; s = 0; " + fmt.Sprintf(fn, loop, q) + " endfunction"
	default:
		c.arg = "i-1"
		stop := "i == 0"
		if c.form == formAround {
			stop = "i == K"
		}
		q := []string{"$bits(%s#(i-1)::A)", "$bits(type(%s#(i-1)::A))"}[g.r.Intn(2)]
		q = fmt.Sprintf(q, name)
		fn := []string{"return (%s) ? 0 : %s;", "if (%s) return 0; return %s;"}[g.r.Intn(2)]
		body = "typedef logic [f():0] A; static function int f(); " + fmt.Sprintf(fn, stop, q) + " endfunction"
	}
	g.lines[c.line-1] = fmt.Sprintf("class %s #(int i = %d)%s; %s localparam int V = %s; endclass", c.name, c.def, base, body, value)
}

func argValue(arg string, i int) int {
	switch arg {
	case "i":
		return i
	case "i+1":
		return i + 1
	case "i-1":
		return i - 1
	}
	n, _ := strconv.Atoi(arg)
	return n
}

// declared reports whether the A of c needs itself for every value.
func (c *genClass) declared() bool {
	n := c
	for range 100 {
		if n.form != formNamed && n.form != formSized {
			return false
		}
		if n = n.ref; n == c {
			return true
		}
	}
	return false
}

type answer int

const (
	known   answer = iota // it has a size
	endless               // too deep, or it needs itself for these values
	silent                // its declaration's fault
)

// size is that of c#(i)::A.
func (g *Design) size(c *genClass, i int) (int, answer) {
	type step struct {
		c *genClass
		i int
	}
	seen := map[step]bool{}
	// Every class on a way round has been met long before 5000 steps.
	for plus := 0; ; plus++ {
		switch {
		case c.declared():
			return 0, silent
		case len(seen) > 5000 || seen[step{c, i}]:
			return 0, endless
		}
		seen[step{c, i}] = true
		switch c.form {
		case formBase:
			if c.inherited {
				plus-- // the size of what the base is given
				break
			}
			fallthrough
		case formLeaf:
			if n := c.w + i; n < 0 {
				return plus + 1 - n, known
			}
			return plus + c.w + i + 1, known
		case formGuard:
			if i == 0 {
				return plus + 1, known
			}
		case formAround:
			if i == g.k {
				return plus + 1, known
			}
		case formLoop:
			if c.loops == 0 {
				return plus + 1, known
			}
		case formNamed:
			plus--
		}
		c, i = c.ref, argValue(c.arg, i)
	}
}

// use writes a variable of a type of a class in s, whose value arg is i.
// selected is false in a generate block that is not there. The line is filled
// in once the classes are.
func (g *Design) use(s *genScope, arg string, i int, selected bool) {
	at := g.add("")
	g.later = append(g.later, func() {
		var names []string
		for _, n := range genNames {
			if g.find(s, n, at) != nil {
				names = append(names, n)
			}
		}
		if len(names) == 0 {
			return
		}
		name := names[g.r.Intn(len(names))]
		size, what := g.size(g.find(s, name, at), i)
		text := fmt.Sprintf("%s#(%s)::A x%d;", name, arg, at)
		switch {
		case what == known && selected:
			text += fmt.Sprintf(` if ($bits(x%d) != %d) $error("w"); else $warning("right %d");`, at, size, at)
			g.Right = append(g.Right, fmt.Sprintf("$warning: right %d", at))
		case what == endless && selected:
			g.Want[at] = "a use without end"
		case what != known:
			g.Quiet++
		}
		g.lines[at-1] = text
	})
}

// uses writes a few uses in s with the value i, which the names in args have.
func (g *Design) uses(s *genScope, args []string, i int, selected bool) {
	for range 1 + g.r.Intn(3) {
		if g.r.Intn(4) == 0 {
			n := []int{0, 2, 4, -1}[g.r.Intn(4)]
			g.use(s, strconv.Itoa(n), n, selected)
			continue
		}
		g.use(s, args[g.r.Intn(len(args))], i, selected)
	}
}

// New is the design of the seed.
func New(seed int64) *Design {
	g := &Design{r: rand.New(rand.NewSource(seed)), Want: map[int]string{}, Maybe: map[int]bool{}}
	r := g.r
	calm := r.Intn(3) != 0 // no type of it needs itself by its declaration
	g.add("class Base #(type T = int); typedef T A; endclass")
	unit := &genScope{}
	if r.Intn(2) == 0 {
		g.classes(unit, 1+r.Intn(2))
	}
	// A package does not see the compilation unit (LRM 26.2).
	pkg := &genScope{}
	g.add("package p;")
	g.add("class Base #(type T = int); typedef T A; endclass")
	g.classes(pkg, 1+r.Intn(3))
	g.add("endpackage")

	// The module that uses them gets its value n from the top, in one of a few
	// ways, and its default is not used.
	n := []int{3, 1, 0, 7, -2}[r.Intn(5)]
	unused := []int{-1, 1500, -7}[r.Intn(3)]
	mod := &genScope{up: unit, module: true}
	args := []string{"N", "M"}
	list := fmt.Sprintf("int N = %d, int Z = 0", unused)
	if r.Intn(2) == 0 {
		list += ", localparam int L = N"
		args = append(args, "L")
	}
	g.add("module n #(%s, parameter int K = 1500);", list)
	g.add("localparam int M = N;")
	own := r.Intn(4)
	switch r.Intn(3) {
	case 0:
		own = 0 // a name declared where it is imported is another matter
		mod.imports = append(mod.imports, genImport{g.add("import p::*;"), pkg, ""})
	case 1:
		own = 0
		for _, c := range pkg.decl {
			if r.Intn(2) == 0 {
				mod.imports = append(mod.imports, genImport{g.add("import p::%s;", c.name), pkg, c.name})
			}
		}
	}
	g.classes(mod, min(own, 3))
	g.uses(mod, args, n, true)
	s, open, selected := mod, 0, true
	for range r.Intn(4) {
		s = &genScope{up: s}
		label := "g" + strconv.Itoa(open)
		in := args
		switch r.Intn(6) {
		case 0, 1:
			g.add("if (N == %d) begin : %s", n, label)
		case 2:
			g.add("case (M) %d: begin : %s", n, label)
		case 3:
			g.add("for (genvar v%d = N; v%d < N + 1; v%d++) begin : %s", open, open, open, label)
			in = append(slices.Clone(args), "v"+strconv.Itoa(open))
		case 4:
			g.add("if (N != %d) begin : %s", n, label)
			selected = false
		case 5:
			g.add("for (genvar v%d = 0; v%d > N * N; v%d++) begin : %s", open, open, open, label)
			selected = false
		}
		open++
		if r.Intn(3) == 0 {
			g.uses(s, in, n, selected) // before the declarations of its scope
		}
		g.classes(s, r.Intn(4))
		g.uses(s, in, n, selected)
		args = in
	}
	for k := open - 1; k >= 0; k-- {
		end := "end"
		for i := len(g.lines) - 1; i >= 0; i-- {
			if strings.HasSuffix(g.lines[i], ": g"+strconv.Itoa(k)) {
				if strings.HasPrefix(g.lines[i], "case") {
					end = "end endcase"
				}
				break
			}
		}
		g.add("%s", end)
	}
	g.add("endmodule")
	// K is the default of n, or given to every instance.
	g.k = []int{1500, 0, -1, 2}[r.Intn(4)]
	k := ""
	if g.k != 1500 {
		k = fmt.Sprintf(", .K(%d)", g.k)
	}
	switch r.Intn(5) {
	case 3:
		// Z makes each of them another instance.
		g.Instances = []int{50, 50, 50, 1000}[r.Intn(4)]
		g.add("module m; for (genvar q = 0; q < %d; q++) begin : many n #(.N(%d), .Z(q)%s) u(); end endmodule", g.Instances, n, k)
	case 4:
		g.Instances = 100
		g.add("module m; n #(.N(%d)%s) u [%d] (); endmodule", n, k, g.Instances)
	case 0:
		g.add("module m; n #(.N(%d)%s) u(); endmodule", n, k)
	case 1:
		g.add("module o #(int P = %d); localparam int Q = P + 1; n #(.N(Q)%s) u(); endmodule", unused, k)
		g.add("module m; o #(.P(%d)) u(); endmodule", n-1)
	case 2:
		g.add("module m; n u(); defparam u.N = %d; defparam u.K = %d; endmodule", n, g.k)
	}
	for _, c := range g.all {
		g.write(c)
		for calm && c.declared() {
			g.write(c)
		}
	}
	for _, f := range g.later {
		f()
	}
	for _, c := range g.all {
		if c.declared() {
			g.Want[c.line] = "a type that needs itself"
		}
		// Whether a value that needs itself is met is not said here.
		v := c
		for range 100 {
			if v = v.valueRef; v == nil {
				break
			}
		}
		g.Maybe[c.line] = v != nil
		for _, to := range []*genClass{c.named, c.valueRef} {
			if to != nil {
				g.Refs = append(g.Refs, Ref{c.line, to.line})
			}
		}
	}
	return g
}

// Loops is the most times that a function of a class asks for one size.
func (g *Design) Loops() (n int) {
	for _, c := range g.all {
		if c.form == formLoop {
			n = max(n, c.loops)
		}
	}
	return n
}

// Source is its text.
func (g *Design) Source() string { return strings.Join(g.lines, "\n") + "\n" }

// Numbered is src with its line numbers.
func Numbered(src string) string {
	var b strings.Builder
	for i, l := range strings.Split(strings.TrimSpace(src), "\n") {
		fmt.Fprintf(&b, "%3d %s\n", i+1, l)
	}
	return b.String()
}
