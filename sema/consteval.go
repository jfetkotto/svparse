package sema

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// ConstKind says which field of a Const holds the value.
type ConstKind uint8

const (
	ConstInt ConstKind = iota
	ConstReal
	ConstString
	// ConstUnbounded is the value "$" (LRM 6.20.2.1): a parameter with no upper
	// limit. Nothing can be computed from it; $isunbounded tests for it.
	ConstUnbounded
	// ConstArray is an unpacked array or struct value: Elems holds one constant
	// per element or member, in declaration order, or for a compact array
	// each repeated stretch once (see Const.Elems and Runs).
	ConstArray
	// ConstAssoc is an associative array value (LRM 7.8): Keys, in index
	// order, and Elems, the value for each key.
	ConstAssoc
	// ConstNull is the null literal, and the only value a chandle holds at
	// compile time (LRM 6.14).
	ConstNull
	// ConstObject is a handle to a class object a constant function made
	// (LRM 8.4): copies of the handle share the object.
	ConstObject
)

// Const is the value of a constant expression (LRM 11.2.1): an integral value
// of any width, a real, or a string. A string of at most 4096 characters also
// keeps its bytes as an integral Int, as a string literal is one; Int is invalid
// for a longer one, which is its Str alone.
type Const struct {
	Kind ConstKind
	// wide is not 0 for a value whose type is integral and has more bits than
	// Int can hold: the number of characters they are. See constwide.go.
	wide int32
	Int  svint.Value
	Real float64
	Str  string
	// Elems are the elements of a ConstArray. They are never changed in
	// place: a value is shared freely (between parameters, arguments and the
	// variables of a constant function), and a store into one copies the
	// elements on its way down (copy-on-write). The one exception is a slice
	// that a running constant function made and has not shared, which it
	// writes in place (see interp.setPath).
	//
	// An array whose elements repeat ("'{default: v}", a replication, the
	// default of a variable) may be compact: Elems then holds each repeated
	// stretch once, and Runs says how often it is given, so the value costs
	// what is written in it, not what its type holds. Len, Elem and Elements
	// read the elements of either form.
	Elems []Const
	// Keys are a ConstAssoc's keys, sorted by assocCmp; never changed in
	// place either.
	Keys []Const
	// obj is the object of a ConstObject.
	obj *object
	// runs, unless nil, says how Elems repeat (see Runs); never changed.
	runs *constRuns
}

func intConst(v svint.Value) Const { return Const{Kind: ConstInt, Int: v} }
func realConst(f float64) Const    { return Const{Kind: ConstReal, Real: f} }

// Int64 returns an integral constant as a Go integer. It fails for a real, a
// string, a value with x or z bits, or one that does not fit.
func (c Const) Int64() (int64, bool) {
	if c.Kind != ConstInt || !c.numeral() {
		return 0, false
	}
	return c.Int.Int64()
}

// Invalid reports whether c is the zero value that evaluation returns when it
// computed nothing, or an aggregate made of such values. A parameter with such
// a value has no usable value, whatever diagnostics came with it. An aggregate
// is judged by its first and last elements, a few levels down, because a value
// that evaluation gave up on is invalid throughout, and a large table (or one
// whose elements share structure) must stay cheap to test.
func (c Const) Invalid() bool { return c.invalid(0) }

func (c Const) invalid(depth int) bool {
	switch c.Kind {
	case ConstInt:
		return !c.Int.Valid()
	case ConstArray, ConstAssoc:
		if depth >= 4 || len(c.Elems) == 0 {
			return false
		}
		return c.Elems[0].invalid(depth+1) || c.Elems[len(c.Elems)-1].invalid(depth+1)
	}
	return false
}

func (c Const) String() string {
	switch c.Kind {
	case ConstUnbounded:
		return "$"
	case ConstArray:
		// A value of more values than are listed is shown by its runs, in
		// their normal form (see normalizeSegs), and so are the arrays inside
		// it, so that showing it costs what it holds and two shapes of one
		// value show alike (see compactString).
		if c.leafCount(maxConstDense) > maxConstDense {
			return c.runForm().compactString()
		}
		return c.listString()
	case ConstReal:
		return fmt.Sprint(c.Real)
	case ConstString:
		if len(c.Str) > maxIntText {
			// For a message or a hover, which 2 MiB of text would drown. Two
			// that show alike still differ in Hash.
			return fmt.Sprintf("%q... (%d characters)", c.Str[:64], len(c.Str))
		}
		return fmt.Sprintf("%q", c.Str)
	case ConstNull:
		return "null"
	case ConstObject:
		return "object of class " + c.obj.class.Name
	}
	if !c.numeral() {
		return fmt.Sprintf("%d'h...%s", 8*int(c.wide), repeatTop(c.Int, c.Int.Width()+8).Hex())
	}
	return c.Int.String()
}

// Env is the state a constant evaluation reads and writes: parameter values
// that override their defaults, values of loop variables and constant-function
// locals, and the step budget that guarantees it ends. The zero value is ready
// to use; use one Env per elaborated instance. Types resolved under an Env
// follow its Params and Types (an array dimension "[W-1:0]" takes an
// override of W), and each Env keeps its own cache of them. Without an Env
// (nil) types are resolved once with the parameters' default values.
type Env struct {
	// Params overrides the value of a parameter, as an instantiation's
	// "#(.W(8))" does. The value is converted to the parameter's type.
	Params map[*Symbol]Const
	// Vars gives values to variables: a constant function's locals, or the
	// iterators of a method's "with" clause.
	Vars map[*Symbol]Const
	// Genvars gives the genvars of the enclosing generate loops their values
	// for this iteration. Elaboration sets it.
	Genvars *Genvars
	// Types gives type parameters their types, as "#(.T(logic [7:0]))" does,
	// and an overridden value parameter declared with no type or range the
	// type of its override, which it takes on (LRM 6.20.2). Type resolution
	// under this Env reads it.
	Types map[*Symbol]Type
	// Unset marks parameters that have no value for a reason already
	// reported or not to be reported: one with no default and given no value
	// in an element elaborated as it stands (LRM 6.20.1), or one whose
	// override did not evaluate. Their uses have no value and nothing is
	// reported for it, where an Env without the mark reports "has no value"
	// or evaluates the default. Elaboration sets it.
	Unset map[*Symbol]bool
	// MaxSteps bounds the number of expression nodes one top-level
	// evaluation may spend (see binder.evaluation); the default is ten
	// million, which real configuration code needs and which still stops a
	// runaway loop in seconds. Exceeding it is reported as a constant-limit error.
	MaxSteps int
	// open is set to see what holds whatever the parameters are (see
	// Model.whereWritten): one that an instance or specialization may give a
	// value has none, and a dimension that rests on one is openRange.
	open bool

	steps int
	depth int32 // nesting of constant function calls
	// nest counts the top-level evaluations running on this environment (see
	// binder.evaluation).
	nest int32
	// cur is the constant function call running now, statics the values of
	// the static class properties, and objects how many objects exist.
	cur     *interp
	statics map[*Symbol]Const
	objects int32
	// written counts the values held one by one in arrays too large to
	// hold whole (see interp.setPath), against maxConstDense.
	written int32
	cache   map[*Symbol]Const
	// tc holds the types resolved with these values: a typedef whose size
	// names a parameter differs from one environment to the next.
	tc     *typeCache
	active map[*Symbol]bool
	limit  bool
	// specLimited is set once a question asked in this environment met a
	// limit on specializations (see binder.answered), and specRecursion adds
	// up specChain.recursion. They fit where limit leaves room.
	specLimited   bool
	gaveUp        bool // see GaveUp
	specRecursion int32
	// entrySteps and entryObjects are the counters when the outermost evaluation
	// began (see nest).
	entrySteps   int
	entryObjects int32
	entryWritten int32
	// text is what this evaluation does with strings, nil until it does.
	text *textRun
	// memo holds the values of constant function calls already made (see
	// callMemo); effects counts the writes to class statics and the objects
	// made, which a call that did either must not be remembered across.
	memo    map[callMemo][]callResult
	effects int
	// Instance is the environment of the module instance that a generate
	// block or loop iteration's environment belongs to, or nil. A parameter
	// declared at the instance's own level cannot see a genvar, so it has one
	// value for every block of the instance: it is evaluated and cached there,
	// not again in each block.
	Instance *Env
	// Outer, for an instance of a module, interface or program declared inside
	// another (LRM 23.4), is the environment of the instance around it that
	// the declaration belongs to. "The outer name space is visible to the inner
	// module": a parameter of the outer one has the value of that instance (LRM
	// 23.10), so it is read there and not worked out here (see Env.home). Nil
	// for an instance of anything else, and for a block, which has Instance.
	Outer *Env
	// Within, for a specialization of a class declared in a design element, is
	// the environment of the instance it is declared in, a generate block's if it
	// is in one. The values the class takes from there are its own (LRM 8.25);
	// this is where the hierarchical names in its body start (LRM 23.6, 23.8).
	// Elaboration sets it if there are any (see Instance.Within).
	Within *Env
	// Interface, if set, gives the environment of the interface instance
	// behind sym, an interface port or an interface instance visible here, or
	// nil if it does not know it. A member or type read through sym then has
	// what that instance's parameters give it (LRM 25.3); without it, what
	// the interface's default parameters do. Elaboration sets it.
	Interface func(sym *Symbol) *Env
	// Definition, if set, is what the instance the environment belongs to is an
	// instance of. It is what tells which interface is behind a generic
	// "interface p" port (LRM 25.3.3). Elaboration sets it.
	Definition *Definition
	// Block, if set, gives the generate block called name, "g" or "f[1]",
	// directly inside what the environment belongs to: its environment and
	// scope, or nils if there is none. It is how "p.g.W" reaches a parameter
	// of a block of the interface behind a port (LRM 23.6). Elaboration sets
	// it.
	Block func(name string) (*Env, *Scope)
	// Hierarchy, if set, finds what the hierarchical name path reaches from
	// where the environment is: the symbol, the components of path left over
	// (members of its value) and the environment of the instance declaring it
	// (LRM 23.6, 23.8). Without it, or when it does not know, such a name is
	// typed by the declaring module's default parameters, if at all.
	// Elaboration sets it.
	Hierarchy func(path []string) (sym *Symbol, rest []string, env *Env, ok bool)
	// BitsChild finds the environment of a direct scalar module instance
	// before its hierarchy exists (LRM 20.6.2, 23.10). A nil environment
	// with known true means its parameters cannot be determined here.
	// Elaboration supplies this hook only for the build, never for forks.
	BitsChild func(instance *Symbol, member string) (env *Env, known bool)
	// Subroutines, if set, finds the task or function that a call by a simple
	// name, which no scope around the call declares, reaches from where the
	// environment is: the first declared in a scope above, through the
	// instances up to the root (LRM 23.8, 23.8.1). A call bound with it is
	// checked as a call of what it finds. Elaboration sets it.
	Subroutines SubroutineFinder
	// chain is set on an environment made to resolve a member of a class
	// specialization, for as long as that takes (see specChain).
	chain *specChain
	// classes is what is kept of the classes named in the environment, nil
	// until there is any.
	classes *envClasses
	// Missing, if set, reports whether path starts at a place of the elaborated
	// design and then names something that place does not have.
	Missing func(path []string) bool
	// Named, if set, is told of each name leading into another instance (LRM
	// 23.6, 23.8) bound with the environment, or with one whose Instance
	// chain reaches it, before Hierarchy is asked: the environment that sets
	// Named, the scope the name is written in and its components. Elaboration
	// sets it while it builds the design, to record what such a name depends
	// on; a fork (EnvForks), made once the design is built, does not carry it.
	Named func(env *Env, s *Scope, path []string)
	// Texts, if set, bounds the long strings that the parameters of the
	// environments sharing it hold together. Elaboration sets it, for the
	// design; a fork does not carry it.
	Texts *ParamTexts
}

