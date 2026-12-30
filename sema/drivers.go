package sema

import (
	"cmp"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// Who drives a variable, or a uwire net, and which part of it (LRM 6.5, 6.6.2,
// 9.2.2, 11.5.3).
//
// The writes of a design element are read from its text once (elementDrivers),
// and judged by one rule (conflictsOf) in two places. CheckStatements has what
// is wrong wherever it is written: with any value of the parameters, whatever the
// generate constructs make. All else is for elaboration (Model.Drivers): an
// index that rests on a parameter or genvar has the value of each instance and
// iteration (LRM 23.10, 27.4), and a write in a generate block is there if the
// block is (LRM 27.5), as is one in a nested module if that has an instance (LRM
// 23.4), and as many times as there are of them.

// write is one assignment to a variable made by a process.
type write struct {
	kind  string   // "continuous", "port", "always_comb", "always_ff", "always_latch", "always", "initial", "final", or "call" for a function called in a continuous assignment
	proc  ast.Node // the process or assignment; two writes from one proc are not a conflict
	whole bool     // the whole variable, not a bit, part or element of it
	// path is which part, when not whole (see writePath), and open that a step
	// of it rests on what an instance or generate block decides.
	path []step
	open bool
	part ast.Expr // the expression with the selects of path
	at   ast.Position
	// scope is where the write is, and in where the names of its path are: a
	// function's for what a process writes by calling it. lhs is the assignment
	// target there.
	scope, in *Scope
	lhs       ast.Expr
	// home is the scope that proc is in.
	home *Scope
	// via is the function that the write is in, if the process calls one.
	via *calledFunction
}

func (w *write) exclusive() bool {
	return w.kind == "continuous" || w.kind == "port" || exclusiveKind(w.kind)
}

// writeKey says which write of a variable is reported.
type writeKey struct {
	sym  *Symbol
	proc ast.Node
	at   ast.Position
}

// key is that of w, a write of sym. Those in functions are one for each process: which
// call is named depends on the instance.
func (w *write) key(sym *Symbol) writeKey {
	if w.via != nil {
		return writeKey{sym: sym, proc: w.proc}
	}
	return writeKey{sym, w.proc, w.at}
}

// driven is a variable with writes that elaboration has to judge.
type driven struct {
	sym    *Symbol
	writes []write
	// by holds the writes by the scope of the design element or generate block
	// that each is in.
	by map[*Scope][]int
}

// foundConflict is a conflict that the text shows.
type foundConflict struct {
	sym *Symbol
	conflict
}

// elementDrivers is what the text of a design element says of drivers. It is
// not changed once made, but for disabling, which has its own lock.
type elementDrivers struct {
	found []foundConflict
	// open holds the variables left to elaboration, by the module or generate
	// block that declares them, and outside those of a package or $unit that the
	// element writes: others may write them too.
	open    map[*Scope][]*driven
	outside []*driven
	// nested is set if the element declares others.
	nested bool
	// blocks holds its generate blocks.
	blocks map[*Scope]genBlock
	// scope and decls are what was read, and disabling what ends processes there.
	scope     *Scope
	decls     []ast.Decl
	disabling disabling
}

// driversEntry makes the elementDrivers of one element, once. el is nil until it is made:
// the next Model looks here while this one is still asked (see keepDrivers).
type driversEntry struct {
	once sync.Once
	el   atomic.Pointer[elementDrivers]
}

// elementDrivers is that of def, whose scope is s. It is the same for everyone
// who asks, so it is kept without a claim.
func (m *Model) elementDrivers(def *Definition, s *Scope) *elementDrivers {
	x, ok := m.drivers.Load(s)
	if !ok {
		x, _ = m.drivers.LoadOrStore(s, &driversEntry{})
	}
	ent := x.(*driversEntry)
	ent.once.Do(func() { ent.el.Store(m.findDrivers(s, []ast.Decl{def.Decl})) })
	return ent.el.Load()
}

// keepDrivers takes over from pm what it found for the scopes that m has kept.
// The text of an element is as it was then, and so is every package. What may
// differ are the other elements that it names in some way, such as those it instantiates,
// whose ports say what is written (see affected). What pm has not finished is left out, for
// m to find itself if it is asked.
func (m *Model) keepDrivers(pm *Model) {
	some := false
	pm.drivers.Range(func(_, _ any) bool { some = true; return false })
	if !some {
		return
	}
	paths, all := m.affected(pm)
	if all {
		return
	}
	for def, s := range m.defs {
		if pm.defs[def] != s || paths[def.File] {
			continue
		}
		x, ok := pm.drivers.Load(s)
		if !ok {
			continue
		}
		ent := x.(*driversEntry)
		el := ent.el.Load()
		if el == nil || el.nested {
			continue // a bind anywhere may have a say in what is nested
		}
		m.drivers.Store(s, ent)
	}
}

// made is those of ws that are made for all that c, the checker of each, knows, and of
// each the elements that are. Those in an always_comb, always_latch or always_ff are
// left as the text has them unless all is set (see guard and walkLoops). left is set if the
// parameters have a say in that, or in the elements, and no values.
func made(ws []placedWrite, all bool, c func(placedWrite) *checker, known guardTrees) (out []placedWrite, left bool) {
	for _, w := range ws {
		at := w.spot()
		if at == nil {
			out = append(out, w)
			continue
		}
		c := c(w)
		p, t := c.guards(at, known)
		if !all && exclusiveKind(w.kind) {
			var why reason
			if w, why = c.part(w, p, t, true); why != worked {
				w.path = c.cutPath(w.write, w.path)
				left = left || why != noValue
			}
			left = left || w.isOpen()
			out = append(out, w)
			continue
		}
		w, why := c.part(w, p, t, false)
		if why != worked {
			left = true
			continue
		}
		left = left || w.isOpen()
		if w.via != nil {
			call := c.callOf(w.via, known)
			if call == nil {
				left = true
				continue
			}
			if call.at != w.at {
				there := *w.write
				there.at = call.at
				w.write = &there
			}
		}
		out = append(out, w)
	}
	return out, left
}

// inText is ws as the text alone shows them, for the first half of the rule on writes
// that are never run (see guard): those that are there by the text, each with the part that
// takes no values to know, all copies of a process as one, and those of an always_comb,
// always_latch or always_ff whether they are run or not. live is what made leaves of ws,
// text the part of a write in the text, and there whether what is in a scope is there by
// it. findDrivers asks the same of the writes that are in every instance.
func inText(ws, live []placedWrite, text func(*write) placedWrite, there func(*Scope) bool) []placedWrite {
	var out []placedWrite
	seen := map[*write]bool{}
	for _, w := range ws {
		if exclusiveKind(w.kind) && !seen[w.write] {
			seen[w.write] = true
			if there(w.scope) {
				out = append(out, text(w.write))
			}
		}
	}
	for _, w := range live {
		if exclusiveKind(w.kind) || !there(w.scope) {
			continue
		}
		if as := text(w.write); as.isOpen() {
			// Its elements up to the first select that the text leaves open.
			open := as.all()[0]
			n := slices.IndexFunc(open, func(st step) bool { return st.unknown })
			parts := make([][]step, 0, len(w.all()))
			for _, p := range w.all() {
				if n >= 0 && len(p) > n {
					p = slices.Concat(p[:n], open[n:])
				}
				parts = append(parts, p)
			}
			if w.parts = nil; len(parts) == 1 {
				w.path = parts[0]
			} else {
				w.parts = parts
			}
		}
		w.place = 0
		out = append(out, w)
	}
	return out
}

// textOf is w as the text has it, whatever the parameters are.
func (d *Drivers) textOf(w *write) placedWrite {
	if p, ok := d.texts[w]; ok {
		return p
	}
	p := placedWrite{write: w, path: w.path}
	if at := p.spot(); at != nil {
		// One checker is for all writes: what it keeps of a loop holds for each in it.
		if d.text == nil {
			d.text = &checker{m: d.m, in: d.m.undecided(), quiet: true}
		}
		c, spans := d.text, maxVariableSpans
		c.evals, c.spans = newWork(&d.shared), &spans
		where, t := c.guards(at, d.around)
		var why reason
		if p, why = c.part(p, where, t, true); why != worked {
			p.path = c.cutPath(w, p.path)
		}
	}
	d.texts[w] = p
	return p
}

// there reports whether what is written in s is there by the text: no generate loop is
// around it, and the conditions of each generate if or case are made of literals (LRM 27.4,
// 27.5). One that names a constant takes its value to see that, and what is not run is as
// much a matter of that value: "if (!EN) assign v = 0;" beside "always_comb if (EN) v = x;"
// is how a design is configured, by a localparam, a package or a macro as well as by an
// instance. What a nested element holds is not there by the text if a generate construct
// decides on it.
func (d *Drivers) there(s *Scope) bool {
	if s == nil {
		return true
	}
	is, ok := d.sure[s]
	if ok {
		return is
	}
	switch {
	case s.Kind == ScopeGenerate:
		var b genBlock
		for top := s; top != nil && !ok; top = top.Parent {
			if x, made := d.m.drivers.Load(top); made {
				if el := x.(*driversEntry).el.Load(); el != nil {
					b, ok = el.blocks[s]
				}
			}
		}
		is = ok && !b.loop && byLiterals(b.conds)
	case s.nestedDef != nil:
		is = d.places.always(s)
	default:
		is = true
	}
	is = is && d.there(s.Parent)
	d.sure[s] = is
	return is
}

// byLiterals reports whether es are written with literals and operators alone, none of them
// from the text of a macro: that is a name for its value, as a constant is. What is given to
// a macro as an argument counts as written where it is used (see ast.Position.Expansion).
func byLiterals(es []ast.Expr) bool {
	only := true
	for _, e := range es {
		if e == nil {
			return false
		}
		ast.Inspect(e, func(n ast.Node) bool {
			switch n.(type) {
			case nil:
			case *ast.Literal, *ast.Paren, *ast.Unary, *ast.Binary, *ast.Conditional, *ast.Concat, *ast.Replicate:
				only = only && n.Pos().Expansion == nil
				if b, ok := n.(*ast.Binary); ok {
					only = only && b.OpPos.Expansion == nil
				}
			default:
				only = false
			}
			return only
		})
	}
	return only
}

// findDrivers reads decls, written in s.
func (m *Model) findDrivers(s *Scope, decls []ast.Decl) *elementDrivers {
	c := &checker{m: m, in: m.undecided(), quiet: true, writes: map[*Symbol][]write{}, blocks: map[*Scope]genBlock{}, shared: textWork}
	c.gather(s, decls)
	el := &elementDrivers{nested: c.nests, blocks: c.blocks, scope: s, decls: decls}
	c.el = el
	places, around := &nestedPlaces{m: m}, guardTrees{}
	spans := 0
	here := func(placedWrite) *checker {
		c.evals, c.spans = newWork(&c.shared), &spans
		return c
	}
	for _, sym := range c.order {
		ws, home := c.writes[sym], homeOf(sym)
		if home != nil && !slices.ContainsFunc(ws, func(w write) bool { return w.exclusive() }) {
			continue
		}
		sure := make([]placedWrite, 0, len(ws))
		for i := range ws {
			if settled(ws[i].scope, home, places) {
				sure = append(sure, placedWrite{write: &ws[i], path: ws[i].path})
			}
		}
		found, left := conflictsOf(sure, nil), false
		if len(found) > 0 {
			// Without those that a parameter may keep from being made.
			spans = maxVariableSpans
			sure, left = made(sure, false, here, around)
			found = conflictsOf(sure, nil)
		}
		if len(found) > 1 && functionOf(sym) != nil {
			found = found[:1] // see Drivers.said
		}
		for _, cf := range found {
			el.found = append(el.found, foundConflict{sym, cf})
		}
		if home == nil {
			el.outside = append(el.outside, newDriven(sym, ws))
		} else if left || c.mayConflict(ws, home, places) {
			if el.open == nil {
				el.open = map[*Scope][]*driven{}
			}
			el.open[home] = append(el.open[home], newDriven(sym, ws))
		}
	}
	return el
}

func newDriven(sym *Symbol, ws []write) *driven {
	d := &driven{sym: sym, writes: ws, by: map[*Scope][]int{}}
	for i := range ws {
		at := elaboratedAround(ws[i].scope)
		d.by[at] = append(d.by[at], i)
	}
	return d
}

// homeOf is the scope of the design element or generate block whose instances
// each have a sym of their own, or nil for one of a package or of $unit.
func homeOf(sym *Symbol) *Scope { return elaboratedAround(sym.Scope) }

// elaboratedAround is the innermost design element or generate block that s is
// in, or nil.
func elaboratedAround(s *Scope) *Scope {
	for ; s != nil; s = s.Parent {
		switch s.Kind {
		case ScopeModule, ScopeInterface, ScopeProgram, ScopeGenerate:
			return s
		}
	}
	return nil
}

// settled reports whether what is written in s is there in every instance of
// home, which has one if anything does: no generate construct decides on it (LRM
// 27.3), and the nested elements it is in have an instance (LRM 23.4). home is nil
// for a variable of no design element; then it is there if the outermost element
// around s is.
func settled(s, home *Scope, places *nestedPlaces) bool {
	for ; s != nil; s = s.Parent {
		switch {
		case s.Kind == ScopeGenerate:
			return false
		case s == home:
			return true
		case s.nestedDef != nil && !places.always(s):
			return false
		}
	}
	return true
}

// maxComparedWrites bounds the writes of a variable that mayConflict compares
// with each other. Those of one with more are left to elaboration.
const maxComparedWrites = 64

// mayConflict reports whether two of ws, writes of a variable of home, conflict
// for some values of the parameters, in a way that conflictsOf does not find from
// the text. It is to spare elaboration the many variables whose writes cannot,
// such as one that a loop writes an element of in each iteration.
func (c *checker) mayConflict(ws []write, home *Scope, places *nestedPlaces) bool {
	if len(ws) > maxComparedWrites {
		return true
	}
	chains := make([][]*Scope, len(ws)) // of the scopes under home, outermost first
	sure := make([]bool, len(ws))
	for i := range ws {
		for s := elaboratedAround(ws[i].scope); s != nil && s != home; s = elaboratedAround(s.Parent) {
			chains[i] = append(chains[i], s)
		}
		slices.Reverse(chains[i])
		sure[i] = !ws[i].open && settled(ws[i].scope, home, places)
	}
	for i := range ws {
		for j := i; j < len(ws); j++ {
			a, b := &ws[i], &ws[j]
			if !a.exclusive() && !b.exclusive() || !mayOverlap(a.path, b.path) {
				continue
			}
			k := 0
			for k < len(chains[i]) && k < len(chains[j]) && chains[i][k] == chains[j][k] {
				k++
			}
			if a.proc != b.proc && !(sure[i] && sure[j]) &&
				!(k < len(chains[i]) && k < len(chains[j]) && c.exclusiveBranches(chains[i][k], chains[j][k])) {
				return true
			}
			// The two in two instances or iterations of what is around both.
			for _, s := range chains[i][:k] {
				in := c.blocks[s]
				if in.loop && !tellsApart(a.path, b.path, in.genvar) || s.Kind != ScopeGenerate {
					return true
				}
			}
		}
	}
	return false
}

// exclusiveBranches reports whether a and b, two scopes of one parent, are
// branches of one generate if or case, of which there is at most one (LRM 27.5).
func (c *checker) exclusiveBranches(a, b *Scope) bool {
	return c.blocks[a].of != nil && c.blocks[a].of == c.blocks[b].of
}

// genBlock is what decides whether there is a generate block, and how many (LRM 27.4,
// 27.5).
type genBlock struct {
	loop   bool // it is the body of a generate loop, with this
	genvar *Symbol
	// of is the generate if or case that it is a branch of, the outermost of those nested
	// directly, and conds the conditions on it.
	of    ast.Node
	conds []ast.Expr
}

// tellsApart reports whether p and q have a genvar as the index of the same
// dimension, so that two iterations of its loop never write the same part.
func tellsApart(p, q []step, genvar *Symbol) bool {
	for i := 0; i < len(p) && i < len(q); i++ {
		if p[i].end || q[i].end {
			return false
		}
		if genvar != nil && p[i].genvar == genvar && q[i].genvar == genvar {
			return true
		}
	}
	return false
}

// Drivers is what elaboration has to judge of the drivers of a design: the
// variables whose writes may conflict in an instance and not in another, or that
// the text leaves open for another reason (see Model.Drivers).
//
// It is made for one elaboration, and is not safe for concurrent use.
type Drivers struct {
	m *Model
	// open holds the variables by the design element or generate block that
	// declares them; under nil are those declared in no design element.
	open map[*Scope][]*driven
	// homes holds, for each scope that writes one of them, those that declare one.
	homes  map[*Scope][]*Scope
	nested map[*Scope]bool // see ByValues
	// done holds the writes reported, here or by CheckStatements.
	done map[writeKey]bool
	// said holds the results and variables of functions reported: every caller
	// has the same one, and one change to the function is the remedy for all, so
	// each is reported once.
	said   map[*Symbol]bool
	around guardTrees
	// evals is the work left for each write, and each call of a function that has one,
	// that has come to some, and shared what is left of sharedWork.
	evals  map[any]*work
	shared int
	texts  map[*write]placedWrite // see textOf
	text   *checker               // of textOf
	sure   map[*Scope]bool        // what there found
	places *nestedPlaces
}

// Drivers gathers what elaboration has to judge, or as much as it can until
// stopped comes to be true. It is nil if there is nothing.
func (m *Model) Drivers(stopped func() bool) *Drivers {
	d := &Drivers{m: m, open: map[*Scope][]*driven{}, homes: map[*Scope][]*Scope{}, nested: map[*Scope]bool{}, done: map[writeKey]bool{}, said: map[*Symbol]bool{}, evals: map[any]*work{}, around: guardTrees{}, shared: sharedWork, texts: map[*write]placedWrite{}, sure: map[*Scope]bool{}, places: &nestedPlaces{m: m}}
	outside := map[*Symbol][]write{}
	var order []*Symbol
	for _, def := range m.comp.Definitions() {
		if stopped() {
			break
		}
		s, ok := m.DefinitionScope(def)
		if !ok {
			continue
		}
		el := m.elementDrivers(def, s)
		for _, f := range el.found {
			d.done[f.late.key(f.sym)] = true
			d.said[f.sym] = functionOf(f.sym) != nil
		}
		for home, vars := range el.open {
			d.open[home] = vars
		}
		for _, v := range el.outside {
			if _, ok := outside[v.sym]; !ok {
				order = append(order, v.sym)
			}
			outside[v.sym] = append(outside[v.sym], v.writes...)
		}
	}
	for _, sym := range order {
		if ws := outside[sym]; slices.ContainsFunc(ws, func(w write) bool { return w.exclusive() }) {
			d.open[nil] = append(d.open[nil], newDriven(sym, ws))
		}
	}
	if len(d.open) == 0 {
		return nil
	}
	for home, vars := range d.open {
		for _, v := range vars {
			for s := range v.by {
				if !slices.Contains(d.homes[s], home) {
					d.homes[s] = append(d.homes[s], home)
				}
				for ; s != nil && s != home; s = s.Parent {
					d.nested[home] = d.nested[home] || s.nestedDef != nil
				}
			}
		}
	}
	return d
}

// Declares reports whether a variable to be judged is declared in home, a design
// element or generate block, or, for nil, in no design element.
func (d *Drivers) Declares(home *Scope) bool { return len(d.open[home]) > 0 }

// Homes is the scopes that declare the variables to be judged that are written
// in s, nil among them for those declared in no design element.
func (d *Drivers) Homes(s *Scope) []*Scope { return d.homes[s] }

// ByValues reports whether what Conflicts finds for an instance or block of home
// follows from the values it gives its parameters and genvars. It does if only
// home itself and generate blocks in it write its variables: an instance of a
// nested module has values of its own.
func (d *Drivers) ByValues(home *Scope) bool { return home != nil && !d.nested[home] }

// DriverPlace is an instance or generate block that writes a variable.
type DriverPlace struct {
	Scope *Scope
	Env   *Env
}

// Conflicts are those over the variables of one instance or generate block of
// scope home, or, for nil, those of no design element (LRM 6.5, 9.2.2). places are
// all the instances and blocks that write them. A write is reported once, however
// many instances it conflicts in.
func (d *Drivers) Conflicts(home *Scope, places []DriverPlace) []diag.Diagnostic {
	var out []diag.Diagnostic
	in := make([]*checker, len(places)) // made as they are needed
	at := func(i int) *checker {
		if in[i] == nil {
			in[i] = &checker{m: d.m, in: d.m.NewInstance(places[i].Env), quiet: true, design: d}
		}
		return in[i]
	}
	for _, v := range d.open[home] {
		if d.said[v.sym] {
			continue
		}
		n, exclusive := 0, false
		for i := range places {
			for _, k := range v.by[places[i].Scope] {
				n++
				exclusive = exclusive || v.writes[k].exclusive()
			}
		}
		if n < 2 || !exclusive {
			continue
		}
		ws := make([]placedWrite, 0, n)
		spans := maxVariableSpans
		for i, p := range places {
			for _, k := range v.by[p.Scope] {
				w := &v.writes[k]
				path := w.path
				if w.open {
					c := at(i)
					c.evals, c.spans = d.evalsOf(w), &spans
					path = c.closePath(w)
				}
				ws = append(ws, placedWrite{write: w, path: path, place: i})
			}
		}
		key := func(w *write) writeKey { return w.key(v.sym) }
		skip := func(w *write) bool { return d.done[key(w)] }
		found := conflictsOf(ws, skip)
		if len(found) > 0 {
			live, _ := made(ws, true, func(w placedWrite) *checker {
				c := at(w.place)
				c.evals, c.spans = d.evalsOf(w.write), &spans
				return c
			}, d.around)
			found = append(conflictsOf(inText(ws, live, d.textOf, d.there), skip), conflictsOf(live, skip)...)
		}
		for _, cf := range found {
			if k := key(cf.late.write); !d.done[k] {
				d.done[k] = true
				out = append(out, cf.diagnostic(v.sym))
				if functionOf(v.sym) != nil {
					d.said[v.sym] = true
					break
				}
			}
		}
	}
	return out
}

// evalsOf is the work left for w, a *write or *callSite.
func (d *Drivers) evalsOf(w any) *work {
	left := d.evals[w]
	if left == nil {
		left = newWork(&d.shared)
		d.evals[w] = left
	}
	return left
}

// placedWrite is a write in one instance or generate block, of the part that it
// has there.
type placedWrite struct {
	*write
	path  []step
	place int
	// parts are its paths, if one does not say it: "m[i][j]" for each i with other j.
	parts [][]step
}

// all is the paths of w.
func (w *placedWrite) all() [][]step {
	if w.parts != nil {
		return w.parts
	}
	return [][]step{w.path}
}

// isOpen reports whether something in the parts of w is not known. It may be so of one
// whose path is not open as the text has it: "v[j][P]" with a j that goes to another
// loop variable ends at j, until the loops are gone through.
func (w *placedWrite) isOpen() bool { return slices.ContainsFunc(w.all(), isOpen) }

// process is what makes a write: the process in one instance or block.
type process struct {
	node  ast.Node
	place int
}

func (w *placedWrite) process() process { return process{w.proc, w.place} }

// conflict is a write and the earliest earlier write it cannot coexist with.
type conflict struct{ late, early placedWrite }

// conflictsOf finds the writes among ws, all of one variable and all there, that
// conflict with an earlier one, in order of position. Two conflict when they are
// from different processes, one of them is of a continuous assignment, an output
// port or an always_comb, always_latch or always_ff, whose targets nothing else
// may write (LRM 6.5, 9.2.2.2, 9.2.2.4), and they overlap (LRM 11.5.3). A part
// that could not be worked out is taken to overlap only what covers all of it.
//
// It reports one conflict for each write, against the earliest it conflicts with,
// so that n drivers are n-1 errors, and takes about n log n for n writes of parts
// that do not overlap. Those that skip has are left out, if it is not nil.
func conflictsOf(ws []placedWrite, skip func(*write) bool) []conflict {
	if len(ws) < 2 {
		return nil
	}
	slices.SortStableFunc(ws, func(a, b placedWrite) int {
		return cmp.Or(cmp.Compare(a.at.Line, b.at.Line), cmp.Compare(a.at.Character, b.at.Character))
	})
	t := &partTree{}
	for i := range ws {
		budget := maxPartsOfWrite
		for _, path := range ws[i].all() {
			t.add(ws, i, path, &budget)
		}
	}
	t.sort()
	var out []conflict
	// A process's writes of the same extent are one driver (slang merges them
	// too), so only the first of them is reported.
	type extent struct {
		process
		key string
	}
	var firsts map[extent]int
	budget := maxPartSearch
	for i := range ws {
		w := &ws[i]
		if skip != nil && skip(w.write) {
			continue
		}
		e := i
		for _, path := range w.all() {
			e = t.earliest(ws, i, path, e, &budget)
		}
		if e == i {
			continue
		}
		if firsts == nil {
			firsts = map[extent]int{}
			for k := range ws {
				x := extent{ws[k].process(), extentKey(&ws[k])}
				if _, ok := firsts[x]; !ok {
					firsts[x] = k
				}
			}
		}
		if firsts[extent{w.process(), extentKey(w)}] == i {
			out = append(out, conflict{late: *w, early: ws[e]})
		}
	}
	return out
}

// partTree holds the writes of a variable by the part they write, a level for
// each step of their paths, so that one finds those it overlaps without being
// compared with every other.
type partTree struct {
	// here holds the writes that cover all of this part, and under those of it
	// or anything in it, the exclusive ones first (see write.exclusive).
	here, under [2]firstTwo
	members     map[string]*partTree
	elems       map[span]*partTree
	// sorted is elems by their first index, with the highest last index up to
	// each.
	sorted []partSpan
}

type partSpan struct {
	span
	top int64
	t   *partTree
}

const (
	// maxPartsOfWrite bounds the elements that one write is entered for: a loop
	// that writes every other element of three dimensions has many. It counts as
	// one of an unknown part for the rest.
	maxPartsOfWrite = 1 << 16
	// maxPartSearch bounds the parts looked at for one variable of one instance.
	// It takes very many that partly overlap and yet do not conflict to get there.
	maxPartSearch = 1 << 24
)

// firstTwo is the earliest write and the earliest one from another process,
// which is all that a later write from any process needs to find the earliest it
// does not share a process with. They are places in a list plus one, 0 for none.
type firstTwo struct{ a, b int }

func (f *firstTwo) add(ws []placedWrite, i int) {
	switch {
	case f.a == 0:
		f.a = i + 1
	case f.b == 0 && ws[f.a-1].process() != ws[i].process():
		f.b = i + 1
	}
}

// before is the earliest one before best that is not from the process of i, or
// best.
func (f firstTwo) before(ws []placedWrite, i, best int) int {
	k := f.a
	if k != 0 && k-1 < best && ws[k-1].process() == ws[i].process() {
		k = f.b
	}
	if k != 0 && k-1 < best {
		return k - 1
	}
	return best
}

func (t *partTree) add(ws []placedWrite, i int, path []step, budget *int) {
	class := 1
	if ws[i].exclusive() {
		class = 0
	}
	t.under[class].add(ws, i)
	*budget--
	if len(path) == 0 && !ws[i].whole && len(ws[i].path) == 0 {
		return // a part, and not known which
	}
	if len(path) == 0 || path[0].end {
		t.here[class].add(ws, i)
		return
	}
	st := &path[0]
	switch {
	case st.unknown:
	case st.member != "":
		next := t.members[st.member]
		if next == nil {
			if t.members == nil {
				t.members = map[string]*partTree{}
			}
			next = &partTree{}
			t.members[st.member] = next
		}
		next.add(ws, i, path[1:], budget)
	default:
		for _, sp := range st.spans {
			if *budget <= 0 {
				return
			}
			next := t.elems[sp]
			if next == nil {
				if t.elems == nil {
					t.elems = map[span]*partTree{}
				}
				next = &partTree{}
				t.elems[sp] = next
			}
			next.add(ws, i, path[1:], budget)
		}
	}
}

// sort makes t ready for earliest.
func (t *partTree) sort() {
	for _, next := range t.members {
		next.sort()
	}
	if len(t.elems) == 0 {
		return
	}
	t.sorted = make([]partSpan, 0, len(t.elems))
	for sp, next := range t.elems {
		next.sort()
		t.sorted = append(t.sorted, partSpan{span: sp, t: next})
	}
	slices.SortFunc(t.sorted, func(a, b partSpan) int { return cmp.Or(cmp.Compare(a.lo, b.lo), cmp.Compare(a.hi, b.hi)) })
	for i := range t.sorted {
		t.sorted[i].top = t.sorted[i].hi
		if i > 0 {
			t.sorted[i].top = max(t.sorted[i].top, t.sorted[i-1].top)
		}
	}
}

// earliest is the earliest write before best that write i, whose path goes on
// with path from here, conflicts with, or best if there is none.
func (t *partTree) earliest(ws []placedWrite, i int, path []step, best int, budget *int) int {
	*budget--
	look := func(in *[2]firstTwo) {
		best = in[0].before(ws, i, best)
		if ws[i].exclusive() {
			best = in[1].before(ws, i, best)
		}
	}
	if len(path) == 0 && !ws[i].whole && len(ws[i].path) == 0 {
		look(&t.here)
		return best
	}
	if len(path) == 0 || path[0].end {
		look(&t.under)
		return best
	}
	look(&t.here)
	st := &path[0]
	switch {
	case st.unknown:
	case st.member != "":
		if next := t.members[st.member]; next != nil {
			best = next.earliest(ws, i, path[1:], best, budget)
		}
	default:
		for _, sp := range st.spans {
			from, _ := slices.BinarySearchFunc(t.sorted, sp.lo, func(x partSpan, lo int64) int { return cmp.Compare(x.top, lo) })
			for _, x := range t.sorted[from:] {
				if x.lo > sp.hi || *budget <= 0 {
					break
				}
				*budget--
				if x.hi >= sp.lo {
					best = x.t.earliest(ws, i, path[1:], best, budget)
				}
			}
		}
	}
	return best
}

// gather records what decl does for the driver rules, and checks nothing.
func (c *checker) gather(s *Scope, decls []ast.Decl) {
	for _, d := range decls {
		switch n := d.(type) {
		case *ast.Container:
			if inner, ok := c.m.ScopeOf(n); ok {
				c.nests = c.nests || inner.nestedDef != nil
				c.gather(inner, n.Body)
			}
		case *ast.Package:
			c.gather(c.scopeOf(n, s), n.Body)
		case *ast.GenerateRegion:
			c.gather(s, n.Body)
		case *ast.GenerateBlock:
			in := c.scopeOf(n, s)
			if _, ok := c.blocks[in]; !ok && in != s {
				c.blocks[in] = genBlock{} // one that nothing decides on
			}
			c.gather(in, n.Body)
		case *ast.GenerateIf:
			c.gatherBranch(s, n, nil, n)
		case *ast.GenerateFor:
			if inner, ok := c.m.ScopeOf(n.Body); ok {
				c.blocks[inner] = genBlock{loop: true, genvar: c.m.HeaderScope(s, n).Lookup(n.Var).Symbol}
			}
			c.gather(s, []ast.Decl{n.Body})
		case *ast.GenerateCase:
			conds := []ast.Expr{n.Expr}
			for i := range n.Items {
				conds = append(conds, n.Items[i].Exprs...)
			}
			for i := range n.Items {
				c.gatherBranch(s, n, conds, n.Items[i].Body)
			}
		case *ast.Initial:
			c.gatherProcess(s, &procInfo{"initial", n, s}, n.Body)
		case *ast.Final:
			c.gatherProcess(s, &procInfo{"final", n, s}, n.Body)
		case *ast.Always:
			c.gatherProcess(s, &procInfo{n.Kind, n, s}, n.Body)
		case *ast.ContinuousAssign:
			for i := range n.Assigns {
				a := &n.Assigns[i]
				c.gatherWrite(s, &procInfo{"continuous", a, s}, a.LHS)
				c.calledIn(s, a.RHS)
			}
		case *ast.Variable:
			// "wire w = f(a);" is a continuous assignment (LRM 10.3.1), and the
			// initial value of a variable is set by no process (LRM 6.8).
			if n.InitialExpr != nil && holdsCall(n.InitialExpr) {
				if sym, ok := s.Own(n.Name); ok && isNetSymbol(sym) {
					c.calledIn(s, n.InitialExpr)
				}
			}
		case *ast.Instantiation:
			c.portDrivers(s, n)
		}
	}
}

// gatherBranch is gather for d, a branch of the generate construct of or an if in
// the chain of its else, which conds decide on.
func (c *checker) gatherBranch(s *Scope, of ast.Node, conds []ast.Expr, d ast.Decl) {
	if n, ok := d.(*ast.GenerateIf); ok {
		conds = append(slices.Clip(conds), n.Cond)
		c.gatherBranch(s, of, conds, n.Then)
		if n.Else != nil {
			c.gatherBranch(s, of, conds, n.Else)
		}
		return
	}
	if inner, ok := c.m.ScopeOf(d); ok {
		c.blocks[inner] = genBlock{of: of, conds: conds}
	}
	c.gather(s, []ast.Decl{d})
}

func (c *checker) gatherProcess(s *Scope, p *procInfo, body ast.Stmt) {
	if body == nil {
		return
	}
	walkScoped(c, s, body, func(s *Scope, n ast.Node) {
		switch n := n.(type) {
		case *ast.Assign:
			c.gatherWrite(s, p, n.LHS)
		case *ast.AssignExpr:
			c.gatherWrite(s, p, n.LHS)
		case *ast.IncDec:
			c.gatherWrite(s, p, n.X)
		case *ast.ExprStmt:
			if mem := readMemTarget(n); mem != nil {
				c.gatherWrite(s, p, mem)
			}
		}
	})
	c.calledWrites(s, p, body)
}

// gatherWrite records the variables lhs writes, less those that assignTarget
// reports for another reason than a second driver.
func (c *checker) gatherWrite(s *Scope, p *procInfo, lhs ast.Expr) {
	if lhs == nil || s == nil {
		return
	}
	if m, ok := unparen(lhs).(*ast.MemberSelect); ok && m.Member == "triggered" {
		return // of an event (LRM 15.5.3)
	}
	ts, ok := c.lvalues(s, lhs, true)
	if !ok {
		return
	}
	for _, t := range ts {
		if t.hier || !c.ownsDrivers(t.sym) || p.kind != "continuous" && isNetSymbol(t.sym) {
			continue
		}
		if v, ok := t.sym.Decl.(*ast.Variable); ok && (v.Const || p.kind == "continuous" && v.Type.Name == "chandle") {
			continue
		}
		c.recordWrite(t, p, lhs.Pos(), s, s, lhs, false, nil)
	}
}
