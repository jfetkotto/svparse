package lint

import (
	"cmp"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/sema"
)

func init() {
	Register(Rule{
		Name:     "overlapping-drivers",
		Doc:      "two processes drive overlapping bits or elements of one variable, where one is a continuous assignment or an always_comb, always_latch or always_ff (LRM 6.5, 9.2.2)",
		Severity: diag.Warning,
		Check:    checkMultipleDrivers,
	})
}

// selLevel is one step of a write target below the variable: a struct member,
// or a constant bit/element interval [lo, hi].
type selLevel struct {
	field  string
	lo, hi int64
}

// driver is one write to part of a variable by one process.
type driver struct {
	proc   ast.Node // the assign or always that owns the write
	strong bool     // continuous assignment or always_comb/latch/ff
	kind   string
	at     ast.Position
	region []selLevel
}

type driverKey struct {
	owner *elab.Node
	sym   *sema.Symbol
}

// checkMultipleDrivers finds partial writes that overlap. sema reports a
// whole-variable write combined with any other driver as an error; what is left
// is the per-bit case ("assign v[3:0] = a; assign v[5:2] = b;"), which needs
// constant selects, so it is evaluated per instance and generate iteration, with
// the genvars and parameters of that node. A select that is not constant is
// skipped rather than guessed at, so findings are certain overlaps.
func checkMultipleDrivers(c *Context) {
	if c.Design == nil {
		return
	}
	drivers := map[driverKey][]driver{}
	var order []driverKey
	// collect records the writes of one node's body, and reports whether
	// binding them read a hierarchical name, which can differ between
	// instances of one specialization.
	collect := func(n, owner *elab.Node) (hierarchical bool) {
		if n.Scope == nil || n.Env == nil || !c.bodyWanted(n) {
			return false
		}
		var body []ast.Decl
		if d, ok := n.Decl.(*ast.GenerateBlock); ok {
			body = d.Body
		} else if n.Def != nil {
			if cont, ok := n.Def.Decl.(*ast.Container); ok {
				body = cont.Body
			}
		}
		col := &driverCollector{c: c, node: n, inst: c.Model.NewInstance(n.Env), owner: owner, out: drivers, order: &order}
		for _, d := range body {
			ast.Walk(col, d)
		}
		return col.inst.UsedHierarchy()
	}
	// The writes of an instance and of the generate blocks inside it are
	// compared together, so an instance is analysed whole, once for each
	// specialization (as computeWidths does per node): its findings are
	// reported by source position, so another instance like it finds the same.
	// Evaluating every select of every instance again was most of the lint
	// stage on blackparrot.
	analysed := map[string]bool{}
	var visit func(owner *elab.Node)
	visit = func(owner *elab.Node) {
		if c.Cancelled() {
			return
		}
		var blocks, instances []*elab.Node
		var gather func(n *elab.Node)
		gather = func(n *elab.Node) {
			for _, ch := range n.Children {
				if ch.Def != nil {
					instances = append(instances, ch)
				} else {
					blocks = append(blocks, ch)
					gather(ch)
				}
			}
		}
		gather(owner)
		key := specializationKey(owner)
		if key == "" || !analysed[key] {
			hierarchical := collect(owner, owner)
			for _, b := range blocks {
				hierarchical = collect(b, owner) || hierarchical
			}
			if key != "" && !hierarchical {
				analysed[key] = true
			}
		}
		for _, in := range instances {
			visit(in)
		}
	}
	for _, top := range c.Design.Tops {
		visit(top)
	}
	type pair struct{ a, b ast.Position }
	seen := map[pair]bool{}
	for _, key := range order {
		// One statement may write through many generate iterations, so it is the
		// statements that are paired, not their writes.
		for _, o := range overlappingStatements(c, byStatement(drivers[key])) {
			late, early := o.late, o.early
			if seen[pair{early.at, late.at}] {
				continue
			}
			seen[pair{early.at, late.at}] = true
			c.ReportRelated(late.at, []diag.Related{{Range: early.at, Message: "the other driver"}},
				"bits of %q are driven by %s and by %s", key.sym.Name, describe(early.kind), describe(late.kind))
		}
		if c.Cancelled() {
			return
		}
	}
}