// envClasses is what an environment keeps of the classes named in it.
type envClasses struct {
	// current holds the classes looked at with the environment, by scope (see
	// binder.currentClass).
	current map[*Scope]*Class
	// members holds the environments of the classes whose methods are called
	// from it (see binder.memberEnv).
	members map[*Class]*Env
	// defaults is the scope of the interface whose members are looked at
	// through a virtual interface: a parameter of it that has no value in the
	// environment has its default (see inVirtualInterface).
	defaults *Scope
	port     bool // through a port, so that the types of defaults are not known
}

// defaultsOf reports whether env looks at the interface with scope s through a
// virtual interface.
func (env *Env) defaultsOf(s *Scope) bool { return env.classes != nil && env.classes.defaults == s }

// ofClasses is env.classes, made if there is none.
func (env *Env) ofClasses() *envClasses {
	if env.classes == nil {
		env.classes = &envClasses{current: map[*Scope]*Class{}, members: map[*Class]*Env{}}
	}
	return env.classes
}

// plain reports whether env sets nothing a parameter's default could read: no
// overrides, variables, types, enclosing instance, interfaces, hierarchy or
// class statics. A parameter evaluated in such an environment has the value
// its declaration gives it in every other such environment (LRM 6.20.2).
func (env *Env) plain() bool {
	return !env.open && len(env.Params) == 0 && len(env.Vars) == 0 && env.Genvars == nil && len(env.Types) == 0 &&
		env.Instance == nil && env.Outer == nil && env.Within == nil && env.Interface == nil && env.Block == nil && env.Hierarchy == nil && env.Subroutines == nil &&
		env.Missing == nil && env.Named == nil && env.BitsChild == nil && len(env.statics) == 0
}

// instanceOf is what env is the environment of an instance of, or of something
// in one, or nil if it does not know.
func (env *Env) instanceOf() *Definition {
	for ; env != nil; env = env.Instance {
		if env.Definition != nil {
			return env.Definition
		}
		if env.Within != nil {
			return env.Within.instanceOf()
		}
		if env.Instance == env {
			break
		}
	}
	return nil
}

// named tells env.Named, the first set along the Instance chain, of the
// hierarchical name path written in s.
func (env *Env) named(s *Scope, path []string) {
	for ; env != nil; env = env.Instance {
		if env.Named != nil {
			env.Named(env, s, path)
			return
		}
		if env.Instance == env {
			return
		}
	}
}

// reached is what path reaches according to env.Hierarchy.
func (env *Env) reached(path []string) (*Symbol, []string, *Env, bool) {
	for ; env != nil; env = env.Instance {
		if env.Hierarchy != nil {
			return env.Hierarchy(path)
		}
		if env.Within != nil {
			return env.Within.reached(path)
		}
		if env.Instance == env {
			break
		}
	}
	return nil, nil, nil, false
}

// SubroutineFinder finds the task or function a call of name reaches upward
// (see Env.Subroutines), or nil. An interface rather than a func, so that
// setting one for each of many environments need not allocate.
type SubroutineFinder interface {
	Subroutine(name string) *Symbol
}

// subroutine is what env.Subroutines, the first set along the Instance chain,
// finds for a call of name, or nil.
func (env *Env) subroutine(name string) *Symbol {
	for ; env != nil; env = env.Instance {
		if env.Subroutines != nil {
			return env.Subroutines.Subroutine(name)
		}
		if env.Within != nil {
			return env.Within.subroutine(name)
		}
		if env.Instance == env {
			break
		}
	}
	return nil
}

// connected is the environment of the interface instance behind sym, or nil. A
// nested module sees the interfaces of the one around it (LRM 23.4).
func (env *Env) connected(sym *Symbol) *Env {
	for env != nil {
		if env.Interface != nil {
			if ie := env.Interface(sym); ie != nil {
				return ie
			}
		}
		if env.Within != nil {
			return env.Within.connected(sym)
		}
		if env.Instance == nil || env.Instance == env {
			env = env.Outer
		} else {
			env = env.Instance
		}
	}
	return nil
}

const defaultMaxSteps = 10_000_000

// types is the type cache of the environment, created on first use, or nil
// (the model's own cache) for a nil Env.
func (env *Env) types() *typeCache {
	if env == nil {
		return nil
	}
	if env.tc == nil {
		env.tc = newTypeCache()
	}
	return env.tc
}

// Eval binds and evaluates e as a constant expression in scope s. The result
// has the expression's self-determined type. Problems come back as
// diagnostics: undeclared names (from binding), and not-constant,
// circular-parameter and constant-limit errors (from evaluation).
func (m *Model) Eval(s *Scope, e ast.Expr, env *Env) (Const, []diag.Diagnostic) {
	return m.eval(s, e, env, false)
}

// eval is Eval, which leaves no upward reference behind if quiet (see Query).
func (m *Model) eval(s *Scope, e ast.Expr, env *Env, quiet bool) (Const, []diag.Diagnostic) {
	b := m.newBinder(s)
	b.quiet = quiet
	b.env, b.tc = env, env.types()
	defer b.evaluation()()
	be := b.bindSelf(e)
	if be == nil || IsInvalid(be.Type()) && !tooManyBits(be) {
		return Const{}, b.diags()
	}
	c, _ := b.evalConst(e, be)
	return c, b.diags()
}

// evalConst evaluates be, which is e bound, for a caller outside any constant
// function.
func (b *binder) evalConst(e ast.Expr, be BoundExpr) (Const, bool) {
	c, ok := b.evalText(be)
	if ok && hasObject(c) {
		return b.notConst("8.4", e, "a class object cannot leave the constant function that made it")
	}
	if _, ok := b.keepText(e, c); !ok {
		return Const{}, false
	}
	return c, ok
}

// EvalAssign binds e as the right side of an assignment to target, evaluates
// it, and converts the value to target, as a parameter's default is.
func (m *Model) EvalAssign(s *Scope, target Type, e ast.Expr, env *Env) (Const, []diag.Diagnostic) {
	b := m.newBinder(s)
	b.env, b.tc = env, env.types()
	defer b.evaluation()()
	be := b.bindAssign(target, e)
	if be == nil || IsInvalid(be.Type()) && !tooManyBits(be) {
		return Const{}, b.diags()
	}
	c, ok := b.evalText(be)
	if ok && !IsInvalid(target) {
		c = b.convAssign(c, target)
	}
	if _, ok := b.keepText(e, c); !ok {
		return Const{}, b.diags()
	}
	return c, b.diags()
}

// ResolveTypeExpr resolves an expression that names a type, such as the value
// of a "#(.T(int))" override or the default of "parameter type T = int", to a
// Type. It is Invalid if the expression is not a type.
func (m *Model) ResolveTypeExpr(s *Scope, e ast.Expr) (Type, []diag.Diagnostic) {
	b := m.newBinder(s)
	t := b.typeFromName(e)
	return t, b.diags()
}

// IsTypeExpr reports whether e, as seen from scope s, names a type rather than
// a value.
func (m *Model) IsTypeExpr(s *Scope, e ast.Expr) bool {
	switch e.(type) {
	case *ast.TypeExpr:
		return true
	}
	return s.ClassifyName(e) == NameType
}

// EvalBound evaluates an already bound expression.
func (m *Model) EvalBound(be BoundExpr, env *Env) (Const, []diag.Diagnostic) {
	b := m.newBinder(m.rootScope())
	b.env, b.tc = env, env.types()
	defer b.evaluation()()
	c, _ := b.evalText(be)
	return c, b.diags()
}

// ParamValue returns the value of a parameter symbol, converted to its type,
// honouring overrides in env.
func (m *Model) ParamValue(sym *Symbol, env *Env) (Const, []diag.Diagnostic) {
	b := m.newBinder(sym.Scope)
	b.env, b.tc = env, env.types()
	defer b.evaluation()()
	c, _ := b.paramValue(sym)
	return c, b.diags()
}

func (m *Model) rootScope() *Scope {
	for _, s := range m.units {
		return s
	}
	return nil
}

// paramInfo remembers a parameter's bound default.
type paramInfo struct {
	bound BoundExpr
	typ   Type
}

func (b *binder) environment() *Env {
	if b.env == nil {
		b.env = &Env{}
	}
	e := b.env
	if e.cache == nil {
		e.cache = map[*Symbol]Const{}
		e.active = map[*Symbol]bool{}
	}
	if e.MaxSteps <= 0 {
		e.MaxSteps = defaultMaxSteps
	}
	return e
}

// evaluation marks the start of a top-level evaluation on the binder's
// environment and returns the function that ends it. The environment is shared
// by every parameter of an instance and by the overrides written in its body,
// so what one evaluation spends or trips must not decide another: when the
// outermost one ends, the step and object counters go back to where it began
// and a tripped limit is cleared. The limit is reported where it trips; the
// flag only stops the frames unwinding from it running on.
func (b *binder) evaluation() func() {
	env := b.environment()
	if env.nest == 0 {
		env.entrySteps, env.entryObjects, env.entryWritten = env.steps, env.objects, env.written
		if env.text != nil {
			env.text.entry = env.text.made
		}
	}
	env.nest++
	return func() {
		env.nest--
		if env.nest == 0 {
			env.steps, env.objects, env.written = env.entrySteps, env.entryObjects, env.entryWritten
			if t := env.text; t != nil {
				if t.made > t.entry+maxLooseText {
					env.memo = nil // not to hold long arguments and results for good
				}
				t.made, t.refused = t.entry, nil
			}
			env.limit = false
		}
	}
}

// notConst reports that an expression is not constant.
//
// Not for an expression an operand of which was refused (see eval): it has
// no value because of that operand, not because it is not constant, and so
// is refused itself. Nor after a limit of this tool stopped the evaluation
// (Env.limit): what fails after it fails for want of the values it stopped,
// so the limit is the one thing reported.
func (b *binder) notConst(clause string, at ast.Expr, format string, args ...any) (Const, bool) {
	if b.refusedOperand() || b.env != nil && b.env.limit {
		return Const{}, false
	}
	var pos ast.Position
	if at != nil {
		pos = at.Pos()
	}
	b.errorf(diag.CodeNotConstant, clause, pos, format, args...)
	return Const{}, false
}

// eval evaluates a bound expression and converts the result to its type.
//
// A constant too large to evaluate is refused (constLimit), and so is every
// expression that fails for want of the value of a refused operand: each
// eval has a frame on b.refusing that an operand marks when it is refused,
// and an expression that fails with its frame marked is refused in turn,
// marking its own operand's frame, so that the limit is reported once, where
// it trips. A refused expression reports nothing of its own (see notConst),
// but its other operands are still evaluated (see alsoEval): in "P[x]", with
// P refused, x is reported as not constant, as it would be if P had a value.
func (b *binder) eval(be BoundExpr) (Const, bool) {
	return b.evalAs(be, wideRefused) // inlined, as a Const is large to copy
}

