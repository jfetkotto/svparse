package sema

import (
	"maps"
	"math"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// A member of a specialization ("C #(1)::A") is resolved in an environment
// of its own, with caches of its own, since its type differs from one
// specialization to the next (LRM 8.25). The marks that find a cycle (see
// typeCache.working and Env.active) are kept in those caches, so a member
// whose declaration leads back to itself through a specialization meets no
// mark of its own: each round starts with fresh ones, without end. A
// specChain is what the environments made on the way from one question share
// instead: which members of which specializations are being followed.
//
// The same member of the same specialization, met while it is being followed,
// needs itself. The values decide, never the text alone: "Cons #(Cons #(Nil))"
// follows one declaration twice with different types and ends, as a constant
// function does that names "C #(i-1)::A" until i is 0. Where the values differ
// every time, "typedef C#(i+1)::A A;", nothing ever repeats, and whether it
// would end cannot be told in general. So how far one question goes is
// bounded too, by maxSpecRecursion and maxSpecWork. The LRM sets no bound and
// requires none of a tool: running into one is reported as a limit.
//
// What the declarations alone say is the name check's to report (LRM 6.18). It
// follows them by their text instead, in a chain with a specProbe.

const (
	// maxSpecRecursion is how many references deep a question may go into
	// members that are being followed already, with other values. Members met
	// for the first time are not counted: a design has only so many. One
	// round through a constant function takes 70 to 140 KB of stack, so this
	// takes some 130 MB at most, of the 1 GB a goroutine may have, and
	// C#(1000) counting down to 0 is still worked out.
	maxSpecRecursion = 1024
	// maxSpecNesting is maxSpecRecursion for all the questions nested in each
	// other: an entry of the model's cache is a question of its own.
	maxSpecNesting = 2 * maxSpecRecursion
	// maxSpecPending is how many references deep a question may go in working
	// out the values that others give, before any member of them is followed.
	// No recursion known gets there: it is what holds if one is missed, and
	// is far more than the typedefs of a class that each name the one before.
	maxSpecPending = 1 << 14
	// maxSpecWork is how many different members a question may follow inside
	// one that is being followed already with other values, about 10 us each.
	// A reference to a member that has its answer is not counted
	// (specChain.answers), however often a loop or a long struct names it.
	maxSpecWork = 1 << 16
	// maxSpecMembers is maxSpecWork for all members, with nothing recursive
	// about them. A file names only so many, but twenty classes that each name
	// the next one twice, with different values, lead to a million.
	maxSpecMembers = 1 << 18
	// maxProbeWork is how many references the name check follows to see
	// whether a declaration needs itself. Past it nothing is said of the
	// declaration, and its uses meet the limits above.
	maxProbeWork = 1 << 12
	// specWorkBytes is how much of a string given to a parameter counts as
	// one reference, which bounds the memory of a recursion whose values grow
	// ("typedef C#({s, s})::A A;") to 16 MB of them.
	specWorkBytes = 256
	// specAnswersFrom is the number of members after which every answer is
	// remembered, not only those of members met again: classes that each name
	// the next one twice would take time that doubles with each. Few questions
	// follow as many, and the others need not hash the values.
	specAnswersFrom = 256
)

// specChain is the references being followed, outermost first. It belongs to
// the one goroutine that asked, as the environments that share it do, and is
// dropped with them, so nothing in it is published.
type specChain struct {
	open []specStep
	// first is where open starts: most chains are no longer.
	first [1]specStep
	specBudget
	// outer is the chain whose answer this one is needed for, or nil: an
	// environment without a chain, such as that of another instance, starts
	// one of its own. Its steps are open too.
	outer   *specChain
	nesting int32 // specBudget.depth of all the questions nested in each other
	entered int32 // references entered and not left
	// defaults are the untyped parameters whose default is being bound for its
	// type (binder.overrideType).
	defaults []*ast.Parameter
	// troubles counts the cycles and limits met. An answer found while it
	// changes is not remembered.
	troubles int32
	// recursion counts the steps that specStep.again was set on.
	recursion int32
	// unsure is set once a value was taken that may not be the one meant: that
	// of a parameter of the design element around a class, or a member of
	// a class named inside one with parameters, both read by their defaults;
	// or once a type was asked for that may not be needed (see bindOptional).
	unsure bool
	// reports is set if what the question runs into is worth an error: it is
	// about an elaborated instance, and surely needed there. That is the
	// asker's, where unsure belongs to the answer.
	reports bool
	// lost is set once a value had none because it was not known here.
	lost bool
	// probe is set on the chain of the name check (see specProbe).
	probe *specProbe
	// own is the first environment made on the chain, most often the only
	// one, made together with it.
	own     Env
	ownUsed bool
}

// specBudget is what one question has used. An entry of the model's cache is
// a question of its own, with a budget of its own, whoever needs it first: its
// answer is kept, and must not depend on how much another had left.
type specBudget struct {
	// members counts the different members followed, and work those of them
	// followed inside a member that was open already.
	depth, work, members int32
	// limit is set when a bound is met. Everything on the chain then fails at
	// once, so that a type with several ways to go on is followed down one of
	// them, and not down each.
	limit bool
	// cycle is set when a type was found to need itself.
	cycle bool
	// declared is set when a type was met whose declaration needs itself
	// whatever the values are. It ends the question as limit does, and says
	// nothing: the name check reports the declaration.
	declared bool
	// answers holds the types and values worked out, and those known to need
	// themselves.
	answers map[specKey][]specAnswer
}

type specKey struct {
	sym   *Symbol
	value bool
	hash  uint64
}

type specAnswer struct {
	params map[*Symbol]Const
	types  map[*Symbol]Type
	specResult
}

// specResult is the type of a member of a specialization, or its value if that
// was asked for, which is nil if it has none.
type specResult struct {
	typ Type
	val *Const
}

// specStep is one member of a specialization being followed: a typedef, a
// parameter or a variable, and the values its class's parameters have. They do
// not change while it is open.
type specStep struct {
	sym    *Symbol
	params map[*Symbol]Const
	types  map[*Symbol]Type
	hash   uint64
	hashed bool
	value  bool // the value of sym is asked for, not its type
	again  bool // sym was open already, with other values
	// troubles is specChain.troubles when the step was added.
	troubles int32
	// at is set on a step into another instance (see binder.inInstance).
	at instanceKey
}

// unfollowed is Invalid for a type given up because it needs itself or
// too many others. Whoever gave it up reports that where it is worth an error,
// so nothing is said of what has no type, size or value for want of it.
var unfollowed Type = &simple{"<invalid>"}

// stopped reports whether t is, or holds, a type that was given up.
func stopped(t Type) bool { return stoppedAt(t, 0) }

// GivenUp reports whether t was given up because it needs itself or more
// specializations of classes than are followed. Nothing more is to be said of
// what has no type or value for want of it.
func GivenUp(t Type) bool { return stopped(t) }

func stoppedAt(t Type, depth int) bool {
	if t = Resolve(t); t == unfollowed {
		return true
	}
	if t == nil || depth > maxDepth {
		return false
	}
	var ms []Member
	switch t := t.(type) {
	case *PackedArray:
		return stoppedAt(t.Elem, depth+1)
	case *UnpackedArray:
		return stoppedAt(t.Elem, depth+1)
	case *Struct:
		ms = t.Members
	case *Union:
		ms = t.Members
	}
	for _, m := range ms {
		if m.Type != nil && Resolve(m.Type) == unfollowed {
			return true
		}
	}
	return false
}

// enter goes one reference deeper. It reports false if a limit is met, now or
// before. A caller told true calls leave when it has the answer. How many
// references there are is not counted: what they lead to is (follow), and a loop
// in a constant function has a bound of its own (Env.MaxSteps).
func (c *specChain) enter() bool {
	if c.probe != nil {
		return true
	}
	if !c.ended() && int(c.entered)-len(c.open) > maxSpecPending {
		c.stop()
	}
	if c.ended() {
		return false
	}
	c.entered++
	return true
}

func (c *specChain) leave() {
	if c.probe == nil {
		c.entered--
	}
}

// idle reports whether nothing is being followed on c.
func (c *specChain) idle() bool { return c.entered == 0 && len(c.open) == 0 }

// ended reports whether the whole question is given up.
func (c *specChain) ended() bool { return c.limit || c.declared }

// failed reports whether what was asked has no answer, for a caller that
// started the question or not: a cycle is only known to be in the way of all
// of it where it starts.
func (c *specChain) failed(starts bool) bool { return c.ended() || starts && c.cycle }

// stop gives up c, and the chains around it, which would go on to try each
// other way there is, each as long.
func (c *specChain) stop() {
	for ; c != nil && c.probe == nil; c = c.outer {
		c.limit = true
		c.troubles++
	}
}

// within puts c, on which nothing is being followed, inside outer.
func (c *specChain) within(outer *specChain) {
	for o := outer; o != nil; o = o.outer {
		if o == c {
			return // it is there already
		}
	}
	c.outer, c.nesting = outer, 0
	if outer != nil {
		c.nesting = outer.nesting
	}
}

// probed reports whether c works for a probe of the name check.
func (c *specChain) probed() bool {
	for ; c != nil; c = c.outer {
		if c.probe != nil {
			return true
		}
	}
	return false
}

// tooLong reports whether a string of n bytes, made on the way to a
// specialization, is longer than a Const holds, and stops the question then:
// "typedef C#({64{s}})::A A;" gets there in three rounds.
func (b *binder) tooLong(n int) bool {
	if b.env == nil || b.env.chain == nil || n <= svint.MaxWidth/8 {
		return false
	}
	b.env.chain.stop()
	return true
}

// count notes that s, which has no answer yet, is about to be followed. It
// reports false if that is one too many.
func (c *specChain) count(s *specStep) bool {
	c.members++
	if s.again || c.depth > 0 {
		c.work++
		for _, v := range s.params {
			c.work += int32(len(v.Str) / specWorkBytes)
		}
	}
	if c.work > maxSpecWork || c.members > maxSpecMembers {
		c.stop()
		return false
	}
	return true
}

// follow adds the member sym of the specialization with these values to the
// chain, or answers from what the chain knows. If ok is true a caller calls
// done when it has the answer. Otherwise r is the answer: one worked out
// before, or unfollowed if sym needs itself or a limit was met.
func (c *specChain) follow(b *binder, sym *Symbol, value bool, params map[*Symbol]Const, types map[*Symbol]Type) (r specResult, ok bool) {
	none := specResult{typ: unfollowed}
	if c.ended() {
		return none, false
	}
	s := specStep{sym: sym, value: value, params: params, types: types, troubles: c.troubles}
	for on := c; on != nil; on = on.outer {
		if on.probe != nil {
			continue // it follows the text, not the values
		}
		for i := len(on.open) - 1; i >= 0; i-- {
			o := &on.open[i]
			if o.sym != sym || o.value != value || o.at != (instanceKey{}) {
				continue
			}
			s.again = true
			if s.sum() == o.sum() && sameValues(params, o.params) && sameTypes(types, o.types) {
				// Reported at the declaration, if that alone makes it so.
				c.closes(on, i, !value, !value && b.loopsItself(sym))
				return none, false
			}
		}
	}
	if s.again || c.members > specAnswersFrom {
		for _, a := range c.answers[specKey{sym, value, s.sum()}] {
			if sameValues(params, a.params) && sameTypes(types, a.types) {
				return a.specResult, false
			}
		}
	}
	if s.again && !value && b.loopsItself(sym) {
		// Nothing is gained by going on until a limit is met.
		c.declared = true
		c.troubles++
		return none, false
	}
	b.m.specSteps.Add(1)
	if !c.count(&s) {
		return none, false
	}
	if s.again {
		if c.depth >= maxSpecRecursion || c.nesting >= maxSpecNesting {
			c.stop()
			return none, false
		}
		c.depth++
		c.nesting++
		c.recursion++
	}
	c.open = append(c.open, s)
	return specResult{}, true
}

// instanceKey is an instance of the design, or a generate block of one.
type instanceKey struct {
	instance *Env
	genvars  *Genvars
}

// toInstance puts nb, which works out what sym is in the instance whose
// environment nb has, reached from b by the hierarchical name at at, on the
// chain of the question. Each use of such a name has an environment of its own
// (see Env.Hierarchy), so its marks do not find a type that leads back to
// itself: "logic [$bits(top.q):0] q" in top. ok is false if sym does; otherwise
// the caller calls done when it has the answer.
func (b *binder) toInstance(nb *binder, sym *Symbol, at ast.Position) (done func(), ok bool) {
	key := instanceKey{nb.env.Instance, nb.env.Genvars}
	c, starts := b.chain()
	if key.instance == nil || c.probe != nil {
		return func() {}, true
	}
	end := func() {}
	if starts {
		end = b.question(c, sym, at)
	}
	if c.ended() {
		end()
		return nil, false
	}
	for on := c; on != nil; on = on.outer {
		for i := range on.open {
			if o := &on.open[i]; o.sym == sym && o.at == key {
				c.closes(on, i, true, false)
				end()
				return nil, false
			}
		}
	}
	c.open = append(c.open, specStep{sym: sym, at: key, troubles: c.troubles})
	nb.outer = c
	return func() {
		c.done(specResult{})
		end()
	}, true
}

// closes notes that what c is about to follow is step i of on, c itself or a
// chain around it: each of the steps from there needs the next, so none of them
// has an answer.
func (c *specChain) closes(on *specChain, i int, cycle, declared bool) {
	for x := c; ; x = x.outer {
		from := 0
		if x == on {
			from = i
		}
		for k := from; k < len(x.open) && x.probe == nil; k++ {
			if x.open[k].at == (instanceKey{}) {
				x.remember(&x.open[k], specResult{typ: unfollowed})
			}
		}
		x.troubles++
		x.cycle = x.cycle || cycle
		x.declared = x.declared || declared
		if x == on {
			return
		}
	}
}

// done ends the innermost step, whose answer is r, or the zero specResult if
// that is not to be remembered.
func (c *specChain) done(r specResult) {
	n := len(c.open) - 1
	s := &c.open[n]
	if s.again {
		c.depth--
		c.nesting--
	}
	if (r.typ != nil || r.val != nil) && s.hashed && s.troubles == c.troubles {
		c.remember(s, r)
	}
	c.open[n] = specStep{}
	c.open = c.open[:n]
}

func (c *specChain) remember(s *specStep, r specResult) {
	if c.answers == nil {
		c.answers = map[specKey][]specAnswer{}
	}
	k := specKey{s.sym, s.value, s.sum()}
	c.answers[k] = append(c.answers[k], specAnswer{s.params, s.types, r})
}

// sum hashes the values of s, worked out only once sym is met again: nearly
// every chain is a few different members long.
func (s *specStep) sum() uint64 {
	if !s.hashed {
		s.hashed = true
		for p, v := range s.params {
			h := fpHash{v: fnvOffset}
			h.ptr(p)
			h.u64(v.identityHash())
			s.hash += h.v
		}
		for p, t := range s.types {
			h := fpHash{v: fnvOffset}
			h.ptr(p)
			h.u64(Fingerprint(t))
			s.hash += h.v
		}
	}
	return s.hash
}

func sameValues(a, b map[*Symbol]Const) bool {
	if len(a) != len(b) {
		return false
	}
	for p, v := range a {
		if w, ok := b[p]; !ok || !sameConst(v, w, 0) {
			return false
		}
	}
	return true
}

// sameTypes reports whether an answer found with the types a is the one for b,
// which takes more than that they match (see Identical). A type parameter with
// no type yet, which matches nothing, is the same as itself.
func sameTypes(a, b map[*Symbol]Type) bool {
	if len(a) != len(b) {
		return false
	}
	for p, t := range a {
		u, ok := b[p]
		if !ok {
			return false
		}
		if tp, ok := Resolve(t).(*TypeParam); ok {
			if up, ok := Resolve(u).(*TypeParam); ok && tp.sym == up.sym {
				continue
			}
		}
		if !Identical(t, u) {
			return false
		}
	}
	return true
}

// onChain is the chain b is on, or nil.
func (b *binder) onChain() *specChain {
	if b.env != nil && b.env.chain != nil {
		return b.env.chain
	}
	return b.asked
}

// around is the chain that what b works out is needed for: the one it is on, or
// else the one it was on last.
func (b *binder) around() *specChain {
	if c := b.onChain(); c != nil {
		return c
	}
	return b.outer
}

// chain is the chain b is on, or a new one if it is on none, which starts a
// question. An environment made on the way to an answer is given it.
func (b *binder) chain() (c *specChain, starts bool) {
	if c = b.onChain(); c != nil {
		c.unsure = c.unsure || b.optional > 0 && !c.ended()
		return c, false
	}
	c = newSpecChain()
	c.within(b.outer)
	c.reports = b.env.elaborated() && b.optional == 0
	return c, true
}

func newSpecChain() *specChain {
	c := &specChain{}
	c.open = c.first[:0]
	return c
}

// newEnv is an empty environment on the chain c.
func (c *specChain) newEnv() *Env {
	e := &c.own
	if c.ownUsed {
		e = &Env{}
	}
	c.ownUsed = true
	e.chain = c
	return e
}

// onChain puts nb, a binder with no environment, on the chain c: it would
// otherwise start one of its own.
func onChain(nb *binder, c *specChain) *binder {
	nb.env = c.newEnv()
	if c.probe != nil {
		nb.tc = nb.env.types()
	}
	return nb
}

// ownBudget gives the entry of the model's cache that b is about to work out a
// budget of its own (see specBudget), and returns what restores the other.
func (b *binder) ownBudget() func() {
	if b.env == nil || b.env.chain == nil {
		return nil
	}
	c := b.env.chain
	saved := c.specBudget
	c.specBudget = specBudget{}
	return func() { c.specBudget = saved }
}

// givenUp is a question that met a cycle or a limit, and which.
type givenUp struct {
	specAnswer
	limit, cycle, declared, unsure bool
}

// giveUp remembers, for the model, that the question on c, about the member sym
// of the specialization with these values, met a cycle or a limit. A question
// starts with nothing used up, so it would each time, and the value of a
// parameter that has none is asked for at every use of it.
func (m *Model) giveUp(c *specChain, sym *Symbol, value bool, params map[*Symbol]Const, types map[*Symbol]Type) {
	if c.probed() || !c.limit && !c.cycle || c.limit && c.outer != nil {
		return // or it may be the chains around it that left it no room
	}
	for _, t := range types {
		if unfinished(t) != nil {
			return // still being worked out, for no other goroutine to see
		}
	}
	s := specStep{params: params, types: types}
	k := specKey{sym, value, s.sum()}
	m.givenUpMu.Lock()
	defer m.givenUpMu.Unlock()
	if m.givenUp == nil {
		m.givenUp = map[specKey][]givenUp{}
	}
	m.givenUp[k] = append(m.givenUp[k], givenUp{specAnswer{params: params, types: types}, c.limit, c.cycle, c.declared, c.unsure})
}

// gaveUp reports whether giveUp remembers the question, and says on c what it
// met.
func (m *Model) gaveUp(c *specChain, sym *Symbol, value bool, params map[*Symbol]Const, types map[*Symbol]Type) bool {
	m.givenUpMu.RLock()
	defer m.givenUpMu.RUnlock()
	if len(m.givenUp) == 0 {
		return false
	}
	s := specStep{params: params, types: types}
	for _, g := range m.givenUp[specKey{sym, value, s.sum()}] {
		if sameValues(params, g.params) && sameTypes(types, g.types) {
			c.limit, c.cycle, c.declared, c.unsure = g.limit, g.cycle, g.declared, c.unsure || g.unsure
			return true
		}
	}
	return false
}

// The forms of what answered reports.
const (
	tooManySpecs = "working out %s takes more specializations of classes than svparse follows, %d nested in each other and %d different ones in all, or strings too long for it"
	needsItself  = "type %s is defined in terms of itself with these parameter values"
)

// answered reports what the question b asked by naming sym at at ran into: a
// type that needs itself for these values, or a limit. Both depend on the
// values, so they are reported only for an instance that elaboration made
// (LRM 23.10, 27.5), which has them, and not where a declaration is checked
// with its defaults. The Model alone, without elaboration, says neither.
// Nor is anything said where a value may not be the one the instance gives
// (specChain.unsure), in the body of a class with parameters, or of a type its
// own declaration is reported for.
func (b *binder) answered(c *specChain, sym *Symbol, at ast.Position) {
	if c.recursion > 0 && b.env != nil {
		if b.env.specRecursion < math.MaxInt32/2 {
			b.env.specRecursion += c.recursion
		}
		b.env.specLimited = b.env.specLimited || c.limit
	}
	if b.env != nil && (c.failed(true) || c.lost || c.unsure && c.troubles > 0) {
		b.env.gaveUp = true
	}
	if c.probe != nil || !c.limit && (!c.cycle || c.declared) || c.unsure || !c.reports || inGenericClass(b.scope) || b.declaredLoop(sym) {
		return
	}
	if c.limit {
		b.errorf(diag.CodeConstantLimit, "", at, tooManySpecs, sym.Name, maxSpecRecursion, maxSpecWork)
		return
	}
	b.errorf(diag.CodeInvalidType, "6.18", at, needsItself, sym.Name)
}

// elaborated reports whether env is that of an instance of the elaborated
// design, or of a generate block selected in one.
func (env *Env) elaborated() bool {
	return env != nil && (env.Definition != nil || env.Instance != nil)
}

// noValue is the answer for a value that has none because its type was given up.
func (b *binder) noValue() (Const, bool) {
	env := b.environment()
	env.gaveUp = true
	if env.chain != nil {
		env.chain.lost = true
	}
	b.refuse()
	return Const{}, false
}

// GaveUp reports whether something asked in env had no answer because it needs
// more specializations of classes than are followed, or itself. Where that is
// worth an error it has been reported, so that what asked for it has no value
// is not one of its own.
func (env *Env) GaveUp() bool { return env != nil && env.gaveUp }

// notSure notes, if b works for a specialization, that a value it takes may not
// be the one meant. What it takes once the question is given up says nothing of
// why it was.
func (b *binder) notSure() {
	if c := b.onChain(); c != nil && !c.ended() {
		c.unsure = true
	}
}

// enclosing notes that b takes the parameter sym from around the class
// a specialization is made of, if it does: the specialization's environment
// does not have what the instance gives it.
func (b *binder) enclosing(sym *Symbol) {
	if b.env == nil || b.env.chain == nil || sym.Scope == nil || b.env.defaultsOf(sym.Scope) || b.env.gives(sym) {
		return
	}
	switch sym.Scope.Kind {
	case ScopeClass, ScopePackage, ScopeUnit:
	default:
		b.notSure()
	}
}

// unknownAround reports whether the parameter or genvar sym has a value that b's
// environment, that of a specialization, does not know. Its default is not
// the answer: the specialization or instance in question may have another.
func (b *binder) unknownAround(sym *Symbol) bool {
	if b.env == nil || b.env.chain == nil || b.env.chain.probe != nil || sym.Scope == nil || b.env.gives(sym) {
		return false
	}
	return !b.env.defaultsOf(sym.Scope) && givesValues(sym.Scope) && (sym.Scope.Kind != ScopeClass || !ParamIsLocal(sym))
}

// guessed reports whether sym is a localparam of a class that is looked at as it
// is declared, whose value rests on a class specialized by its parameters:
// "$bits(h.v)" for a "K #(n) h". The defaults would give one that no use may have.
func (b *binder) guessed(sym *Symbol) bool {
	if b.env != nil && b.env.chain != nil || sym.Scope == nil || sym.Scope.Kind != ScopeClass || !ParamIsLocal(sym) {
		return false
	}
	d := b.m.dependsOn(sym, true)
	return d.specs && b.lacksAny(d.params)
}

func inGenericClass(s *Scope) bool {
	for ; s != nil; s = s.Parent {
		if d, ok := s.Node.(*ast.Class); ok && len(d.Params) > 0 {
			return true
		}
	}
	return false
}

// loopsItself reports whether the declaration of sym, a typedef or parameter of
// a class, needs itself whatever the values are, which is what the name check
// reports (specializationRules).
func (m *Model) loopsItself(sym *Symbol, building bool) bool {
	return m.probe(sym, building).itself
}

// loopsItself is Model.loopsItself for a question of b. Within a probe it is
// not asked: that would be a probe in itself, and so on.
func (b *binder) loopsItself(sym *Symbol) bool {
	return !b.around().probed() && b.m.loopsItself(sym, b.building)
}

// declaredLoop reports whether following the declaration of sym meets one that
// needs itself. What only its own setting makes look like a cycle does not
// count (see specProbe): "Cons #(Cons #(Nil)) h;" is none of Cons's doing.
func (b *binder) declaredLoop(sym *Symbol) bool {
	if b.around().probed() {
		return false
	}
	r := b.m.probe(sym, b.building)
	if r.itself {
		return true
	}
	for _, other := range r.others {
		if b.m.loopsItself(other, b.building) {
			return true
		}
	}
	return false
}

// probeResult is what the name check's probe finds from a declaration: whether
// it needs itself, and what else was met that looked as if it did.
type probeResult struct {
	itself bool
	others []*Symbol
}

func (m *Model) probe(sym *Symbol, building bool) probeResult {
	if r, ok := m.probed.Load(sym); ok {
		return r.(probeResult)
	}
	b := m.probeBinder(sym.Scope)
	b.building = building
	reported := false
	switch d := sym.Decl.(type) {
	case *ast.Typedef:
		reported = sym.Scope != nil && sym.Scope.Kind == ScopeClass
		b.typedefType(sym)
	case *ast.Parameter:
		b.probeParam(sym, d)
	case *ast.Class:
		for i := range d.Params {
			if sym.Child == nil {
				break
			}
			if p, ok := sym.Child.Own(d.Params[i].Name); ok && p.Decl == ast.Decl(&d.Params[i]) {
				b.scope = sym.Child
				b.probeParam(p, &d.Params[i])
			}
		}
	default:
		b.typeOfSymbol(sym)
	}
	var r probeResult
	for l := range b.env.chain.probe.looped {
		if l != sym {
			r.others = append(r.others, l)
		} else if reported {
			r.itself = true
		}
	}
	for l := range b.env.chain.probe.left {
		r.others = append(r.others, l)
	}
	m.probed.Store(sym, r)
	return r
}

// specProbe follows declarations by their text, for what they say of themselves
// whatever values they are given (LRM 6.18): everything is bound, both arms of
// a conditional included, and a parameter's default is needed only where the
// "#(...)" leaves the parameter out. Meeting the same text again, in the same
// setting, is then a cycle even if the values differ every time, and a file has
// only so many references; maxProbeWork is for one with more ways through them
// than can be followed. It is wrong for a type
// parameter that names different types ("Cons #(Cons #(Nil))"), so it serves
// only the name check, which asks about a declaration and its defaults. The
// values themselves decide nothing (see probeValue).
//
// Every type is worked out anew, and none taken from the model's cache, so that
// the answer does not depend on what was asked before.
type specProbe struct {
	open []probeStep
	// index finds the steps of open.
	index map[probeRef]int
	// closed holds the members met on a cycle. They have no type or value
	// for the rest of the chain, which keeps a type with several ways round
	// a cycle ("struct { C#(2*i)::S x; C#(2*i+1)::S y; } S") from being
	// followed along every one of them.
	closed map[*Symbol]bool
	// looped holds those of closed whose own declaration is part of the
	// cycle, and not only the parameters of the class they are in: what
	// specializationRules reports.
	looped map[*Symbol]bool
	// sites says which parameters each environment gives values.
	sites map[*Env]specSite
	// varies holds the parameters whose value in an environment is a
	// stand-in, and plain is set while an expression that has none is
	// evaluated (see probeValue).
	varies map[probeKey]bool
	plain  bool
	// answers holds what references name (see remember), reached is the
	// outermost open step that one inside the innermost led back to, and work
	// counts the references followed.
	answers map[probeRef]Type
	reached int
	work    int
	// failed holds the parameters found to have no value, which are not
	// followed again.
	failed map[probeKey]bool
	// left holds the parameters whose defaults were not looked at.
	left map[*Symbol]bool
	// given says for which classes an environment is made.
	given map[probeScope]bool
}

// probeRef is one reference into a specialization, or one parameter of it whose
// type or default is needed to make it.
type probeRef struct {
	sym  *Symbol  // the member, parameter or class it names
	site specSite // the values it gives
	from specSite // the values given where it is written
	// value is set if sym's value is asked for, not its type.
	value bool
}

// specSite says which parameters an environment gives values, as a place in
// the source: the "#(...)" written, by its first value, or a class all of
// whose parameters have one, or an interface behind a virtual interface. step
// counts those given so far while the environment is being made. The zero
// specSite gives none.
type specSite struct {
	at    *ast.ParamOverride
	class *Class
	iface *Scope // that of a virtual interface
	step  int
}

type probeStep struct {
	ref probeRef
	// made is set once the parameters are worked out and what is being
	// followed is the member's own declaration.
	made bool
}

// probeBinder is a binder in scope s with a probe of its own.
func (m *Model) probeBinder(s *Scope) *binder {
	c := newSpecChain()
	c.probe = &specProbe{index: map[probeRef]int{}, closed: map[*Symbol]bool{}, looped: map[*Symbol]bool{}, sites: map[*Env]specSite{}, varies: map[probeKey]bool{}, failed: map[probeKey]bool{}, answers: map[probeRef]Type{}, reached: math.MaxInt, left: map[*Symbol]bool{}, given: map[probeScope]bool{}}
	return onChain(&binder{m: m, scope: s, quiet: true}, c)
}

// probing is the probe b works for, or nil.
func (b *binder) probing() *specProbe {
	if b.env == nil || b.env.chain == nil {
		return nil
	}
	return b.env.chain.probe
}

// follow adds r to what is followed. It reports false, with r not added, if r
// is being followed already or its member is known to be on a cycle; a caller
// told true calls done when it has the answer.
func (p *specProbe) follow(r probeRef, made bool) bool {
	p.work++
	if p.closed[r.sym] || p.work > maxProbeWork {
		return false
	}
	if i, ok := p.index[r]; ok {
		p.reached = min(p.reached, i)
		for _, on := range p.open[i:] {
			p.closed[on.ref.sym] = true
			if on.made {
				p.looped[on.ref.sym] = true
			}
		}
		return false
	}
	p.index[r] = len(p.open)
	p.open = append(p.open, probeStep{r, made})
	return true
}

// made says that the parameters of the innermost reference are worked out.
func (p *specProbe) made() { p.open[len(p.open)-1].made = true }

func (p *specProbe) done() {
	n := len(p.open) - 1
	if p.reached >= n {
		p.reached = math.MaxInt
	}
	delete(p.index, p.open[n].ref)
	p.open = p.open[:n]
}

// remember keeps typ, what the innermost reference names, for the next time it
// is met: a file in which each class names the next one twice has more ways
// through it than can be followed. It is kept if it rests on no reference that
// is still open, and only where no type is given, as the text does not say
// which.
func (p *specProbe) remember(typ Type, from, made *Env) {
	n := len(p.open) - 1
	if p.reached >= n && (from == nil || len(from.Types) == 0) && len(made.Types) == 0 {
		p.answers[p.open[n].ref] = typ
	}
}

// step notes that env, being made, gives one more parameter a value.
func (p *specProbe) step(env *Env) {
	if p != nil {
		s := p.sites[env]
		s.step++
		p.sites[env] = s
	}
}

// followParam finds, with f, the type or default of the class parameter psym,
// needed with the values that the environment of at, being made, gives so far.
// It is unfollowed if the question ends.
func (b *binder) followParam(psym *Symbol, at *binder, f func() Type) Type {
	env, c := at.env, at.env.chain
	if p := c.probe; p != nil {
		if !p.follow(probeRef{sym: psym, from: p.sites[env]}, true) {
			return unfollowed
		}
		defer p.done()
		return f()
	}
	first := c.atDefault()
	if first && b.m.gaveUp(c, psym, false, env.Params, env.Types) {
		return unfollowed
	}
	if r, ok := c.follow(b, psym, false, env.Params, env.Types); !ok {
		return r.typ
	}
	n := at.set.Len()
	t := f()
	if s := &c.open[len(c.open)-1]; s.hashed && !IsInvalid(t) && at.set.Len() == n {
		// The question goes on to fill in the maps.
		s.params, s.types = maps.Clone(s.params), maps.Clone(s.types)
		c.done(specResult{typ: t})
	} else {
		c.done(specResult{})
	}
	if first {
		b.m.giveUpDefault(c, psym, false, env.Params, env.Types)
	}
	return t
}

// atDefault reports whether the question has met nothing yet, so that what it
// runs into in the default of a class parameter, which it needs to make the
// specialization it is about, is that default's doing. It is then remembered
// (giveUpDefault), as the member asked for is not followed after it.
func (c *specChain) atDefault() bool {
	return c.probe == nil && len(c.open) == 0 && !c.limit && !c.cycle
}

// giveUpDefault is giveUp for the default of the class parameter psym.
func (m *Model) giveUpDefault(c *specChain, psym *Symbol, value bool, params map[*Symbol]Const, types map[*Symbol]Type) {
	if c.limit || c.cycle {
		// The question goes on to fill in the maps.
		m.giveUp(c, psym, value, maps.Clone(params), maps.Clone(types))
	}
}