// overlap is a statement and the earliest earlier statement whose writes
// overlap its own.
type overlap struct{ late, early driver }

// overlappingStatements finds the statements of one variable that overlap an
// earlier one, in order of position. Two statements overlap when they are in
// different processes, one of them is strong, and some write of one can name
// the same bits as some write of the other (LRM 6.5, 9.2.2). Pairing each
// statement with every other was quadratic in their number, which a register
// map written bit by bit reaches. Statements that cannot overlap are told apart
// first (see clusters), and each statement is reported once, against the
// earliest one it overlaps, so a write that breaks the rule is still reported.
func overlappingStatements(c *Context, groups [][]driver) []overlap {
	var out []overlap
	for _, cluster := range clusters(groups, allOf(len(groups)), 0) {
		slices.SortFunc(cluster, func(x, y int) int {
			a, b := groups[x][0].at, groups[y][0].at
			switch {
			case before(a, b):
				return -1
			case before(b, a):
				return 1
			}
			return cmp.Compare(x, y)
		})
		for j := 1; j < len(cluster) && !c.Cancelled(); j++ {
			for i := 0; i < j; i++ {
				a, b := groups[cluster[i]][0], groups[cluster[j]][0]
				if a.proc == b.proc || !(a.strong || b.strong) {
					continue
				}
				if meet(c, groups[cluster[i]], groups[cluster[j]], 0) {
					out = append(out, overlap{late: b, early: a})
					break
				}
			}
		}
	}
	return out
}

func allOf(n int) []int {
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	return all
}

// clusters splits statements (indexes into groups) into sets such that two
// statements whose writes overlap are always in the same set; it never needs
// to be exact, only never to separate statements that overlap. Statements are
// joined when they write the same struct member or bit ranges that touch at
// depth, and each set is split again at the next level. A write that stops
// above depth covers everything below it, so the set is kept whole. Sets of
// one statement are dropped: they overlap nothing.
func clusters(groups [][]driver, members []int, depth int) [][]int {
	if len(members) < 2 {
		return nil
	}
	parent := make([]int, len(members))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(x, y int) { parent[find(x)] = find(y) }
	type span struct {
		lo, hi int64
		m      int
	}
	var spans []span
	field := map[string]int{}
	for m, g := range members {
		for _, d := range groups[g] {
			if len(d.region) <= depth {
				return [][]int{members}
			}
			l := d.region[depth]
			if l.field != "" {
				if first, ok := field[l.field]; ok {
					union(first, m)
				} else {
					field[l.field] = m
				}
				continue
			}
			// A reversed range is taken as its span: sets may only be too big.
			spans = append(spans, span{min(l.lo, l.hi), max(l.lo, l.hi), m})
		}
	}
	slices.SortFunc(spans, func(x, y span) int { return cmp.Compare(x.lo, y.lo) })
	// Spans that touch form a run; a statement with a span in a run joins it.
	for i, top := 1, int64(0); i <= len(spans); i++ {
		if i == 1 {
			top = spans[0].hi
		}
		if i == len(spans) {
			break
		}
		if spans[i].lo <= top {
			union(spans[i-1].m, spans[i].m)
			top = max(top, spans[i].hi)
		} else {
			top = spans[i].hi
		}
	}
	sets := map[int][]int{}
	for m, g := range members {
		r := find(m)
		sets[r] = append(sets[r], g)
	}
	var out [][]int
	for _, set := range sets {
		out = append(out, clusters(groups, set, depth+1)...)
	}
	return out
}

// byStatement groups the writes of a variable by the assignment target that
// makes them, in the order first seen.
func byStatement(ds []driver) [][]driver {
	type statement struct {
		proc ast.Node
		at   ast.Position
	}
	index := map[statement]int{}
	var groups [][]driver
	for _, d := range ds {
		k := statement{d.proc, d.at}
		i, ok := index[k]
		if !ok {
			i = len(groups)
			index[k] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], d)
	}
	return groups
}