// evalText is eval where the value may be text of integral type that is too
// long to have an integral value here (see wideConst): where it becomes a
// string, or is converted to the type of what it is given to.
func (b *binder) evalText(be BoundExpr) (Const, bool) { return b.evalAs(be, wideAny) }

// evalWide is eval where the value may be one of an overWide type that is short
// (see constwide.go).
func (b *binder) evalWide(be BoundExpr) (Const, bool) { return b.evalAs(be, wideShort) }

// wideMode says which values of a type that is overWide an evaluation gives.
type wideMode uint8

const (
	wideRefused wideMode = iota // none
	wideShort                   // those that are a ConstInt, or can be made one
	wideAny
)

func (b *binder) evalAs(be BoundExpr, mode wideMode) (Const, bool) {
	env := b.environment()
	if env.limit {
		return Const{}, false
	}
	if p := b.probing(); p != nil && !p.plain {
		c, _, ok := b.probeValue(be)
		if ok && c.wide != 0 && mode != wideAny {
			return b.wideAs(be, c, mode)
		}
		return c, ok
	}
	b.refusing = append(b.refusing, false)
	c, ok := b.evalIn(env, be)
	k := len(b.refusing) - 1
	refused := b.refusing[k]
	b.refusing = b.refusing[:k]
	if !ok && refused {
		b.refuse()
	}
	if ok && c.wide != 0 && mode != wideAny {
		return b.wideAs(be, c, mode)
	}
	return c, ok
}

// refuse marks the expression being evaluated as refused (see eval).
func (b *binder) refuse() {
	if k := len(b.refusing) - 1; k >= 0 {
		b.refusing[k] = true
	}
}

// refusedOperand reports whether an operand of the expression being
// evaluated was refused (see eval).
func (b *binder) refusedOperand() bool {
	k := len(b.refusing) - 1
	return k >= 0 && b.refusing[k]
}

// alsoEval evaluates the operands of an expression after one of them was
// refused, for what they report: each is an operand it would have
// evaluated, whose own faults stand whatever the refused one's value (see
// eval). Their values are not wanted.
func (b *binder) alsoEval(bes ...BoundExpr) {
	if !b.refusedOperand() {
		return
	}
	for _, be := range bes {
		if be != nil {
			b.eval(be)
		}
	}
}

func (b *binder) evalIn(env *Env, be BoundExpr) (Const, bool) {
	env.steps++
	if env.steps > env.MaxSteps {
		env.limit = true
		var pos ast.Position
		if be.Source() != nil {
			pos = be.Source().Pos()
		}
		b.errorf(diag.CodeConstantLimit, "", pos, "constant evaluation exceeded %d steps", env.MaxSteps)
		return Const{}, false
	}
	if env.text != nil && env.text.made > maxHeldText+maxHeldText/2 && !b.holdsText(be.Source()) {
		return Const{}, false
	}
	if env.open && openSize(be.Type()) {
		return b.noValue()
	}
	c, ok := b.evalNode(be)
	if !ok {
		return Const{}, false
	}
	if c.Kind == ConstArray {
		switch be.(type) {
		case *BName, *BIndex, *BMember:
			// A value read back from a name already has its type: parameters
			// are converted when cached, variables when stored, arguments at
			// the call. Converting again copies the whole aggregate.
			return c, true
		}
	}
	if overWide(be.Type()) {
		return b.widen(be.Source(), c, be.Type())
	}
	switch be.(type) {
	case *BCond, *BConcat, *BReplicate, *BBinary, *BUnary:
		return b.convMerged(c, be.Type()), true
	}
	return b.conv(c, be.Type()), true
}

func (b *binder) evalNode(be BoundExpr) (Const, bool) {
	switch n := be.(type) {
	case *BBad:
		// A select on a bare method already has a specific error (LRM
		// 13.4.1). Report it even when binding happened in another pass.
		if b.bareMethodSelect(b.scope, n.Source()) {
			return Const{}, false
		}
		// A name that did not bind may belong to the type supplied for
		// a class parameter (LRM 8.25). Leave missing names to the name
		// check. This also applies when one parameter reads another.
		if b.methodDefault {
			switch n.Source().(type) {
			case *ast.Ident, *ast.ScopedName, *ast.Call:
				return b.noValue()
			}
		}
	case *BLiteral:
		return b.evalLiteral(n)
	case *BName:
		return b.evalName(n)
	case *BUnary:
		return b.evalUnary(n)
	case *BBinary:
		return b.evalBinary(n)
	case *BCond:
		return b.evalCond(n)
	case *BConcat:
		return b.evalConcat(n)
	case *BStream:
		return b.evalStream(n)
	case *BArrayConcat:
		return b.evalArrayConcat(n)
	case *BReplicate:
		return b.evalReplicate(n)
	case *BIndex:
		return b.evalIndex(n)
	case *BPartSelect:
		return b.evalPartSelect(n)
	case *BMember:
		return b.evalMember(n)
	case *BAssignPattern:
		return b.evalPattern(n)
	case *BCast:
		return b.evalCast(n)
	case *BInside:
		return b.evalInside(n)
	case *BCall:
		return b.evalCall(n)
	case *BTagged:
		return b.evalTagged(n)
	case *BThis:
		return b.evalThis(n)
	case *BNew:
		return b.evalNew(n)
	case *heldValue:
		return n.c, true
	}
	return b.notConst("11.2.1", be.Source(), "expression is not constant")
}

// evalCast gives the value a variable of the cast's type would hold after being
// assigned the operand (LRM 6.24.1); evalIn converts it to that type.
func (b *binder) evalCast(n *BCast) (Const, bool) {
	x, ok := b.evalText(n.X)
	switch {
	case !ok:
		return Const{}, false
	case n.unsure:
		if IsInvalid(n.typ) {
			b.refuse() // for a reason already reported, or noted where the size was asked
			return Const{}, false
		}
		return b.noValue()
	case n.over:
		return b.noIntegral(n.src)
	}
	if n.Kind == CastSign {
		if IsSigned(n.typ) {
			if x, ok = b.shorten(x); !ok {
				return b.noIntegral(n.src)
			}
		}
		if x.Kind == ConstInt {
			x.Int = withSign(x.Int, IsSigned(n.typ))
		}
	}
	from := n.X.Type()
	_, handle := Resolve(from).(*Class)
	_, toHandle := Resolve(n.typ).(*Class)
	if n.Kind == CastType && Assignment(n.typ, from) == Incompatible && (bitStreamCast(n.typ, from) || handle && !toHandle) {
		out, wide, ok := b.castStream(x, n.typ, from)
		if wide {
			return b.noIntegral(n.src)
		}
		if !ok {
			return b.notConst("11.2.1", n.src, "cannot cast the value of %s to %s", from, n.typ)
		}
		return out, true
	}
	return assigned(x, n.typ), true
}

func (b *binder) evalLiteral(n *BLiteral) (Const, bool) {
	switch n.Kind {
	case ast.LitInt:
		return intConst(n.Value), true
	case ast.LitUnbasedUnsized:
		w := widthOf(n.typ)
		if w == 0 {
			w = 1
		}
		if overWide(n.typ) {
			// One bit, and all of the others repeat it.
			return Const{Kind: ConstInt, Int: svint.Fill(n.Value.Bit(0), 1, IsSigned(n.typ)), wide: int32(widthOf(n.typ) / 8)}, true
		}
		return intConst(svint.Fill(n.Value.Bit(0), w, false)), true
	case ast.LitReal, ast.LitTime:
		return realConst(n.Real), true
	case ast.LitString:
		if n.Value.Valid() {
			return intConst(n.Value), true
		}
		if b.textTooLong(n.src, len(n.Str)) {
			return Const{}, false
		}
		return wideConst(n.Str), true
	}
	if n.Kind == ast.LitUnbounded {
		if b.dollar != nil {
			return intConst(svint.FromInt64(32, *b.dollar).AsSigned()), true
		}
		return Const{Kind: ConstUnbounded}, true
	}
	return Const{Kind: ConstNull}, true
}

func (b *binder) evalName(n *BName) (Const, bool) {
	if n.Hierarchical {
		return b.notConst("6.20.2", n.src, "a hierarchical name is not a constant")
	}
	if n.Spec != nil {
		// Check the read, not the binding. A skipped branch or a type
		// query need not evaluate the selected parameter (LRM 13.4.3).
		if it := b.env.cur; it != nil && it.invocation != nil && n.Sym.Kind == SymParameter {
			// Compare macro uses. Different files and tokens of the same
			// expansion have no relative order in these positions.
			if writtenBefore(it.invocation.Pos().Outermost(), n.Sym.Pos().Outermost()) {
				return b.notConst("13.4.3", n.src, "parameter %q is declared after the constant function call", n.Sym.Name)
			}
		}
		if isProperty(n.Sym) {
			if !isStaticProperty(n.Sym) && b.noObject() {
				return b.propertyValue(n.src, n.Sym) // which says so
			}
			return b.noValue() // what another specialization holds is not followed
		}
		r := b.inClass(n.Spec, n.Sym, true, n.src.Pos(), func() specResult {
			c, ok := b.evalSymbol(n)
			if !ok {
				return specResult{}
			}
			return specResult{val: &c}
		})
		if r.val == nil {
			return Const{}, false
		}
		return *r.val, true
	}
	if n.Via == nil {
		return b.evalSymbol(n)
	}
	var c Const
	var ok bool
	b.inInterface(n.Via, func() { c, ok = b.evalSymbol(n) })
	return c, ok
}

// evalSymbol is the value of n's symbol in the current environment.
func (b *binder) evalSymbol(n *BName) (Const, bool) {
	env := b.environment()
	switch n.Sym.Kind {
	case SymParameter:
		return b.paramValue(n.Sym)
	case SymEnumMember:
		if n.src != nil && beforeMember(n.Sym, n.src) {
			return b.noValue() // read too early, which the name check reports
		}
		if en, ok := Resolve(n.typ).(*Enum); ok {
			if m, ok := en.member(n.Sym.Name); ok {
				if m.Unknown {
					return b.noValue()
				}
				return intConst(m.Value), true
			}
		}
	case SymGenvar, SymLoopVar, SymVariable, SymArg:
		if isProperty(n.Sym) {
			return b.propertyValue(n.src, n.Sym)
		}
		if c, ok := env.Vars[n.Sym]; ok {
			return c, true
		}
		if c, ok := env.Genvars.Lookup(n.Sym); ok {
			return c, true
		}
		if c, ok := env.Params[n.Sym]; ok {
			return c, true // of the block around a class (see Model.around)
		}
		if c, ok := env.genvar(n.Sym); ok {
			return c, true
		}
		if n.mayInherit || b.unknownAround(n.Sym) {
			return b.noValue()
		}
	}
	return b.notConst("11.2.1", n.src, "%q is not a constant", n.Sym.Name)
}

// paramValue evaluates a parameter: its override if env has one, else its
// default, in either case converted to the parameter's type. A parameter whose
// value depends on itself is an error.
func (b *binder) paramValue(sym *Symbol) (Const, bool) {
	env := b.environment()
	b.enclosing(sym)
	if c, ok := env.cache[sym]; ok {
		return c, true
	}
	if home := env.home(sym); home != env {
		if home == nil {
			return b.noValue()
		}
		defer b.useEnv(home)()
		defer b.evaluation()()
		c, ok := b.paramValue(sym)
		if !ok && home.gaveUp {
			env.gaveUp = true // for a reason reported in the outer instance
		}
		return c, ok
	}
	if p := b.probing(); p != nil {
		return b.probeParamValue(p, env, sym)
	}
	if b.unknownAround(sym) || b.guessed(sym) || env.open && !ParamIsLocal(sym) {
		return b.noValue()
	}
	shared := sym.Scope != nil && (sym.Scope.Kind == ScopePackage || sym.Scope.Kind == ScopeUnit)
	if v, ok := b.m.pkgParams.Load(sym); ok && shared {
		return v.(Const), true
	}
	byDefault := !shared && env.plain() && sym.Scope != nil &&
		(sym.Scope.Kind == ScopeModule || sym.Scope.Kind == ScopeInterface || sym.Scope.Kind == ScopeProgram)
	if byDefault {
		if v, ok := b.m.defaultParams.Load(sym); ok {
			env.cache[sym] = v.(Const)
			return v.(Const), true
		}
	}
	if in := env.Instance; in != nil && in != env && sym.Scope != nil {
		switch sym.Scope.Kind {
		case ScopeModule, ScopeInterface, ScopeProgram:
			defer b.useEnv(in)()
			defer b.evaluation()()
			return b.paramValue(sym)
		}
	}
	if env.active[sym] {
		b.dependsOnItself(sym)
		return Const{}, false
	}
	env.active[sym] = true
	defer delete(env.active, sym)

	decl, ok := sym.Decl.(*ast.Parameter)
	if !ok {
		return Const{}, false
	}
	if ov, ok := env.Params[sym]; ok {
		c := ov
		if decl.Type.Name != "" || len(decl.Type.PackedDims) > 0 || decl.Type.Signed || decl.Type.Unsigned {
			c = b.conv(ov, b.typeOfSymbol(sym)) // a typed parameter converts its override
		} // an untyped one takes the type of the value it is given (LRM 6.20.2)
		env.cache[sym] = c
		return c, true
	}
	if env.text != nil && env.text.refused[sym] {
		b.refuse()
		return Const{}, false
	}
	if env.Unset[sym] {
		// No value, for a reason already reported: an override that did
		// not evaluate, or one an unrooted element is not given; or one that
		// was not known where a specialization was named (Class.lacks).
		return b.noValue()
	}
	if decl.DefaultExpr == nil {
		if !decl.Assigned { // a malformed default is a syntax error already
			b.errorf(diag.CodeNotConstant, "6.20.1", sym.Pos(), "parameter %q has no value", sym.Name)
		}
		return Const{}, false
	}
	if len(decl.UnpackedDims) > 0 || decl.Type.Name != "" {
		// A value too large to evaluate is refused before its default is
		// bound, which for '{default: v} is a bound item per element.
		if t := b.typeOfSymbol(sym); constTooLarge(t) {
			return b.constLimitAt(decl.DefaultExpr, t)
		}
	}
	if sym.Scope != nil && sym.Scope.Kind == ScopeClass {
		defer b.forbidStaticReads()()
	}
	info := b.paramBound(sym, decl)
	if stopped(info.typ) || env.open && openSize(info.typ) {
		return b.noValue()
	}
	if info.bound == nil {
		return Const{}, false
	}
	c, ok := b.evalText(info.bound)
	if !ok {
		if b.refusedOperand() {
			t := env.textRun()
			if t.refused == nil {
				t.refused = map[*Symbol]bool{}
			}
			t.refused[sym] = true
		}
		return Const{}, false
	}
	if hasObject(c) {
		return b.notConst("8.4", decl.DefaultExpr, "a class object cannot leave the constant function that made it")
	}
	c = b.convAssign(c, info.typ)
	long, ok := b.keepText(decl.DefaultExpr, c)
	if !ok {
		return Const{}, false
	}
	env.cache[sym] = c
	if shared {
		// The same in every environment: evaluate it once (black-parrot's
		// configuration table is a 128-entry array of wide structs).
		b.m.keepParam(&b.m.pkgParams, sym, c, long)
	}
	if byDefault && env.plain() {
		// Every parameter takes its default here, so the value is the
		// definition's own: CheckNames binds each expression in a fresh
		// environment, and cva6 would otherwise evaluate the default of
		// CVA6Cfg, a call of build_config, once for each of its 227 uses.
		b.m.keepParam(&b.m.defaultParams, sym, c, long)
	}
	return c, true
}

// dependsOnItself reports the parameter sym, whose value leads back to it.
func (b *binder) dependsOnItself(sym *Symbol) {
	b.errorf(diag.CodeCircularParameter, "6.20.1", sym.Pos(), "parameter %q depends on itself", sym.Name)
}

func (b *binder) paramBound(sym *Symbol, decl *ast.Parameter) *paramInfo {
	tc := b.cache()
	if info, ok := cached(b, tc, paramInfos, sym); ok {
		return info
	}
	defer b.claim(tc)()
	if info, ok := cached(b, tc, paramInfos, sym); ok {
		return info
	}
	info := &paramInfo{}
	keep(b, tc, paramInfos, sym, info)
	b.withScope(sym.Scope, func() {
		info.typ = b.typeOfSymbol(sym)
		if IsInvalid(info.typ) {
			return
		}
		if decl.Type.Name == "" && len(decl.Type.PackedDims) == 0 {
			info.bound = b.bindInferredParameter(decl.DefaultExpr)
		} else {
			info.bound = b.bindAssign(info.typ, decl.DefaultExpr)
		}
	})
	return info
}

// conv converts a constant to type t: widening or narrowing an integer by its
// own signedness, rounding a real to an integer, turning an integer into a
// real, or reading a string as its bytes (LRM 11.8.2, 6.12.2). To a type too
// wide for any value see convWide.
func (b *binder) conv(c Const, t Type) Const {
	if c.Kind == ConstUnbounded || c.Kind == ConstNull || c.Kind == ConstObject {
		return c
	}
	if c.Kind == ConstArray || isUnpackedAggregate(t) {
		return b.convAggregate(c, t, 0)
	}
	t = Resolve(t)
	realType, _ := t.(*Real)
	switch {
	case realType != nil:
		// A shortreal holds a C float (LRM 6.12). Round into that format
		// before storing the result in the evaluator's float64 container.
		if realType.Kind == KindShortreal {
			if c.wide != 0 {
				c = shortrealWideOperand(c)
			}
			if c.Kind == ConstReal || c.Kind == ConstInt && c.Int.Valid() {
				return realConst(shortrealFromBits(shortrealBits(c)))
			}
		}
		// Clear only X and Z bits before interpreting the signed value or
		// testing the repeated high bit of a wide integer (LRM 6.12.1).
		if c.Kind == ConstInt && c.Int.Valid() && !c.Int.IsKnown() {
			c.Int = twoState(c.Int)
		}
		if c.wide != 0 {
			return realConst(wideReal(c))
		}
		if c.Kind == ConstInt {
			f, _ := c.Int.Float64()
			return realConst(f)
		}
		return c
	case overWide(t):
		return convWide(c, t)
	case IsIntegral(t):
		w, signed, four := widthOf(t), IsSigned(t), IsFourState(t)
		var v svint.Value
		switch c.Kind {
		case ConstString:
			v = textBits(c.Str, w)
		case ConstReal:
			v = svint.FromFloat64(c.Real, w, signed)
		default:
			v = c.Int
			if c.wide != 0 {
				v = repeatTop(v, w)
			}
			if !signed {
				v = v.AsUnsigned()
			}
			v = v.Resize(w)
		}
		v = withSign(v, signed)
		if !four && !v.IsKnown() {
			v = twoState(v)
		}
		return intConst(v)
	case t == String:
		if c.Kind == ConstInt || c.wide != 0 {
			s := stringOf(c)
			b.madeText(len(s))
			return strConst(s)
		}
	}
	return c
}

// convAssign converts the value of an assignment's right side to the type of
// its left (see assigned).
func (b *binder) convAssign(c Const, t Type) Const { return b.conv(assigned(c, t), t) }

// assigned extends c, the value of an assignment's right side, to the width of
// the left side's type t. The left side takes no part in the right's type (LRM
// 11.8.1), so a narrower signed value is extended with its sign even into an
// unsigned target (LRM 10.7), which conv, converting to the type an expression
// was given, does not do.
func assigned(c Const, t Type) Const {
	if c.Kind == ConstInt && c.wide == 0 && c.Int.Signed() && IsIntegral(Resolve(t)) {
		if w := widthOf(Resolve(t)); w > c.Int.Width() {
			c.Int = c.Int.Resize(w)
		}
	}
	return c
}

// twoState replaces the x and z bits of v with 0.
func twoState(v svint.Value) svint.Value {
	n := new(big.Int)
	for i := 0; i < v.Width(); i++ {
		if v.Bit(i) == svint.Bit1 {
			n.SetBit(n, i, 1)
		}
	}
	return svint.FromBig(v.Width(), v.Signed(), n)
}

// operand rejects values an operator cannot use: "$" and aggregates.
func (b *binder) operand(at ast.Expr, cs ...Const) bool {
	for _, c := range cs {
		switch c.Kind {
		case ConstUnbounded, ConstArray, ConstAssoc:
			b.notConst("6.20.7", at, "an unbounded value or aggregate cannot be an operand here")
			return false
		case ConstNull, ConstObject:
			b.notConst("8.4", at, "a handle or null can only be compared for equality here")
			return false
		}
	}
	return true
}

// handleCompare evaluates ==, !=, === and !== when an operand is a handle:
// null, the only value a chandle holds at compile time (LRM 6.14, 11.4.5).
func handleCompare(op string, x, y Const) (Const, bool) {
	handle := func(c Const) bool { return c.Kind == ConstNull || c.Kind == ConstObject }
	if !handle(x) && !handle(y) {
		return Const{}, false
	}
	switch op {
	case "==", "===", "!=", "!==":
	default:
		return Const{}, false
	}
	same := x.Kind == y.Kind && x.obj == y.obj
	if op == "!=" || op == "!==" {
		same = !same
	}
	return intConst(svint.FromBool(same)), true
}

func (b *binder) evalUnary(n *BUnary) (Const, bool) {
	x, ok := b.evalWide(n.X)
	if !ok || !b.operand(n.src, x) {
		return Const{}, false
	}
	if x.Kind == ConstReal {
		switch n.Op {
		case "+":
			return x, true
		case "-":
			return realConst(-x.Real), true
		case "!":
			return intConst(svint.FromBool(x.Real == 0)), true
		}
		return b.notConst("11.3", n.src, "operator %s does not apply to a real", n.Op)
	}
	v := x.Int
	if x.wide != 0 && (n.Op == "^" || n.Op == "~^" || n.Op == "^~") && topBit(v) == svint.Bit1 {
		return b.noIntegral(n.src) // how many bits are set depends on the width
	}
	if n.Op == "+" || n.Op == "-" || n.Op == "~" {
		if overWide(n.typ) {
			return b.wideUnary(n, x)
		}
		v = b.convMerged(x, n.typ).Int
	}
	if v = unaryOp(n.Op, v); v.Valid() {
		return intConst(v), true
	}
	return b.notConst("11.3", n.src, "operator %s is not supported in constant expressions", n.Op)
}