// meet reports whether any region of a overlaps any of b, given that all of
// them agree above depth. Comparing each with each is quadratic in the number
// of iterations, so the two are first divided by the select at depth.
func meet(c *Context, a, b []driver, depth int) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	if len(a) <= 64/len(b) {
		return anyOverlap(c, a, b)
	}
	type sides struct{ a, b []driver }
	type entry struct {
		d     driver
		fromB bool
	}
	fields := map[string]*sides{}
	var ranges []entry
	for side, ds := range [2][]driver{a, b} {
		for _, d := range ds {
			if len(d.region) == depth {
				return true // it covers whatever the other side writes
			}
			if name := d.region[depth].field; name == "" {
				ranges = append(ranges, entry{d, side == 1})
			} else {
				f := fields[name]
				if f == nil {
					f = &sides{}
					fields[name] = f
				}
				if side == 1 {
					f.b = append(f.b, d)
				} else {
					f.a = append(f.a, d)
				}
			}
		}
	}
	for _, f := range fields {
		if meet(c, f.a, f.b, depth+1) {
			return true
		}
	}
	slices.SortFunc(ranges, func(x, y entry) int { return cmp.Compare(x.d.region[depth].lo, y.d.region[depth].lo) })
	// Each run of ranges that touch one another is separate from the rest.
	for start := 0; start < len(ranges) && !c.Cancelled(); {
		first := ranges[start].d.region[depth]
		top, same, end := first.hi, true, start
		var run sides
		for ; end < len(ranges) && ranges[end].d.region[depth].lo <= top; end++ {
			r := ranges[end].d.region[depth]
			top, same = max(top, r.hi), same && r.lo == first.lo && r.hi == first.hi
			if ranges[end].fromB {
				run.b = append(run.b, ranges[end].d)
			} else {
				run.a = append(run.a, ranges[end].d)
			}
		}
		// A reversed range touches nothing, not even the next like it.
		start = max(end, start+1)
		switch {
		case same && meet(c, run.a, run.b, depth+1):
			return true
		case !same && anyOverlap(c, run.a, run.b):
			return true
		}
	}
	return false
}

// anyOverlap is meet by comparing each region of a with each of b.
func anyOverlap(c *Context, a, b []driver) bool {
	for _, x := range a {
		if c.Cancelled() {
			return false
		}
		for _, y := range b {
			if overlaps(x.region, y.region) {
				return true
			}
		}
	}
	return false
}

func before(a, b ast.Position) bool {
	return a.Line < b.Line || (a.Line == b.Line && a.Character < b.Character)
}

func describe(kind string) string {
	if kind == "continuous" {
		return "a continuous assignment"
	}
	return kind
}

// overlaps reports whether two target regions can name the same storage. A
// region that ends first covers everything below it, so only the shared levels
// are compared; levels of different shapes (a member against a bit select) are
// not compared.
func overlaps(a, b []selLevel) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := a[i], b[i]
		if (x.field != "") != (y.field != "") {
			return false
		}
		if x.field != "" {
			if x.field != y.field {
				return false
			}
			continue
		}
		if x.hi < y.lo || y.hi < x.lo {
			return false
		}
	}
	return true
}

type driverCollector struct {
	c     *Context
	node  *elab.Node
	inst  *sema.Instance
	owner *elab.Node
	out   map[driverKey][]driver
	order *[]driverKey
	// proc, kind and strong describe the enclosing always; proc is nil
	// outside one.
	proc   ast.Node
	kind   string
	strong bool
	local  map[string]bool
}