func unaryOp(op string, v svint.Value) svint.Value {
	switch op {
	case "+":
		return v
	case "-":
		return svint.Neg(v)
	case "~":
		return svint.Not(v)
	case "!":
		return svint.LogicalNot(v)
	case "&":
		return svint.RedAnd(v)
	case "|":
		return svint.RedOr(v)
	case "^":
		return svint.RedXor(v)
	case "~&":
		return svint.RedNand(v)
	case "~|":
		return svint.RedNor(v)
	case "~^", "^~":
		return svint.RedXnor(v)
	}
	return svint.Value{}
}

func (b *binder) evalBinary(n *BBinary) (Const, bool) {
	if xt, ok := n.X.(*BTypeRef); ok {
		if yt, ok := n.Y.(*BTypeRef); ok {
			return b.compareTypes(n, xt, yt)
		}
	}
	mode := wideShort
	if IsReal(n.typ) {
		// Floating conversion can use the full value even when the
		// integral operand is held as text (LRM 6.12.1).
		mode = wideAny
	}
	x, ok := b.evalAs(n.X, mode)
	if !ok {
		if n.Op != "&&" && n.Op != "||" && n.Op != "->" {
			b.alsoEval(n.Y) // not one the left might have kept from running
		}
		return Const{}, false
	}
	// && and || do not evaluate their right operand once the left decides
	// the result (LRM 11.4.7), nor -> once its left is false (LRM 11.4.7).
	if x.Kind == ConstInt || x.Kind == ConstString || x.Kind == ConstReal {
		switch t := svint.Truth(truth(x)); {
		case n.Op == "&&" && t == svint.Bit0:
			return intConst(svint.FromBit(svint.Bit0)), true
		case n.Op == "||" && t == svint.Bit1:
			return intConst(svint.FromBit(svint.Bit1)), true
		case n.Op == "->" && t == svint.Bit0:
			return intConst(svint.FromBit(svint.Bit1)), true
		}
	}
	y, ok := b.evalAs(n.Y, mode)
	if ok {
		if c, isHandle := handleCompare(n.Op, x, y); isHandle {
			return c, true
		}
	}
	if ok && equalityOps[n.Op] && x.Kind == ConstArray && y.Kind == ConstArray {
		return b.evalAggregateEquality(n, x, y)
	}
	if !ok || !b.operand(n.src, x, y) {
		return Const{}, false
	}
	if overWide(n.typ) {
		return b.wideBinary(n, x, y)
	}
	if y.wide != 0 && shiftOps[n.Op] && !IsReal(n.typ) {
		if topBit(y.Int) != svint.Bit0 && (n.Op != "**" || !y.Int.Signed()) {
			return b.noIntegral(n.src)
		}
		y.wide = 0
	}
	return b.binaryOp(n, n.typ, &x, &y)
}

// binaryOp is the value of n for the operands x and y, computed in the type t.
func (b *binder) binaryOp(n *BBinary, t Type, x, y *Const) (Const, bool) {
	op := n.Op
	switch {
	case logicOps[op]:
		return b.evalLogic(n, *x, *y)
	case relOps[op]:
		return b.evalRel(n, *x, *y)
	case shiftOps[op] && op != "**":
		if x.Kind != ConstInt || y.Kind != ConstInt {
			return b.notConst("11.4.10", n.src, "shift operands must be integral")
		}
		xv := b.convMerged(*x, t).Int
		fn := map[string]func(a, c svint.Value) svint.Value{"<<": svint.Shl, ">>": svint.Shr, "<<<": svint.Sshl, ">>>": svint.Sshr}[op]
		return intConst(fn(xv, y.Int.AsUnsigned())), true
	}
	if IsReal(n.typ) {
		return b.evalRealArith(n, *x, *y)
	}
	xv, yv := b.convMerged(*x, t).Int, b.convMerged(*y, t).Int
	switch op {
	case "+":
		return intConst(svint.Add(xv, yv)), true
	case "-":
		return intConst(svint.Sub(xv, yv)), true
	case "*":
		return intConst(svint.Mul(xv, yv)), true
	case "/":
		return intConst(svint.Div(xv, yv)), true
	case "%":
		return intConst(svint.Mod(xv, yv)), true
	case "&":
		return intConst(svint.And(xv, yv)), true
	case "|":
		return intConst(svint.Or(xv, yv)), true
	case "^":
		return intConst(svint.Xor(xv, yv)), true
	case "~^", "^~":
		return intConst(svint.Xnor(xv, yv)), true
	case "**":
		return intConst(svint.Pow(xv, y.Int)), true
	}
	if op == "&&&" || op == "matches" {
		// constant_expression has the ?: form but no cond_predicate (LRM
		// A.8.3), and its operators are those of Table 11-1 (11.2.1).
		return b.notConst("11.2.1", n.src, "a constant expression has no '%s' clause: a cond_predicate is not a constant_expression", op)
	}
	return b.notConst("11.3", n.src, "operator %s is not supported in constant expressions", op)
}

func (b *binder) evalRealArith(n *BBinary, x, y Const) (Const, bool) {
	// Convert each operand just before use (LRM 11.8.2). For shortreal,
	// evalIn rounds the result again before a wider context can use it.
	a, c := b.conv(x, n.typ).Real, b.conv(y, n.typ).Real
	switch n.Op {
	case "+":
		return realConst(a + c), true
	case "-":
		return realConst(a - c), true
	case "*":
		return realConst(a * c), true
	case "/":
		return realConst(a / c), true
	case "**":
		return realConst(math.Pow(a, c)), true
	}
	return b.notConst("11.3.1", n.src, "operator %s does not apply to reals", n.Op)
}

// logical is c as a condition: 1 if it is true, 0 if it is zero, or x (LRM 12.4,
// 11.4.7).
func logical(c Const) svint.Bit { return svint.Truth(truth(c)) }

func truth(c Const) svint.Value {
	switch c.Kind {
	case ConstNull:
		return svint.FromBool(false) // a null handle is false (LRM 12.4)
	case ConstObject:
		return svint.FromBool(true)
	case ConstReal:
		return svint.FromBool(c.Real != 0)
	case ConstString:
		return svint.FromBool(c.Str != "")
	}
	return c.Int
}

func (b *binder) evalLogic(n *BBinary, x, y Const) (Const, bool) {
	a, c := truth(x), truth(y)
	switch n.Op {
	case "&&":
		return intConst(svint.LogicalAnd(a, c)), true
	case "||":
		return intConst(svint.LogicalOr(a, c)), true
	case "->":
		return intConst(svint.Implies(a, c)), true
	}
	return intConst(svint.Equiv(a, c)), true
}

// evalAggregateEquality evaluates ==, !=, === or !== on two unpacked arrays
// or unpacked structs: they are equal when every pair of elements is (LRM
// 7.4.3, 11.2.2). With == and != an unknown element comparison makes the
// result unknown unless another pair already differs.
func (b *binder) evalAggregateEquality(n *BBinary, x, y Const) (Const, bool) {
	op := "=="
	if n.Op == "===" || n.Op == "!==" {
		op = "==="
	}
	r, ok := b.aggregateEqual(n, op, Resolve(n.OperandType), x, y)
	if !ok {
		return Const{}, false
	}
	if n.Op == "!=" || n.Op == "!==" {
		r = svint.Not(r)
	}
	return intConst(r), true
}

func (b *binder) aggregateEqual(n *BBinary, op string, t Type, x, y Const) (svint.Value, bool) {
	if x.Kind != ConstArray || y.Kind != ConstArray {
		leaf := &BBinary{exprInfo: n.exprInfo, Op: op, X: n.X, Y: n.Y, OperandType: t, XSelf: n.XSelf, YSelf: n.YSelf}
		c, ok := b.evalRel(leaf, x, y)
		return c.Int, ok
	}
	if x.Len() != y.Len() {
		return svint.FromBool(false), true
	}
	elem := func(i int) Type {
		switch t := t.(type) {
		case *UnpackedArray:
			return t.Elem
		case *DynamicArray:
			return t.Elem
		case *Queue:
			return t.Elem
		case *Struct:
			if i < len(t.Members) {
				return t.Members[i].Type
			}
		}
		return Invalid
	}
	r := svint.FromBool(true)
	if x.runs == nil && y.runs == nil {
		// Two plain values, element by element, as always.
		for i := range x.Elems {
			e, ok := b.aggregateEqual(n, op, Resolve(elem(i)), x.Elems[i], y.Elems[i])
			if !ok {
				return svint.Value{}, false
			}
			r = svint.LogicalAnd(r, e)
			if svint.Truth(r) == svint.Bit0 {
				break
			}
		}
		return r, true
	}
	// Pairs of elements that repeat together are compared once (see
	// eachPair): comparing them again could only give the same answer. A
	// comparison that could not be made before arrays were compact, of more
	// than maxConstDense elements or of two compact values, counts each pair
	// it compares against the step budget, so that a loop of them cannot
	// run free. A plain value against a compact one of at most that many is
	// not charged, as comparing it with the plain form never was.
	ok := true
	env := b.environment()
	charge := x.Len() > maxConstDense || x.runs != nil && y.runs != nil
	if !charge && (x.runs == nil || y.runs == nil) {
		// A plain value against a compact one: each element once, walking
		// the compact one's runs in order, as fast as two plain ones.
		wx, wy := &walker{c: x}, &walker{c: y}
		for pos := 0; pos < x.Len(); {
			m, _, sx := wx.span(pos)
			my, _, sy := wy.span(pos)
			m = min(m, my)
			for i := range m {
				e, ok := b.aggregateEqual(n, op, Resolve(elem(pos+i)), sx.next(), sy.next())
				if !ok {
					return svint.Value{}, false
				}
				if r = svint.LogicalAnd(r, e); svint.Truth(r) == svint.Bit0 {
					return r, true
				}
			}
			pos += m
		}
		return r, true
	}
	eachPair(x, y, func(i int, a, c Const) bool {
		// The budget is checked at each pair, so that one comparison stops
		// where the budget runs out, whatever follows it.
		if charge {
			if env.steps++; env.steps > env.MaxSteps {
				env.limit = true
				var pos ast.Position
				if n.Source() != nil {
					pos = n.Source().Pos()
				}
				b.errorf(diag.CodeConstantLimit, "", pos, "constant evaluation exceeded %d steps", env.MaxSteps)
				ok = false
				return false
			}
		}
		var e svint.Value
		if e, ok = b.aggregateEqual(n, op, Resolve(elem(i)), a, c); !ok {
			return false
		}
		r = svint.LogicalAnd(r, e)
		return svint.Truth(r) != svint.Bit0
	})
	if !ok {
		return svint.Value{}, false
	}
	return r, true
}

func (b *binder) evalRel(n *BBinary, x, y Const) (Const, bool) {
	ot := Resolve(n.OperandType)
	if ot == String || x.Kind == ConstString && y.Kind == ConstString && IsInvalid(ot) {
		if work := min(len(x.Str), len(y.Str)) / textPerStep; work > 0 && !b.spend(n.src, work) {
			return Const{}, false
		}
		var r bool
		switch n.Op {
		case "==", "===", "==?":
			r = x.Str == y.Str
		case "!=", "!==", "!=?":
			r = x.Str != y.Str
		case "<":
			r = x.Str < y.Str
		case "<=":
			r = x.Str <= y.Str
		case ">":
			r = x.Str > y.Str
		default:
			r = x.Str >= y.Str
		}
		return intConst(svint.FromBool(r)), true
	}
	if IsReal(ot) {
		a, c := b.conv(x, typeReal).Real, b.conv(y, typeReal).Real
		var r bool
		switch n.Op {
		case "==", "===", "==?":
			r = a == c
		case "!=", "!==", "!=?":
			r = a != c
		case "<":
			r = a < c
		case "<=":
			r = a <= c
		case ">":
			r = a > c
		default:
			r = a >= c
		}
		return intConst(svint.FromBool(r)), true
	}
	if IsInvalid(ot) || x.Kind != ConstInt || y.Kind != ConstInt {
		return b.notConst("11.2.1", n.src, "operands of %s are not constant values", n.Op)
	}
	var xv, yv svint.Value
	if overWide(ot) {
		var ok bool
		if xv, yv, ok = b.alike(n.src, x, y, ot); !ok {
			return Const{}, false
		}
	} else {
		xv, yv = b.convMerged(x, ot).Int, b.convMerged(y, ot).Int
	}
	fn := map[string]func(a, c svint.Value) svint.Value{
		"==": svint.Eq, "!=": svint.Ne, "===": svint.CaseEq, "!==": svint.CaseNe, "==?": svint.WildEq, "!=?": svint.WildNe,
		"<": svint.Lt, "<=": svint.Le, ">": svint.Gt, ">=": svint.Ge,
	}[n.Op]
	return intConst(fn(xv, yv)), true
}

// convMerged applies operand and result widths and signs without clearing
// x bits introduced by a merge of two-state enum values. The enum
// keeps its declared type, but only assignment or a cast converts the
// intermediate value to two-state (LRM 11.3.4, 11.4.11).
func (b *binder) convMerged(c Const, t Type) Const {
	if c.Kind == ConstInt && !c.Int.IsKnown() && IsIntegral(t) && !IsFourState(t) {
		t = intT(widthOf(t), IsSigned(t), true)
	}
	return b.conv(c, t)
}

func (b *binder) evalCond(n *BCond) (Const, bool) {
	c, ok := b.evalWide(n.Cond)
	if !ok || (c.Kind != ConstNull && c.Kind != ConstObject && !b.operand(n.src, c)) {
		return Const{}, false
	}
	switch svint.Truth(truth(c)) {
	case svint.Bit1:
		return b.evalText(n.Then)
	case svint.Bit0:
		return b.evalText(n.Else)
	}
	if IsReal(n.typ) {
		// Compare at the result precision, since conversion to real or shortreal
		// can make the arms equal. Unequal arms give 0.0 (LRM 11.4.11, Table 7-1).
		t, ok1 := b.evalText(n.Then)
		f, ok2 := b.evalText(n.Else)
		if !ok1 || !ok2 {
			return Const{}, false
		}
		t, f = b.conv(t, n.typ), b.conv(f, n.typ)
		if t.Kind != ConstReal || f.Kind != ConstReal {
			return Const{}, false
		}
		if t.Real == f.Real {
			return t, true
		}
		return realConst(0), true
	}
	t, ok1 := b.evalWide(n.Then)
	f, ok2 := b.evalWide(n.Else)
	if !ok1 || !ok2 || t.Kind != ConstInt || f.Kind != ConstInt {
		return Const{}, false
	}
	if overWide(n.typ) {
		tv, fv, ok := b.alike(n.src, t, f, n.typ)
		return Const{Kind: ConstInt, Int: withSign(svint.Cond(svint.FromBit(svint.BitX), tv, fv), IsSigned(n.typ)), wide: int32(widthOf(n.typ) / 8)}, ok
	}
	// A surrounding unsigned operand can make both signed branches
	// zero-extend. Convert before merging, while each branch still has
	// its own high bit (LRM 11.4.11, 11.8.2).
	t, f = b.convMerged(t, n.typ), b.convMerged(f, n.typ)
	return intConst(svint.Cond(svint.FromBit(svint.BitX), t.Int, f.Int)), true
}

func (b *binder) evalConcat(n *BConcat) (Const, bool) {
	if isString := Resolve(n.typ) == String; isString || overWide(n.typ) || tooManyBits(n) {
		s, ok := b.concatText(n.src, n.Elems, isString)
		if !ok {
			return Const{}, false
		}
		return textConst(s, n.typ), true
	}
	v, ok := b.concatBits(n.src, n.Elems)
	return intConst(v), ok
}

// concatBits joins the operands of a concatenation or replication that is a
// vector (see concatText for the others).
func (b *binder) concatBits(at ast.Expr, elems []BoundExpr) (svint.Value, bool) {
	parts := make([]svint.Value, 0, len(elems))
	for _, el := range elems {
		if ignored(el) {
			continue
		}
		c, ok := b.eval(el)
		if !ok {
			b.alsoEval(rest(elems, el)...)
			return svint.Value{}, false
		}
		if c.Kind == ConstReal {
			_, ok := b.notConst("11.4.12", at, "a real cannot be concatenated")
			return svint.Value{}, ok
		}
		parts = append(parts, c.Int)
	}
	if len(parts) == 0 {
		for _, el := range elems {
			if !joinedOf(el).stringy() {
				_, ok := b.zeroAlone(el)
				return svint.Value{}, ok
			}
		}
		_, ok := b.notConst("11.4.12.1", at, "a concatenation needs an operand with bits")
		return svint.Value{}, ok
	}
	v := svint.Concat(parts...)
	if !v.Valid() {
		_, ok := b.notConst("11.4.12", at, "concatenation is too wide")
		return svint.Value{}, ok
	}
	return v, true
}

// evalStream evaluates a streaming concatenation of constants: "<<" takes
// slices of Slice bits from the right of the joined operands and writes them
// in that order, each keeping its own bit order; ">>" keeps the order (LRM
// 11.4.14.1, 11.4.14.2).
func (b *binder) evalStream(n *BStream) (Const, bool) {
	parts := make([]svint.Value, 0, len(n.Elems))
	for _, el := range n.Elems {
		c, ok := b.eval(el)
		if !ok {
			b.alsoEval(rest(n.Elems, el)...)
			return Const{}, false
		}
		if c.Kind != ConstInt {
			return b.notConst("11.4.14", n.src, "only integral operands can be streamed in a constant expression")
		}
		parts = append(parts, c.Int)
	}
	if len(parts) == 0 {
		return b.notConst("11.4.14", n.src, "a streaming concatenation needs an operand")
	}
	all := svint.Concat(parts...)
	if !all.Valid() {
		return b.notConst("11.4.14", n.src, "streaming concatenation is too wide")
	}
	if !n.Left {
		return intConst(all.AsUnsigned()), true
	}
	var out []svint.Value
	w := all.Width()
	for lo := 0; lo < w; lo += n.Slice {
		hi := lo + n.Slice - 1
		if hi >= w {
			hi = w - 1
		}
		out = append(out, svint.Slice(all, hi, lo))
	}
	return intConst(svint.Concat(out...).AsUnsigned()), true
}

func (b *binder) evalArrayConcat(n *BArrayConcat) (Const, bool) {
	var elem Type
	var size, bound = -1, -1
	switch t := Resolve(n.typ).(type) {
	case *UnpackedArray:
		elem, size = t.Elem, t.Range.Size()
	case *DynamicArray:
		elem = t.Elem
	case *Queue:
		elem, bound = t.Elem, t.Bound
	default:
		return b.notConst("10.10", n.src, "expression is not constant")
	}
	env := b.environment()
	out := Const{Kind: ConstArray, Elems: []Const{}}
	defer b.fill(&out.Elems)()
	for i, el := range n.Elems {
		c, ok := b.evalText(el)
		if !ok {
			b.alsoEval(n.Elems[i+1:]...)
			return Const{}, false
		}
		if env.cur != nil {
			env.cur.disown(c) // the result may share what it holds
		}
		items := []Const{c}
		if n.Spread[i] {
			if c.Kind != ConstArray {
				return b.notConst("10.10", el.Source(), "expected an array value")
			}
			if len(out.Elems)+c.Len() > maxConstDense {
				return b.denseLimitAt(n.src, n.typ)
			}
			items = c.dense()
		}
		if len(out.Elems)+len(items) > maxConstDense {
			return b.denseLimitAt(n.src, n.typ)
		}
		for _, it := range items {
			if isUnpackedAggregate(elem) {
				it = b.convAggregate(it, elem, 0)
			} else {
				it = b.conv(it, elem)
			}
			out.Elems = append(out.Elems, it)
		}
		env.steps += len(items) / 16
	}
	if size >= 0 && len(out.Elems) != size {
		return b.notConst("10.10", n.src, "the concatenation has %d elements for %d", len(out.Elems), size)
	}
	if bound >= 0 && len(out.Elems) > bound+1 {
		out.Elems = out.Elems[:bound+1] // a bounded queue drops the rest
	}
	return out, true
}

// zeroAlone refuses the value of a replication of zero that is a vector alone
// (see lonelyZero).
func (b *binder) zeroAlone(el BoundExpr) (Const, bool) {
	if !b.refusedOperand() && !b.environment().limit {
		b.lonelyZero(el, true)
	}
	return Const{}, false
}

func (b *binder) evalReplicate(n *BReplicate) (Const, bool) {
	cnt, ok := b.eval(n.Count)
	if !ok {
		b.alsoEval(n.Elems...)
		return Const{}, false
	}
	k, ok := cnt.Int64()
	isString := Resolve(n.typ) == String
	if ok && k == 0 && n.stringy() && !n.bad {
		// The empty string (LRM Table 6-9). The operands are evaluated all
		// the same (LRM 11.4.12.1).
		for i, el := range n.Elems {
			if ignored(el) {
				continue
			}
			if _, ok := b.evalText(el); !ok {
				b.alsoEval(n.Elems[i+1:]...)
				return Const{}, false
			}
		}
		return strConst(""), true
	}
	if ok && k == 0 {
		return b.zeroAlone(n)
	}
	if !ok || k < 1 {
		if n.stringy() {
			return b.notConst("11.4.12.1", n.src, "replication count must be a constant that is not negative")
		}
		return b.notConst("11.4.12.1", n.src, "replication count must be a positive constant")
	}
	if isString || overWide(n.typ) || n.over {
		s, ok := b.concatText(n.src, n.Elems, isString)
		if !ok {
			return Const{}, false
		}
		total := 0
		if len(s) > 0 {
			total = len(s) * int(min(k, int64(maxConstText/len(s)+1))) // one more than fits
		}
		if b.textTooLong(n.src, total) {
			return Const{}, false
		}
		if total > len(s) {
			b.madeText(total)
			s = strings.Repeat(s, total/len(s))
		}
		return textConst(s, n.typ), true
	}
	one, ok := b.concatBits(n.src, n.Elems)
	if !ok {
		return Const{}, false
	}
	v := svint.Replicate(int(k), one)
	if !v.Valid() {
		if b.tooLong(svint.MaxWidth) {
			return Const{}, false
		}
		return b.notConst("11.4.12.1", n.src, "replication is too wide")
	}
	return intConst(v), true
}