func (w *driverCollector) Visit(n ast.Node) ast.Visitor {
	if n == nil || w.c.Cancelled() {
		return nil
	}
	switch n := n.(type) {
	case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
		return nil // elaborated as nodes of their own
	case *ast.Always:
		sub := *w
		sub.proc, sub.kind, sub.local = n, n.Kind, localNames(n.Body)
		sub.strong = n.Kind == "always_comb" || n.Kind == "always_latch" || n.Kind == "always_ff"
		return &sub
	case *ast.ContinuousAssign:
		for i := range n.Assigns {
			w.record(&n.Assigns[i], n.Assigns[i].LHS, "continuous", true)
		}
		return nil
	case *ast.Assign:
		if w.proc != nil {
			w.record(w.proc, n.LHS, w.kind, w.strong)
		}
	}
	return w
}

// record notes the write of one assignment target (each element of a
// concatenation separately).
func (w *driverCollector) record(proc ast.Node, lhs ast.Expr, kind string, strong bool) {
	if cat, ok := lhs.(*ast.Concat); ok {
		for _, el := range cat.Elems {
			w.record(proc, el, kind, strong)
		}
		return
	}
	name, region, ok := w.target(lhs)
	if !ok || w.local[name] {
		return
	}
	sym := w.node.Scope.Lookup(name).Symbol
	if sym == nil || !isVariable(sym) {
		return
	}
	key := driverKey{w.owner, sym}
	if _, seen := w.out[key]; !seen {
		*w.order = append(*w.order, key)
	}
	w.out[key] = append(w.out[key], driver{proc: proc, strong: strong, kind: kind, at: lhs.Pos(), region: region})
}

// target resolves an assignment target to its variable name and the constant
// selects below it, outermost first. It fails for a select that is not
// constant, so the write is left out of the comparison.
func (w *driverCollector) target(e ast.Expr) (string, []selLevel, bool) {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name, nil, true
	case *ast.Paren:
		return w.target(e.X)
	case *ast.MemberSelect:
		name, r, ok := w.target(e.X)
		return name, append(r, selLevel{field: e.Member}), ok
	case *ast.Index:
		name, r, ok := w.target(e.X)
		if !ok {
			return "", nil, false
		}
		i, ok := w.constant(e.Index)
		return name, append(r, selLevel{lo: i, hi: i}), ok
	case *ast.RangeSelect:
		name, r, ok := w.target(e.X)
		if !ok {
			return "", nil, false
		}
		l, ok1 := w.constant(e.Left)
		rt, ok2 := w.constant(e.Right)
		if !ok1 || !ok2 {
			return "", nil, false
		}
		switch e.Kind {
		case ast.RangePlus:
			return name, append(r, selLevel{lo: l, hi: l + rt - 1}), rt > 0
		case ast.RangeMinus:
			return name, append(r, selLevel{lo: l - rt + 1, hi: l}), rt > 0
		}
		return name, append(r, selLevel{lo: min(l, rt), hi: max(l, rt)}), true
	}
	return "", nil, false
}

func (w *driverCollector) constant(e ast.Expr) (int64, bool) {
	c, ds := w.inst.Eval(w.node.Scope, e)
	if len(ds) != 0 {
		return 0, false
	}
	return c.Int64()
}

var netTypeNames = map[string]bool{
	"wire": true, "tri": true, "wand": true, "wor": true, "triand": true, "trior": true,
	"tri0": true, "tri1": true, "supply0": true, "supply1": true, "uwire": true, "trireg": true,
}

// isVariable reports whether the symbol is a variable rather than a net, whose
// several drivers are resolved and legal (LRM 6.5).
func isVariable(sym *sema.Symbol) bool {
	switch sym.Kind {
	case sema.SymVariable:
		v, ok := sym.Decl.(*ast.Variable)
		return !ok || (v.NetQualifier == "" && !netTypeNames[v.Type.Name])
	case sema.SymPort:
		p := sym.Port
		if p == nil || p.Direction == ast.DirInout {
			return false
		}
		if v, ok := sym.Redeclared.(*ast.Variable); ok {
			return !netTypeNames[v.Type.Name]
		}
		return p.Type.Name != "" && !netTypeNames[p.Type.Name]
	}
	return false
}