func isUnpackedAggregate(t Type) bool {
	switch t := Resolve(t).(type) {
	case *Struct:
		return !t.Packed
	case *Union:
		return !t.Packed && !t.Tagged
	case *UnpackedArray, *DynamicArray, *Queue, *AssocArray:
		return true
	}
	return false
}

// convAggregate converts an unpacked struct or array value to t member by
// member or element by element, so each takes its own width and signedness
// (LRM 7.6). A single integral value, such as '0, fills every member and
// element, each array's elements sharing one converted value (see
// Const.Elems). A value whose shape does not match t, or a type nested more
// than maxDepth deep, is returned unchanged.
func (b *binder) convAggregate(c Const, t Type, depth int) Const {
	if depth > maxDepth {
		return c
	}
	var key convKey
	switch {
	case c.Kind == ConstInt:
		key = convKey{nil, nil, t} // a fill: the same value all the way down
	case (c.Kind == ConstArray || c.Kind == ConstAssoc) && len(c.Elems) > 0:
		key = convKey{&c.Elems[0], c.runs, t}
	default:
		return b.convValue(c, t, depth)
	}
	if depth == 0 {
		saved := b.converted
		b.converted = map[convKey]Const{}
		defer func() { b.converted = saved }()
	} else if b.converted == nil {
		return b.convValue(c, t, depth) // not inside a top-level conversion
	}
	if v, ok := b.converted[key]; ok {
		return v
	}
	v := b.convValue(c, t, depth)
	b.converted[key] = v
	return v
}

// convValue is convAggregate without the fill cache.
func (b *binder) convValue(c Const, t Type, depth int) Const {
	if aa, ok := Resolve(t).(*AssocArray); ok {
		if c.Kind != ConstAssoc {
			return c
		}
		return b.convAssoc(c, aa, depth)
	}
	sub := func(e Const, et Type) Const {
		if e.Kind == ConstArray || isUnpackedAggregate(et) {
			return b.convAggregate(e, et, depth+1)
		}
		return b.conv(e, et)
	}
	var elemT func(i int) Type
	n := 0
	switch rt := Resolve(t).(type) {
	case *Struct:
		if rt.Packed {
			return c
		}
		n, elemT = len(rt.Members), func(i int) Type { return rt.Members[i].Type }
	case *Union:
		if rt.Packed || rt.Tagged {
			return c
		}
		n, elemT = len(rt.Members), func(i int) Type { return rt.Members[i].Type }
	case *UnpackedArray:
		n, elemT = rt.Range.Size(), func(int) Type { return rt.Elem }
	case *DynamicArray, *Queue:
		// The value decides the length (LRM 7.6); a bounded queue keeps
		// only the elements up to its bound (LRM 7.10).
		if c.Kind != ConstArray {
			return c
		}
		n = c.Len()
		el := Type(nil)
		if q, ok := rt.(*Queue); ok {
			el = q.Elem
			if q.Bound >= 0 && n > q.Bound+1 {
				n = q.Bound + 1
				if c.runs != nil {
					c = c.prefix(n)
				} else {
					c = Const{Kind: ConstArray, Elems: c.Elems[:n:n]}
				}
			}
		} else {
			el = rt.(*DynamicArray).Elem
		}
		elemT = func(int) Type { return el }
	default:
		return c
	}
	switch c.Kind {
	case ConstArray:
		if c.Len() != n {
			return c
		}
		// Converting a large value is real work: it counts against the step
		// budget, so a loop that copies one cannot run free. A compact one
		// counts its items and runs, the work converting it does, not its
		// elements: a 2^24-element table passed to a function is no more
		// work than its few items.
		_, isStruct := Resolve(t).(*Struct)
		_, isUnion := Resolve(t).(*Union)
		if c.runs != nil && !isStruct && !isUnion {
			// Every element of an array has one type, so each item converts
			// once for all its copies, and the runs stay as they are.
			b.environment().steps += (len(c.Elems) + len(c.runs.runs)) / 16
			return c.mapItems(func(e Const) Const { return sub(e, elemT(0)) })
		}
		b.environment().steps += n / 16
		out := Const{Kind: ConstArray, Elems: make([]Const, n)}
		for i := range n {
			out.Elems[i] = sub(c.Elem(i), elemT(i))
		}
		return out
	case ConstInt:
		if n < 1 || constTooLarge(t) {
			return c
		}
		if _, isArr := Resolve(t).(*UnpackedArray); isArr {
			return fillConst(sub(c, elemT(0)), n)
		}
		out := Const{Kind: ConstArray, Elems: make([]Const, n)}
		for i := range out.Elems {
			out.Elems[i] = sub(c, elemT(i))
		}
		return out
	}
	return c
}

// packedLayout gives the declared range of a packed type and the width of one
// element of its outermost dimension.
func packedLayout(t Type) (Range, int, bool) {
	switch t := Resolve(t).(type) {
	case *Integral:
		if t.HasRange {
			return t.Range, 1, true
		}
		if w := t.Width(); w > 1 {
			return Range{w - 1, 0}, 1, true
		}
	case *PackedArray:
		ew, _ := Bits(t.Elem)
		return t.Range, ew, true
	case *Enum:
		return packedLayout(t.Base)
	case *Struct, *Union:
		if w, ok := Bits(t); ok && IsIntegral(t) {
			return Range{w - 1, 0}, 1, true
		}
	}
	return Range{}, 0, false
}

// bitPosition maps a source index to a bit offset from the least significant
// end, given the dimension's range and element width.
func bitPosition(r Range, ew int, idx int64) int64 {
	if r.Left >= r.Right {
		return (idx - int64(r.Right)) * int64(ew)
	}
	return (int64(r.Right) - idx) * int64(ew)
}

func (b *binder) evalIndex(n *BIndex) (Const, bool) {
	x, ok := b.eval(n.X)
	if ok && x.Kind == ConstArray {
		return b.arrayElement(n, x)
	}
	if ok && x.Kind == ConstAssoc {
		return b.assocElement(n, x)
	}
	if !ok {
		b.alsoEval(n.Index)
	}
	if !ok || x.Kind != ConstInt {
		return b.notConst("11.5.1", n.src, "only a constant vector can be indexed in a constant expression")
	}
	i, ok := b.eval(n.Index)
	if !ok {
		return Const{}, false
	}
	idx, ok := i.Int64()
	if !ok {
		return intConst(svint.X(max(widthOf(n.typ), 1), false)), true
	}
	r, ew, ok := packedLayout(n.X.Type())
	if !ok {
		return b.notConst("11.5.1", n.src, "cannot index this type in a constant expression")
	}
	lo := bitPosition(r, ew, idx)
	if lo < 0 || lo >= int64(x.Int.Width()) {
		return intConst(svint.X(ew, false)), true
	}
	return intConst(svint.Slice(x.Int, int(lo)+ew-1, int(lo))), true
}

func (b *binder) evalPartSelect(n *BPartSelect) (Const, bool) {
	x, ok := b.eval(n.X)
	if ok && x.Kind == ConstArray {
		return b.evalSlice(n, x)
	}
	if !ok {
		b.alsoEval(n.Left, n.Right)
	}
	if !ok || x.Kind != ConstInt {
		return b.notConst("11.5.1", n.src, "only a constant vector or unpacked array can be selected in a constant expression")
	}
	l, ok1 := b.evalInt(n.Left)
	rr, ok2 := b.evalInt(n.Right)
	r, ew, ok3 := packedLayout(n.X.Type())
	if !ok1 || !ok2 {
		return Const{}, false
	}
	if !ok3 {
		return b.notConst("11.5.1", n.src, "cannot select bits of a %s", n.X.Type())
	}
	var first, last int64 // source indices of the two ends
	switch n.Kind {
	case ast.RangeColon:
		first, last = l, rr
	case ast.RangePlus:
		first, last = l, l+rr-1
		if r.Left >= r.Right {
			first, last = l+rr-1, l
		}
	default:
		first, last = l, l-rr+1
		if r.Left < r.Right {
			first, last = l-rr+1, l
		}
	}
	p1, p2 := bitPosition(r, ew, first), bitPosition(r, ew, last)
	hi, lo := max(p1, p2)+int64(ew)-1, min(p1, p2)
	if hi-lo+1 != int64(widthOf(n.typ)) {
		return intConst(svint.X(max(widthOf(n.typ), 1), false)), true
	}
	return intConst(svint.Slice(x.Int, int(hi), int(lo))), true
}

// evalSlice selects contiguous elements of a fixed-size unpacked array (LRM
// 7.4.6). The elements are copied, as the source may later be written in place.
// An index outside the array reads the element type's default (Table 7-1).
func (b *binder) evalSlice(n *BPartSelect, arr Const) (Const, bool) {
	t, ok := Resolve(n.X.Type()).(*UnpackedArray)
	if !ok {
		return b.notConst("7.4.6", n.src, "cannot slice a %s in a constant expression", n.X.Type())
	}
	l, ok1 := b.evalInt(n.Left)
	r, ok2 := b.evalInt(n.Right)
	if !ok1 || !ok2 {
		return Const{}, false
	}
	down := t.Range.Left >= t.Range.Right
	var lo, hi int64 // the lowest and highest index selected
	switch n.Kind {
	case ast.RangeColon:
		lo, hi = min(l, r), max(l, r)
		if l != r && t.Range.Left != t.Range.Right && (l > r) != down {
			return b.notConst("7.4.6", n.src, "the slice [%d:%d] runs the other way from the array's range", l, r)
		}
	case ast.RangePlus:
		lo, hi = l, l+r-1
	default:
		lo, hi = l-r+1, l
	}
	count := hi - lo + 1
	if count < 1 {
		return b.notConst("7.4.6", n.src, "the slice does not select a valid number of elements")
	}
	if count > maxConstDense {
		return b.denseLimitAt(n.src, n.typ)
	}
	out := Const{Kind: ConstArray, Elems: make([]Const, count)}
	for i := range out.Elems {
		idx := lo + int64(i)
		if down {
			idx = hi - int64(i)
		}
		if p, in := elemPos(t.Range, idx); in && p < arr.Len() {
			out.Elems[i] = arr.Elem(p)
			continue
		}
		d, ok := defaultValue(t.Elem)
		if !ok {
			return b.notConst("7.4.6", n.src, "index %d is outside the array", idx)
		}
		out.Elems[i] = d
	}
	b.environment().steps += int(count) / 16
	return out, true
}

func (b *binder) evalInt(be BoundExpr) (int64, bool) {
	c, ok := b.eval(be)
	if !ok {
		return 0, false
	}
	v, ok := c.Int64()
	if !ok {
		b.notConst("11.2.1", be.Source(), "expected a constant integer")
	}
	return v, ok
}

func (b *binder) evalInside(n *BInside) (Const, bool) {
	// After a refused operand, the items not yet evaluated still are, for
	// what they report (see alsoEval).
	alsoFrom := func(i int) {
		for _, r := range n.Ranges[i:] {
			if rg, ok := r.(*BRange); ok {
				b.alsoEval(rg.Lo, rg.Hi)
			} else {
				b.alsoEval(r)
			}
		}
	}
	x, ok := b.evalLeft(n.X, n.left, n.several)
	if !ok {
		alsoFrom(0)
	}
	if !ok || x.spine == nil && x.val.Kind != ConstInt {
		return Const{}, false
	}
	result := svint.FromBit(svint.Bit0)
	for i, r := range n.Ranges {
		in, ok := b.evalMembership(n.src, &x, r, n.types[i])
		if !ok {
			alsoFrom(i + 1)
		}
		if !ok || !in.Valid() {
			return Const{}, false
		}
		result = svint.LogicalOr(result, in)
	}
	return intConst(result), true
}

// arrayElement selects an element of a constant unpacked array, dynamic
// array or queue. The first element of a fixed-size array belongs to the left
// bound of its dimension; a dynamic array or queue counts from 0, and "$" in
// the index of a queue is its last index (LRM 7.4, 7.5, 7.10.1). An index
// outside the array reads the element type's default (LRM 7.4.6).
func (b *binder) arrayElement(n *BIndex, arr Const) (Const, bool) {
	var elem Type
	var rng *Range
	switch t := Resolve(n.X.Type()).(type) {
	case *UnpackedArray:
		elem, rng = t.Elem, &t.Range
	case *DynamicArray:
		elem = t.Elem
	case *Queue:
		elem = t.Elem
		last := int64(arr.Len()) - 1
		saved := b.dollar
		b.dollar = &last
		defer func() { b.dollar = saved }()
	default:
		return b.notConst("7.4.6", n.src, "cannot index this value in a constant expression")
	}
	i, ok := b.eval(n.Index)
	if !ok {
		return Const{}, false
	}
	idx, ok := i.Int64()
	if !ok {
		return b.notConst("7.4.6", n.src, "the index is not a known integer")
	}
	pos, in := idx, idx >= 0 && idx < int64(arr.Len())
	if rng != nil {
		p, inRange := elemPos(*rng, idx)
		pos, in = int64(p), inRange && p < arr.Len()
	}
	if !in {
		d, _ := defaultValue(elem)
		if d.Kind == ConstInt || d.Kind == ConstReal || d.Kind == ConstString {
			if d.Kind == ConstInt {
				d = intConst(svint.X(max(d.Int.Width(), 1), false)) // out of range reads x (LRM 7.4.6)
			}
			return d, true
		}
		return b.notConst("7.4.6", n.src, "index %d is outside the array", idx)
	}
	return arr.Elem(int(pos)), true
}

// interfaceBehind returns the way to the interface or generate block that n
// reads a parameter from, as "p.W", "pa[i].W", "p.i.W" or "p.g.W" do (LRM
// 25.3), or nil if n is not such a read.
func interfaceBehind(n *BMember) []interfaceHop {
	if n.Sym == nil || n.Sym.Kind != SymParameter {
		return nil
	}
	if _, ok := Resolve(n.X.Type()).(*VirtualInterface); !ok && !isBlockStep(n.X) {
		return nil
	}
	return interfaceChain(n.X)
}

func (b *binder) evalMember(n *BMember) (Const, bool) {
	if n.Sym != nil && isProperty(n.Sym) && isStaticProperty(n.Sym) {
		return b.staticValue(n.src, n.Sym)
	}
	if chain := interfaceBehind(n); chain != nil {
		var c Const
		var ok bool
		b.inInterfaces(chain, func() { c, ok = b.paramValue(n.Sym) })
		return c, ok
	}
	x, ok := b.eval(n.X)
	if !ok {
		return Const{}, false
	}
	if x.Kind == ConstObject || x.Kind == ConstNull {
		return b.fieldValue(n, x)
	}
	if x.Kind == ConstInt {
		// A member of a packed struct or union is a slice of its bits.
		if lo, w, mt, found, ok := packedMember(n.X.Type(), n.Field); ok && found && w > 0 && lo+w <= int64(x.Int.Width()) {
			return b.conv(intConst(svint.Slice(x.Int, int(lo+w-1), int(lo))), mt), true
		}
	}
	if x.Kind != ConstArray {
		return b.notConst("7.2", n.src, "only a constant struct has members in a constant expression")
	}
	var members []Member
	switch t := Resolve(n.X.Type()).(type) {
	case *Struct:
		members = t.Members
	case *Union:
		if t.Tagged {
			return b.taggedMember(n, t, x)
		}
		members = t.Members
	}
	for i, m := range members {
		if ident.Same(m.Name, n.Field) && i < x.Len() {
			return x.Elem(i), true
		}
	}
	return b.notConst("7.2", n.src, "no member %q in this constant", n.Field)
}

// evalPattern evaluates a bound assignment pattern to an aggregate constant.
func (b *binder) evalPattern(n *BAssignPattern) (Const, bool) {
	if aa, ok := Resolve(n.typ).(*AssocArray); ok {
		return b.evalAssocPattern(n, aa)
	}
	if !isPackedType(n.typ) && constTooLarge(n.typ) {
		return b.constLimitAt(n.src, n.typ)
	}
	if n.Runs != nil && !isPackedType(n.typ) {
		return b.evalPatternRuns(n)
	}
	out := Const{Kind: ConstArray, Elems: make([]Const, 0, n.Len())}
	defer b.fill(&out.Elems)()
	// Items that bindPattern shared ("default:", a replication) are the same
	// bound value for elements of the same type. If evaluating it has no
	// effect, each gives the same constant, so it is evaluated once and the
	// value shared (constants are never changed in place, see Const.Elems).
	// An item with an effect (a call, an assignment, "++", "new") is
	// evaluated for every element, as before.
	var last BoundExpr
	var lastType Type
	var lastValue Const
	pure := false // whether last has no effects, once asked
	asked := false
	failed := false
	for it, et := range n.Elements() {
		if failed {
			// Each item once: '{default: v} repeats one per element.
			if it != last {
				b.alsoEval(it)
				last = it
			}
			continue
		}
		if last != nil && it == last && et == lastType {
			if !asked {
				pure, asked = withoutEffects(it), true
			}
			if pure {
				out.Elems = append(out.Elems, lastValue)
				continue
			}
		}
		c, ok := b.evalText(it)
		if !ok {
			failed, last = true, it
			continue
		}
		v := b.conv(c, et)
		out.Elems = append(out.Elems, v)
		if it != last {
			asked = false
		}
		last, lastType, lastValue = it, et, v
	}
	if failed {
		return Const{}, false
	}
	if isPackedType(n.typ) {
		// A pattern of a packed struct or array is one vector, its first
		// item the most significant (LRM 10.9).
		parts := make([]svint.Value, len(out.Elems))
		for i, e := range out.Elems {
			if e.Kind != ConstInt {
				return out, true
			}
			parts[i] = e.Int
		}
		if v := svint.Concat(parts...); v.Valid() {
			return b.conv(intConst(v), n.typ), true
		}
	}
	return out, true
}

// evalPatternRuns evaluates an unpacked array pattern whose items repeat (see
// BAssignPattern.Runs) to a compact constant with the same runs (see
// Const.Elems): an item given to many elements is evaluated once and its
// value shared, as evalPattern shares it, so "'{default: v}" costs one value
// whatever the size of the array (LRM 10.9.1). A run holding an item with an
// effect is evaluated for each element, in order, as evalPattern does.
func (b *binder) evalPatternRuns(n *BAssignPattern) (Const, bool) {
	var elems []Const
	defer b.fill(&elems)()
	var runs []PatternRun
	start := 0
	failed := false
	for _, r := range n.Runs {
		items := n.Items[start : start+r.Len]
		types := n.ElemTypes[start : start+r.Len]
		start += r.Len
		if failed {
			b.alsoEval(items...)
			continue
		}
		passes, times := 1, r.Times
		if r.Times > 1 && slices.ContainsFunc(items, func(it BoundExpr) bool { return !withoutEffects(it) }) {
			if len(elems)+r.Len*r.Times > maxConstDense {
				return b.denseLimitAt(n.src, n.typ)
			}
			passes, times = r.Times, 1
		}
		for pass := range passes {
			for i, it := range items {
				c, ok := b.evalText(it)
				if !ok {
					// The rest are evaluated for what they report, each once
					// (see alsoEval), as are the later runs below.
					b.alsoEval(items[i+1:]...)
					if pass < passes-1 {
						b.alsoEval(items[:i+1]...)
					}
					failed = true
					break
				}
				elems = append(elems, b.conv(c, types[i]))
			}
			if failed {
				break
			}
			// The passes over items with effects make one literal, not a
			// run each for compactConst to join.
			if last := len(runs) - 1; times == 1 && last >= 0 && runs[last].Times == 1 {
				runs[last].Len += r.Len
			} else {
				runs = append(runs, PatternRun{Len: r.Len, Times: times})
			}
		}
	}
	if failed {
		return Const{}, false
	}
	return compactConst(elems, runs), true
}

// withoutEffects reports whether evaluating e can change nothing, so that
// evaluating it twice gives the same value: it holds no call, assignment,
// increment or decrement, "new" or tagged union expression (whose operand
// WalkBound does not visit).
func withoutEffects(e BoundExpr) bool {
	pure := true
	WalkBound(e, func(x BoundExpr) bool {
		switch x.(type) {
		case *BCall, *BAssign, *BIncDec, *BNew, *BTagged:
			pure = false
		}
		return pure
	})
	return pure
}

// isPackedType reports whether t is a packed struct, union, array or vector:
// one integral value made of its parts.
func isPackedType(t Type) bool {
	switch r := Resolve(t).(type) {
	case *Struct, *Union, *PackedArray:
		return IsIntegral(t)
	case *Integral:
		return r.HasRange
	}
	return false
}

// comparisonType supplies the instance's type for a type reference (LRM
// 6.23). An unresolved type parameter must not match even itself.
func (b *binder) comparisonType(e BoundExpr) (Type, bool) {
	ref, ok := e.(*BTypeRef)
	if !ok {
		return nil, false
	}
	t := ref.T
	if tp, ok := Resolve(t).(*TypeParam); ok && b.env != nil && tp.sym != nil {
		t, _ = b.env.typeOf(tp.sym)
	}
	return t, !unknownType(t) && !isTypeParam(Resolve(t))
}

// compareTypes evaluates "type(a) == type(b)" and its three relatives (LRM
// 6.23): 1 when the types match (LRM 6.22.1), else 0.
func (b *binder) compareTypes(n *BBinary, x, y *BTypeRef) (Const, bool) {
	xt, ok1 := b.comparisonType(x)
	yt, ok2 := b.comparisonType(y)
	if !ok1 || !ok2 {
		return b.notConst("6.23", n.src, "the type compared here is not known at compile time")
	}
	same := Matches(xt, yt)
	if n.Op == "!=" || n.Op == "!==" {
		same = !same
	}
	bit := svint.Bit0
	if same {
		bit = svint.Bit1
	}
	return intConst(svint.FromBit(bit)), true
}

// rest is the elements of list after el.
func rest(list []BoundExpr, el BoundExpr) []BoundExpr {
	for i, x := range list {
		if x == el {
			return list[i+1:]
		}
	}
	return nil
}
