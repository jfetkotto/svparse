package sema

import (
	"fmt"
	"math"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// posKey identifies an anonymous aggregate by where it is written. "struct {int
// x;} a, b;" gives each declarator its own copy of the aggregate at the same
// position, and they must resolve to one type.
type posKey struct {
	kind string
	pos  ast.Position
	// unit is the compilation unit the declaration is read in: a header
	// included by two separately compiled files declares its types once in
	// each, and they are different types (LRM 3.12.1, 6.22) at one position.
	unit *Scope
}

// typeCache is the part of the Model that remembers resolved types, so a
// typedef or class is one Type however many times it is mentioned.
type typeCache struct {
	byNode   map[ast.Node]Type
	byPos    map[posKey]Type
	classes  map[*Class]*Scope
	symTypes map[*Symbol]Type
	busy     map[any]bool
	// params holds parameter defaults bound with these types.
	params map[*Symbol]*paramInfo
	// boundExprs caches what the constant function interpreter binds, so
	// loops bind their bodies once. It is kept with the types it was bound
	// with, and not on the model: an instance's parameters can give a name in
	// a function's body another type ("bit [N-1:0] p"). Made when first
	// needed, as most instances call no function.
	boundExprs map[boundKey]BoundExpr
	// boundCases is the same for its case statements, whose expressions are
	// bound together.
	boundCases map[*ast.Case]*boundCase
	// signatures holds the return and formal argument types of subroutines
	// (see signatureType).
	signatures map[signatureKey]Type
	// shared is set for the model's own cache, which goroutines share.
	shared *sharing
	// base, for the cache of a forked environment (see EnvForks), is the
	// cache of the environment it was forked from, which nothing writes
	// any more: what is found there is read, and what is not is worked out
	// and kept here.
	base *typeCache
}

func newTypeCache() *typeCache {
	return &typeCache{
		byNode:   map[ast.Node]Type{},
		byPos:    map[posKey]Type{},
		classes:  map[*Class]*Scope{},
		symTypes: map[*Symbol]Type{},
		busy:     map[any]bool{},
		params:   map[*Symbol]*paramInfo{},
	}
}

// newSharedCache is the model's cache, made with the model.
func newSharedCache() *typeCache {
	tc := newTypeCache()
	tc.shared = &sharing{staged: &typeCache{busy: map[any]bool{}}}
	return tc
}

func (m *Model) cache() *typeCache { return m.tc }

// cache is the type cache this call resolves into: the model's shared one, or a
// private one when types are being resolved for a particular instance.
func (b *binder) cache() *typeCache {
	if b.tc != nil {
		return b.tc
	}
	return b.m.cache()
}

// binder carries the state of one resolve or bind call: the scope names are
// looked up in and the diagnostics found.
type binder struct {
	m     *Model
	scope *Scope
	set   diag.Set
	env   *Env
	// caseLocal is the constant function while binding type case operands.
	// Nested type() operands must see the same restriction (LRM 13.4.3).
	caseLocal *Scope
	// methodDefault is set only when checking a method localparam for
	// constancy. A name its specialization cannot bind may be inherited
	// through a type parameter (LRM 8.25). See CheckDeclaration.
	methodDefault bool
	// noStaticReads follows class arguments and extern static methods into calls,
	// where static properties are nonlocal variables (LRM 13.4.3).
	noStaticReads bool
	// nonlocalRead marks a forbidden read so specializeArgs can report it
	// without forwarding other failures to evaluate a default.
	nonlocalRead ast.Expr
	// operands holds the replications met as an operand in braces, which judge a
	// multiplier of zero (see join).
	operands map[*ast.Replicate]bool
	tc       *typeCache // private cache for per-instance resolution, or nil
	// dollar, when set, is the value of "$" in an index of a queue: its
	// last index (LRM 7.10.1).
	dollar *int64
	// effect, when set, runs a method call that changes a variable of the
	// running constant function (pop_front, next and the like) where it
	// appears inside an expression; see interp.evalIn.
	effect func(*ast.Call) (Const, bool)
	// converted holds, during one top-level convAggregate, each part already
	// converted, so a value whose parts are shared (a fill such as '0, which
	// shares one element across an array, or a type that contains itself in
	// erroneous code) is converted once per part, not once per path to it.
	converted map[convKey]Const
	// building is set while this binder computes entries of the model's cache
	// (see claim), and quiet keeps it from noting upward references.
	building, quiet bool
	// astray is set where scope is in a design element that env is no instance
	// of (see typeAsDeclared).
	astray bool
	depth  int32 // how deep what is bound is nested, or resolved
	// refusing holds a frame per expression being evaluated, marked when
	// an operand of it is refused (see eval).
	refusing []bool
	// hierarchical, if set, is told that a name leading into another
	// instance was bound (see Instance.UsedHierarchy).
	hierarchical *bool
	// patScale, while a nested assignment pattern is bound, is how many
	// elements of the outermost pattern it stands for: the product of the
	// elements sharing each item around it (see bindNested). 0 outside one.
	// patTotal counts the items of the outermost pattern so far, and patOver
	// is set once they passed the limit (see patternItems).
	patScale, patTotal int64
	patOver            bool
	// optional counts the operands around what is bound that an evaluation may
	// leave out (see bindOptional).
	optional int32
	// asked is the chain of the question b is answering while it works out
	// which specialization a name is of, with no environment that has one
	// (see ask).
	asked *specChain
	// outer is the chain that b was on when what it works on now left it: for
	// an environment that has none, such as that of another instance, or for
	// an entry of the model's cache (see around).
	outer *specChain
	// upCalls, set by the name check only, collects the calls of tasks and
	// functions that are not visible where they are written (see
	// upwardCall).
	upCalls *[]pendingUpward
}

type convKey struct {
	elems *Const // the first element of the value's Elems; nil for a fill
	runs  *constRuns
	t     Type
}

func (m *Model) newBinder(s *Scope) *binder { return &binder{m: m, scope: s} }

func (b *binder) errorf(code, clause string, at ast.Position, format string, args ...any) {
	b.set.Add(diag.Diagnostic{Code: code, Clause: clause, Severity: diag.Error, Range: at, Message: fmt.Sprintf(format, args...), Form: format})
}

func (b *binder) diags() []diag.Diagnostic { return b.set.Sorted() }

// withScope runs f with name lookup switched to s.
func (b *binder) withScope(s *Scope, f func()) {
	saved := b.scope
	b.scope = s
	defer func() { b.scope = saved }()
	f()
}

// ResolveType turns a type as written in source into a Type, looking names up
// from scope s. The second result lists the problems: undeclared type names
// and packed dimensions that are not constant.
func (m *Model) ResolveType(s *Scope, t *ast.Type) (Type, []diag.Diagnostic) {
	b := m.newBinder(s)
	r := b.resolveType(t)
	return r, b.diags()
}

// TypeOf returns the declared type of a value symbol: a variable, net, port,
// argument, parameter, enum constant, genvar or loop variable. It is Invalid
// for symbols that are not values.
func (m *Model) TypeOf(sym *Symbol) (Type, []diag.Diagnostic) {
	b := m.newBinder(sym.Scope)
	r := b.typeOfSymbol(sym)
	return r, b.diags()
}

// TypeOfIn is TypeOf for one instance: array bounds and anything else that
// depends on a parameter use the values in env (overrides and defparams)
// instead of the defaults. What it resolves is cached on env, so calls
// with the same Env reuse it.
func (m *Model) TypeOfIn(sym *Symbol, env *Env) (Type, []diag.Diagnostic) {
	return m.NewInstance(env).TypeOf(sym)
}

// BindIn is Bind for one instance: parameters take their values from env, and
// the types are resolved once per Env. A caller binding many expressions of one
// instance can hold an Instance instead (see NewInstance), which saves
// making one for each call.
func (m *Model) BindIn(s *Scope, e ast.Expr, env *Env) (BoundExpr, []diag.Diagnostic) {
	return m.NewInstance(env).Bind(s, e)
}

func intT(width int, signed, four bool) Type {
	base := BaseBit
	if four {
		base = BaseLogic
	}
	if width <= 1 {
		return &Integral{Base: base, Signed: signed}
	}
	if width > maxWidth {
		// Of text, which has no greatest length (see wideConst).
		return &Integral{Base: base, Signed: signed, HasRange: true, Range: Range{width - 1, 0}}
	}
	return Vector(base, signed, Range{width - 1, 0})
}

var (
	typeInt     Type = NewIntegral(BaseInt)
	typeInteger Type = NewIntegral(BaseInteger)
	typeLogic   Type = NewIntegral(BaseLogic)
	typeBit     Type = NewIntegral(BaseBit)
	typeReal    Type = &Real{KindReal}
	typeRealt   Type = &Real{KindRealtime}
	typeShortr  Type = &Real{KindShortreal}
	typeTime    Type = NewIntegral(BaseTime)
)

// resolveType implements ResolveType.
func (b *binder) resolveType(t *ast.Type) Type {
	if t == nil {
		return Invalid
	}
	base := b.resolveBase(t, t)
	if IsInvalid(base) || len(t.PackedDims) == 0 {
		return base
	}
	return b.applyPackedDims(base, t)
}

// resolveBase is resolveType without the packed dimensions of t. The node name
// writes its name: t itself, or the expression t was made from.
func (b *binder) resolveBase(t *ast.Type, name ast.Node) Type {
	if t.InterfacePort != "" {
		return b.interfacePortType(t)
	}
	if t.Plain && t.PackageQualifier == "" {
		// A keyword of a newer version used as a name (LRM 22.14).
		return b.resolveNamed(t, name)
	}
	switch t.Name {
	case "":
		// An implicit type, "[7:0] x" or "signed x": logic.
		return b.integral(BaseLogic, t)
	case "bit", "logic", "reg", "byte", "shortint", "int", "longint", "integer", "time":
		base, _ := ParseBase(t.Name)
		return b.integral(base, t)
	case "wire", "uwire", "tri", "triand", "trior", "tri0", "tri1", "wand", "wor", "trireg", "supply0", "supply1", "interconnect":
		return b.integral(BaseLogic, t)
	case "interface":
		return &VirtualInterface{Modport: t.Modport} // a generic interface port: any interface
	case "genvar":
		return typeInt
	case "real":
		return typeReal
	case "shortreal":
		return typeShortr
	case "realtime":
		return typeRealt
	case "string":
		return String
	case "chandle":
		return Chandle
	case "event":
		return Event
	case "void":
		return Void
	case "type":
		if t.TypeRef != nil {
			if be := b.bindSelf(t.TypeRef.X); be != nil {
				return be.Type()
			}
		}
		return Invalid
	case "struct", "union", "enum":
		return b.resolveInline(t)
	}
	if t.Virtual {
		// "virtual [interface] name" names an interface (LRM 25.9).
		if def, ok := b.m.comp.Lookup(t.Name); (!ok || def.Kind != DefInterface) && !inParameterizedClass(b.scope) {
			b.errorf(diag.CodeUndeclared, "25.9", t.Pos(), "%q is not an interface, so \"virtual %s\" is not a type", t.Name, t.Name)
			return Invalid
		}
	}
	if t.Virtual || t.Modport != "" {
		return b.virtualInterface(t.Name, t)
	}
	return b.resolveNamed(t, name)
}

// inParameterizedClass reports whether s is inside a parameterized class,
// whose parameter defaults and body are checked once the class is specialized
// (LRM 8.25): an interface a virtual type there names is not looked for, as
// slang does not, so "class c #(type T = virtual x_if)" stands without x_if.
func inParameterizedClass(s *Scope) bool {
	for ; s != nil; s = s.Parent {
		if cl, ok := s.Node.(*ast.Class); ok && len(cl.Params) > 0 {
			return true
		}
	}
	return false
}

// integral builds a built-in integral type without its packed dimensions,
// which applyPackedDims applies for every base.
func (b *binder) integral(base Base, t *ast.Type) Type {
	signed := base.defaultSigned()
	if t.Signed {
		signed = true
	}
	if t.Unsigned {
		signed = false
	}
	return &Integral{Base: base, Signed: signed}
}

func (b *binder) applyPackedDims(base Type, t *ast.Type) Type {
	ranges := make([]Range, 0, len(t.PackedDims))
	for i := range t.PackedDims {
		r, ok := b.dimRange(&t.PackedDims[i], t.Position, maxWidth)
		if !ok {
			return Invalid
		}
		ranges = append(ranges, r)
	}
	// logic [3:0][7:0]: the last dimension is the vector, the earlier ones
	// wrap it as packed arrays, outermost first.
	cur := base
	rest := ranges
	if in, ok := base.(*Integral); ok && in.Base.vector() && !in.HasRange {
		last := ranges[len(ranges)-1]
		cur = Vector(in.Base, in.Signed, last)
		rest = ranges[:len(ranges)-1]
	}
	for i := len(rest) - 1; i >= 0; i-- {
		if rest[i].Size() > maxWidth && !rest[i].open() {
			return Invalid
		}
		cur = &PackedArray{Elem: cur, Range: rest[i]}
	}
	return cur
}

// dimRange evaluates a dimension [l:r] or [n] to a Range of at most limit
// elements: maxWidth for a packed dimension, maxElems for an unpacked one.
// A size that is not positive breaks LRM 7.4.2; one over the limit, or a bound
// that is not a 32-bit integer, is a limit of this tool, reported citing no
// clause. The bounds themselves may be any integer (LRM 7.4.2), so a narrow
// range far from 0 is kept.
func (b *binder) dimRange(d *ast.Dim, at ast.Position, limit int) (Range, bool) {
	unit := "elements"
	if limit == maxWidth {
		unit = "bits" // a packed dimension
	}
	if d.LeftExpr == nil {
		b.errorf(diag.CodeInvalidType, "7.4.2", at, "packed dimension has no bounds")
		return Range{}, false
	}
	if d.Incomplete {
		return Range{}, false // a syntax error; "[0:]" has no size to judge
	}
	l, ok := b.constInt(d.LeftExpr)
	if !ok {
		return openRange, b.undecided()
	}
	if d.RightExpr == nil {
		if l < 1 {
			b.errorf(diag.CodeInvalidType, "7.4.2", d.LeftExpr.Pos(), "array size %d is out of range", l)
			return Range{}, false
		}
		if l > int64(limit) {
			b.errorf(diag.CodeInvalidType, "", d.LeftExpr.Pos(), "array size %d is more than the %d %s svparse allows", l, limit, unit)
			return Range{}, false
		}
		return Range{0, int(l) - 1}, true // "[N]" is [0:N-1]
	}
	r, ok := b.constInt(d.RightExpr)
	if !ok {
		return openRange, b.undecided()
	}
	if l > math.MaxInt32 || l < math.MinInt32 || r > math.MaxInt32 || r < math.MinInt32 {
		b.errorf(diag.CodeInvalidType, "", d.LeftExpr.Pos(), "range [%d:%d] has a bound that is not a 32-bit integer, which svparse needs", l, r)
		return Range{}, false
	}
	if lim := int64(limit); l-r >= lim || r-l >= lim {
		b.errorf(diag.CodeInvalidType, "", d.LeftExpr.Pos(), "range [%d:%d] has more than the %d %s svparse allows", l, r, limit, unit)
		return Range{}, false
	}
	return Range{int(l), int(r)}, true
}

// undecided reports whether b works with parameters that have no value (see
// Env.open), so that a size that is not known may be any.
func (b *binder) undecided() bool { return b.env != nil && b.env.open }

// constInt evaluates e as a constant integer in the binder's scope.
func (b *binder) constInt(e ast.Expr) (int64, bool) {
	be := b.bindSelf(e)
	if be == nil || IsInvalid(be.Type()) {
		return 0, false
	}
	c, ok := b.eval(be)
	if !ok {
		return 0, false
	}
	n, ok := c.Int64()
	if !ok {
		b.errorf(diag.CodeNotConstant, "11.2.1", e.Pos(), "expected a constant integer")
		return 0, false
	}
	return n, true
}

// resolveNamed looks up a user type name: a typedef, class or type parameter.
// For name see resolveBase.
func (b *binder) resolveNamed(t *ast.Type, name ast.Node) Type {
	var res Result
	if t.PackageQualifier != "" {
		res = b.scope.LookupQualifiedAt(append(splitQual(t.PackageQualifier), t.Name), t.Position)
	} else {
		// A typedef below the reference is not yet visible (see LookupAt).
		if res = b.scope.Lookup(t.Name); mayHide(res) {
			res = b.scope.refine(t.Name, t.Position, res)
		}
		if valueBelow(res.Symbol, t.Position, name) {
			res = Result{Symbol: b.scope.valueAt(t.Name, t.Position, name)}
		}
	}
	sym := res.Symbol
	if sym == nil && t.PackageQualifier == "" {
		// An interface used as a port type, "bus ifc" or "bus.mp ifc".
		if def, ok := b.m.comp.Lookup(t.Name); ok && def.Kind == DefInterface {
			return &VirtualInterface{Interface: def.Name, Modport: t.Modport}
		}
	}
	if sym == nil && sameName(t.PackageQualifier, "process") && sameName(t.Name, "state") {
		return processState
	}
	if sym == nil && (t.PackageQualifier == "" || sameName(t.PackageQualifier, "std")) {
		if c, ok := builtinClasses[canonName(t.Name)]; ok {
			if c.Name == "mailbox" && len(t.ParamOverrides) == 1 && t.ParamOverrides[0].ValueExpr != nil {
				sub := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
				if et := sub.typeFromName(t.ParamOverrides[0].ValueExpr); !unknownType(et) && !isTypeParam(Resolve(et)) {
					spec := *c
					spec.Generic, spec.Elem = c, et
					return &spec
				}
			}
			return c // the std package's classes, by name or as std::name (LRM 9.7, 15.3, 15.4)
		}
	}
	if sym == nil && strings.Contains(t.PackageQualifier, "::") {
		// "T::a::b" under a type parameter: what T stands for is not known
		// until it is overridden.
		if first := b.scope.Lookup(splitQual(t.PackageQualifier)[0]).Symbol; first != nil && first.Kind == SymTypeParam {
			return Invalid
		}
	}
	if sym == nil {
		if len(res.Ambiguous) > 0 {
			b.errorf(diag.CodeUndeclared, "26.3", t.Pos(), "type name %q is ambiguous: imported from several packages", t.Name)
		} else {
			b.errorf(diag.CodeUndeclared, "6.18", t.Pos(), "unknown type %q", t.Name)
		}
		return Invalid
	}
	switch sym.Kind {
	case SymTypedef:
		if b.tc == nil || b.probing() != nil {
			if typ, ok := b.overriddenTypedef(t, sym); ok {
				return typ
			}
		}
		return b.reached(t, sym, func() Type { return b.typedefType(sym) })
	case SymClass:
		b.checkSpecialisation(t, sym)
		args := b
		if t.PackageQualifier != "" || b.m.heir(b.scope, sym) != nil {
			args = &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
		}
		return b.reached(t, sym, func() Type { return b.specializeWith(sym, b.classType(sym), t.ParamOverrides, t.Position, args) })
	case SymTypeParam:
		return b.reached(t, sym, func() Type { return b.typeParamType(sym) })
	case SymNettype:
		return typeLogic
	case SymInterface:
		return &VirtualInterface{Interface: sym.Name, Modport: t.Modport}
	}
	b.errorf(diag.CodeInvalidType, "6.18", t.Pos(), "%q is a %s, not a type", t.Name, sym.Kind)
	return Invalid
}

// processState is the enumeration process::state (LRM 9.7): the value the
// status method of a process returns.
var processState = func() *Enum {
	e := &Enum{Name: "process::state", Base: typeInt}
	for i, n := range []string{"FINISHED", "RUNNING", "WAITING", "SUSPENDED", "KILLED"} {
		e.Members = append(e.Members, EnumMember{Name: n, Value: svint.FromInt64(32, int64(i))})
	}
	return e
}()

// builtinClasses are the classes of the built-in std package.
var builtinClasses = map[string]*Class{
	"process":   {Name: "process"},
	"mailbox":   {Name: "mailbox"},
	"semaphore": {Name: "semaphore"},
	// IEEE 1800-2023 8.30.
	"weak_reference": {Name: "weak_reference"},
}

// builtinScope reports whether a scoped name starts in the built-in std
// package or one of its classes (process::self, std::randomize, ...), whose
// members are not modelled.
func builtinScope(path []string) bool {
	if len(path) < 2 {
		return false
	}
	_, class := builtinClasses[canonName(path[0])]
	return class || sameName(path[0], "std") || path[0] == "local" || path[0] == "super"
}

func splitQual(q string) []string {
	var out []string
	start := 0
	for i := 0; i+1 < len(q); i++ {
		if q[i] == ':' && q[i+1] == ':' {
			out = append(out, q[start:i])
			start = i + 2
			i++
		}
	}
	return append(out, q[start:])
}

// typedefType resolves a typedef once and wraps the result in an Alias.
func (b *binder) typedefType(sym *Symbol) Type {
	// A typedef of a package or of the compilation unit names nothing an
	// instance's environment gives a value: its parameters cannot be
	// overridden (LRM 26.2), and genvars, type parameters and hierarchical
	// names are not visible there. So it is one type, resolved once in the
	// model's cache, not again in every instance's private one: cva6 asks
	// for its configuration struct in each generate block's condition.
	// (The name check's probe for cycles works everything out for itself, see
	// specChain.)
	if b.tc != nil && sym.Scope != nil && (sym.Scope.Kind == ScopePackage || sym.Scope.Kind == ScopeUnit) && b.probing() == nil {
		sub := &binder{m: b.m, scope: sym.Scope, quiet: b.quiet, building: b.building, outer: b.around()}
		t := sub.typedefType(sym)
		b.set.AddAll(sub.set.Sorted())
		return t
	}
	tc := b.cache()
	if t, ok := cached(b, tc, byNode, ast.Node(sym.Decl)); ok {
		return t
	}
	defer b.claim(tc)()
	if t, ok := cached(b, tc, byNode, ast.Node(sym.Decl)); ok {
		return t
	}
	td, ok := sym.Decl.(*ast.Typedef)
	busy := tc.working()
	if !ok || busy[sym] {
		return Invalid
	}
	busy[sym] = true
	defer delete(busy, sym)
	alias := &Alias{Name: td.Name}
	keep(b, tc, byNode, ast.Node(sym.Decl), Type(alias)) // a recursive mention (a class holding a handle to itself) finds the alias
	// The target is built aside and set once complete: the alias stays
	// unfinished while its dimensions are resolved, so "typedef int C [C]"
	// finds it so in its index type.
	var target Type
	b.withScope(sym.Scope, func() {
		switch u := td.Underlying.(type) {
		case *ast.TypeAlias:
			if dependentAlias(sym.Scope, &u.Type) {
				target = b.aliasMember(&u.Type)
				break
			}
			target = b.resolveType(&u.Type)
		case *ast.Enum:
			var open *Alias
			if len(td.UnpackedDims) == 0 {
				open = alias
			}
			target = b.aggregateOf(u, td.Name, open)
		case *ast.Struct, *ast.Union:
			target = b.aggregate(u, td.Name)
		default:
			target = Invalid
		}
		// "typedef rec_t list_t [3];" is an array of rec_t (LRM 6.18).
		if target != nil {
			target = b.wrapUnpacked(target, td.UnpackedDims, td.Position)
		}
	})
	// A typedef still being resolved, this one or one that led here, found
	// in the target as an element or an associative array's index type means
	// the type is defined in terms of itself, which LRM 6.18 forbids (a type
	// is declared before it is referred to, and a forward typedef does not
	// complete it). It is left without a type, so the types are never a cycle
	// that whatever walks them would not come out of. selfReferenceRules
	// reports it from the declarations.
	if target == nil || unfinished(target) != nil {
		target = Invalid
	}
	alias.Target = target
	if target == unfollowed {
		// Not a type of its own whose size or use is then found wrong.
		keep(b, tc, byNode, ast.Node(sym.Decl), target)
		return target
	}
	return alias
}

// aliasMember resolves a typedef target T::item once the type parameter
// names a class (LRM 8.23). An inherited typedef takes its parameters from
// the specialization named by the extends clause (LRM 8.13, 8.25).
func (b *binder) aliasMember(t *ast.Type) Type {
	param := b.scope.Lookup(t.PackageQualifier).Symbol
	cl, ok := Resolve(b.typeParamType(param)).(*Class)
	if !ok {
		return Invalid
	}
	member := b.classMember(cl, t.Name)
	if member == nil || member.Kind != SymTypedef && member.Kind != SymTypeParam {
		return Invalid
	}
	if !b.specializedAccess(t, cl, member) {
		return Invalid
	}
	base := b.aliasBase(t, cl, member)
	if IsInvalid(base) || len(t.PackedDims) == 0 {
		return base
	}
	return b.applyPackedDims(base, t)
}

// aliasBase checks the element before adding packed dimensions. Only the
// specialization reveals whether the element is integral (LRM 7.4.1).
func (b *binder) aliasBase(t *ast.Type, cl *Class, member *Symbol) Type {
	base := b.typeIn(cl, member, t.Position, func() Type { return b.memberType(member) })
	if len(t.PackedDims) != 0 && !unknownType(base) && !isTypeParam(Resolve(base)) && !IsIntegral(base) {
		b.errorf(diag.CodeInvalidType, "7.4.1", t.Pos(), "a packed array cannot be made of %s", base)
		return Invalid
	}
	return base
}

// unitOf is the compilation-unit scope around s, or nil.
func unitOf(s *Scope) *Scope {
	for ; s != nil; s = s.Parent {
		if s.Kind == ScopeUnit {
			return s
		}
	}
	return nil
}

// resolveInline resolves an anonymous struct, union or enum written in place.
func (b *binder) resolveInline(t *ast.Type) Type {
	if t.Inline == nil {
		return Invalid
	}
	return b.aggregate(t.Inline, "")
}

// aggregate builds the Type of a struct, union or enum declaration, once per
// source position.
func (b *binder) aggregate(d ast.Decl, name string) Type { return b.aggregateOf(d, name, nil) }

// aggregateOf is aggregate for the declaration of the typedef alias, if it is of
// an enum and not nil (see buildEnum).
func (b *binder) aggregateOf(d ast.Decl, name string, alias *Alias) Type {
	tc := b.cache()
	key := posKey{fmt.Sprintf("%T", d), d.Pos(), unitOf(b.scope)}
	if name != "" {
		key.kind += ":" + name
	}
	if t, ok := cached(b, tc, byPos, key); ok {
		return t
	}
	defer b.claim(tc)()
	if t, ok := cached(b, tc, byPos, key); ok {
		return t
	}
	switch n := d.(type) {
	case *ast.Struct:
		st := &Struct{Name: name, Packed: n.Packed, Signed: n.Packed && n.Signed, decl: d}
		keep(b, tc, byPos, key, Type(st))
		b.withScope(b.m.within(b.scope, n), func() { st.Members = b.members(n.Members) })
		return st
	case *ast.Union:
		un := &Union{Name: name, Packed: n.Packed, Signed: n.Packed && n.Signed, Tagged: n.Tagged, decl: d}
		keep(b, tc, byPos, key, Type(un))
		b.withScope(b.m.within(b.scope, n), func() { un.Members = b.members(n.Members) })
		return un
	case *ast.Enum:
		en := &Enum{Name: name, decl: d}
		keep(b, tc, byPos, key, Type(en))
		b.withScope(b.m.enumScope(b.scope, n), func() { b.buildEnum(en, n, alias) })
		return en
	}
	return Invalid
}

func (b *binder) members(vars []ast.Variable) []Member {
	out := make([]Member, 0, len(vars))
	for i := range vars {
		t := b.varType(&vars[i].Type, vars[i].UnpackedDims)
		if unfinished(t) != nil {
			// The member holds the type being declared. Leaving it without a
			// type keeps the type from being a cycle, which whatever walks
			// one would never come out of. containmentRules reports it.
			t = Invalid
		}
		out = append(out, Member{Name: vars[i].Name, Type: t})
	}
	return out
}

// holds reports whether t contains the alias anywhere inside it, through the
// members of structs and unions and the elements of arrays: a type that holds
// itself has no size, and whatever walks it would never end (LRM 6.18).
func holds(t Type, alias *Alias, seen map[Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.(type) {
	case *Alias:
		return u == alias || holds(u.Target, alias, seen)
	case *UnpackedArray:
		return holds(u.Elem, alias, seen)
	case *DynamicArray:
		return holds(u.Elem, alias, seen)
	case *Queue:
		return holds(u.Elem, alias, seen)
	case *AssocArray:
		return holds(u.Elem, alias, seen)
	case *PackedArray:
		return holds(u.Elem, alias, seen)
	case *Struct:
		if u.Members == nil {
			return true // still being built, from inside the type it would hold
		}
		for _, m := range u.Members {
			if holds(m.Type, alias, seen) {
				return true
			}
		}
	case *Union:
		if u.Members == nil {
			return true
		}
		for _, m := range u.Members {
			if holds(m.Type, alias, seen) {
				return true
			}
		}
	}
	return false
}

// underConstruction reports whether t is a struct or union whose members are
// still being resolved: a type that names it from inside would hold itself.
func underConstruction(t Type) bool {
	switch u := t.(type) {
	case *Struct:
		return u.Members == nil
	case *Union:
		return u.Members == nil
	}
	return false
}

// unfinished is the typedef still being resolved that a value of type t would
// hold, or nil. A class is held by handle, so what it declares is not looked at.
func unfinished(t Type) *Alias {
	for {
		switch u := t.(type) {
		case *Alias:
			if u.Target == nil {
				return u
			}
			t = u.Target
		case *UnpackedArray:
			t = u.Elem
		case *DynamicArray:
			t = u.Elem
		case *Queue:
			t = u.Elem
		case *AssocArray:
			if a := unfinished(u.Index); a != nil {
				return a
			}
			t = u.Elem
		case *PackedArray:
			t = u.Elem
		default:
			return nil
		}
	}
}

// buildEnum fills in an enum's base type and members. A member without a value
// is one more than the previous (LRM 6.19).
//
// A value may be made of the members before it, and of functions of them. So the
// members are added as they are worked out, and alias, the typedef of the enum if
// it has one, is of the type from when its base is known: a member read by a
// later one has the type and the value it has anywhere else.
func (b *binder) buildEnum(en *Enum, n *ast.Enum, alias *Alias) {
	en.Base = typeInt
	if n.BaseType.Name != "" || len(n.BaseType.PackedDims) > 0 {
		en.Base = enumBase(b.resolveType(&n.BaseType))
		// An integer type (LRM 6.19). An enum would do for neither, and could
		// be this one, named as its own base.
		// A type parameter is judged by the type it is given (LRM 6.19 footnote 19).
		if _, ok := Resolve(en.Base).(*Integral); !ok && !IsInvalid(en.Base) && !isTypeParam(Resolve(en.Base)) {
			b.errorf(diag.CodeInvalidType, "6.19", n.BaseType.Position, "the base type of an enum must be an integer type, not %s", en.Base)
			en.Base = typeInt
		}
	}
	if alias != nil {
		alias.Target = en
	}
	w, signed := 32, true
	bits, known := Bits(en.Base)
	if known {
		w, signed = bits, IsSigned(en.Base)
	}
	one := withSign(svint.FromUint64(w, 1), signed)
	unknown := svint.X(w, signed)
	val := withSign(svint.FromInt64(w, 0).Resize(w), signed)
	for i := range n.Members {
		mem := &n.Members[i]
		if mem.ValueExpr != nil {
			var c Const
			if c, known = b.enumValue(en.Base, mem.ValueExpr); known {
				// Extended by its own sign, as a cast does (LRM 6.24.1).
				val, known = withSign(c.Int.Resize(w), signed), bits > 0
			}
		}
		// A range declares consecutive values from the one given.
		for _, name := range mem.Names() {
			if !known {
				en.add(EnumMember{Name: name, Value: unknown, Unknown: true})
				continue
			}
			en.add(EnumMember{Name: name, Value: val})
			val = svint.Add(val, one)
		}
	}
}

// enumBase returns the base type of an enum as written, t, with "b_t [1:0]"
// made a vector when b_t names a bit, logic or reg without a range: a
// type_identifier with a packed dimension is a legal base if it denotes an
// integer_vector_type (LRM 6.19, footnote 19 of Syntax 6-5). The vector is
// unsigned whatever b_t is, as a packed array not declared signed is (LRM
// 7.4.1). Any other t is returned as it is, for the caller to judge.
func enumBase(t Type) Type {
	pa, ok := Resolve(t).(*PackedArray)
	if !ok {
		return t
	}
	if in, ok := Resolve(pa.Elem).(*Integral); ok && in.Base.vector() && !in.HasRange {
		return Vector(in.Base, false, pa.Range)
	}
	return t
}

func withSign(v svint.Value, signed bool) svint.Value {
	if signed {
		return v.AsSigned()
	}
	return v.AsUnsigned()
}

// classType resolves a class declaration to its Type once, with its base class.
func (b *binder) classType(sym *Symbol) Type {
	// A class is one type per declaration whatever an instance's parameters
	// (see Class), so it lives in the shared cache even when b resolves into
	// a private one: a handle type given as a type parameter's value then
	// derives from the same classes everywhere.
	tc := b.m.cache()
	if t, ok := cached(b, tc, byNode, ast.Node(sym.Decl)); ok {
		return t
	}
	defer b.claim(tc)()
	if t, ok := cached(b, tc, byNode, ast.Node(sym.Decl)); ok {
		return t
	}
	cl := &Class{Name: sym.Name, OpenBase: extendsTypeParam(sym)}
	keep(b, tc, byNode, ast.Node(sym.Decl), Type(cl))
	keep(b, tc, classScopes, cl, sym.Child)
	// A class on a cycle of bases has none here, or Super would lead back.
	if sc := b.m.superScope(sym.Child); sc != nil && !b.m.onBaseCycle(sym.Child) {
		if sup, ok := sc.Node.(*ast.Class); ok {
			if ssym, ok := sc.Parent.Own(sup.Name); ok {
				if st, ok := b.classType(ssym).(*Class); ok {
					cl.Super = st
				}
			}
		}
	}
	cl.Interfaces = b.interfaceTypes(sym.Child)
	return cl
}

// extendsTypeParam reports whether the class sym declares extends one of its
// own type parameters, "class c #(type BASE) extends BASE" (LRM 8.25).
func extendsTypeParam(sym *Symbol) bool {
	cl, ok := sym.Decl.(*ast.Class)
	if !ok || cl.Extends == "" || sym.Child == nil {
		return false
	}
	name := cl.Extends
	if len(cl.ExtendsTypes) > 0 {
		if t := cl.ExtendsTypes[0]; t.PackageQualifier == "" {
			name = t.Name
		} else {
			return false
		}
	}
	p, ok := sym.Child.Own(name)
	return ok && p.Kind == SymTypeParam
}

// interfaceTypes is the interface classes the class of scope cs names besides
// its base class: what it implements, and for an interface class the further
// ones it extends.
func (b *binder) interfaceTypes(cs *Scope) []*Class {
	if cs == nil || cs.Parent == nil {
		return nil
	}
	decl, ok := cs.Node.(*ast.Class)
	if !ok {
		return nil
	}
	refs := decl.ImplementsTypes
	if decl.IsInterfaceClass && len(decl.ExtendsTypes) > 1 {
		refs = append(append([]ast.Type(nil), refs...), decl.ExtendsTypes[1:]...)
	}
	var out []*Class
	for _, t := range refs {
		var res Result
		if t.PackageQualifier != "" {
			res = cs.Parent.LookupQualified(append(strings.Split(t.PackageQualifier, "::"), t.Name))
		} else {
			res = cs.Parent.Lookup(t.Name)
		}
		if sym := b.m.classOf(res.Symbol, 0); sym != nil && sym.Child != cs {
			if it, ok := b.classType(sym).(*Class); ok {
				out = append(out, it)
			}
		}
	}
	return out
}

func (b *binder) typeParamType(sym *Symbol) Type {
	b.enclosing(sym)
	if b.tc != nil && b.env != nil {
		if home := b.env.home(sym); home != b.env {
			if home == nil {
				return Invalid
			}
			defer b.useEnv(home)()
			return b.typeParamType(sym)
		}
		if t, ok := b.env.Types[sym]; ok {
			return givenType(t, sym)
		}
		if b.unknownAround(sym) {
			return Invalid
		}
	}
	tc := b.cache()
	if t, ok := cached(b, tc, byNode, ast.Node(sym.Decl)); ok {
		return t
	}
	defer b.claim(tc)()
	if t, ok := cached(b, tc, byNode, ast.Node(sym.Decl)); ok {
		return t
	}
	// A type parameter no instance can override is the type it is declared
	// with, as a typedef is (LRM 6.20.1, 6.20.4): what is built on it is judged
	// where it is written. One whose default names an overridable parameter
	// resolves to that parameter, which stays unknown. So is one of an interface
	// looked at through a virtual interface that gives it none (LRM 25.9).
	fixed := ParamIsLocal(sym) || b.tc != nil && b.env != nil && b.env.defaultsOf(sym.Scope) && !b.env.classes.port
	if decl, ok := sym.Decl.(*ast.Parameter); ok && fixed && decl.DefaultExpr != nil {
		busy := tc.working()
		if busy[sym] {
			return Invalid
		}
		busy[sym] = true
		defer delete(busy, sym)
		alias := &Alias{Name: sym.Name}
		keep(b, tc, byNode, ast.Node(sym.Decl), Type(alias))
		var target Type
		b.withScope(sym.Scope, func() {
			switch d := decl.DefaultExpr.(type) {
			case *ast.TypeExpr:
				if in := d.Type.Inline; in != nil && len(d.Type.PackedDims) == 0 {
					// Built under the parameter's name, as a typedef's is, so the
					// struct is not the one another walk may be building while it
					// reaches this parameter.
					target = b.aggregate(in, sym.Name)
				} else {
					target = b.resolveType(&d.Type)
				}
			case *ast.TypeOrExpr:
				target = b.typeFromName(d.X)
			default:
				target = b.typeFromName(d)
			}
		})
		// A default that names itself, directly or through another parameter,
		// finds the alias still being made: it has no type, which keeps the
		// type from being a cycle that whatever walks it would never leave.
		if target == nil || unfinished(target) != nil || underConstruction(target) || holds(target, alias, map[Type]bool{}) {
			target = Invalid
		}
		alias.Target = target
		if !ParamIsLocal(sym) {
			keep(b, tc, byNode, ast.Node(sym.Decl), target) // as one that is given
			return target
		}
		return alias
	}
	p := &TypeParam{Name: sym.Name, sym: sym}
	keep(b, tc, byNode, ast.Node(sym.Decl), Type(p))
	return p
}

// interfacePortType resolves "port.type_t", a type declared in the interface
// an interface port connects to, or "instance.type_t" of an interface instance
// (LRM 6.18). It has the parameters of the instance that is there when the
// environment knows it, and the interface's defaults otherwise.
func (b *binder) interfacePortType(t *ast.Type) Type {
	port := b.scope.Lookup(t.InterfacePort).Symbol
	if port == nil {
		b.errorf(diag.CodeUndeclared, "23.9", t.Pos(), "%q is not declared", t.InterfacePort)
		return Invalid
	}
	// dims counts the array dimensions the selects must go through. Which
	// element is chosen does not matter: they share their parameters.
	var iface string
	dims := 0
	switch port.Kind {
	case SymPort:
		pt := Resolve(b.typeOfSymbol(port))
		for a, ok := pt.(*UnpackedArray); ok; a, ok = pt.(*UnpackedArray) {
			pt, dims = Resolve(a.Elem), dims+1
		}
		if vi, ok := pt.(*VirtualInterface); ok {
			iface = vi.Interface
			if iface == "" {
				// A generic port: whatever elaboration connected to it, and
				// nothing to check against without that.
				ie := b.env.connected(port)
				if ie == nil || ie.Definition == nil {
					return Invalid
				}
				iface = ie.Definition.Name
			}
		}
	case SymInstance:
		if def, ok := b.m.comp.Lookup(port.Target); ok && def.Kind == DefInterface {
			iface = def.Name
		}
		if in, ok := port.Decl.(*ast.Instance); ok {
			dims = len(in.UnpackedDims)
		}
	}
	if iface == "" {
		b.errorf(diag.CodeInvalidType, "25.3", t.Pos(), "%q is not an interface port or instance", t.InterfacePort)
		return Invalid
	}
	if len(t.InterfaceSelect) != dims {
		b.errorf(diag.CodeInvalidType, "25.3", t.Pos(), "%q has %d array dimensions, and %d are selected", t.InterfacePort, dims, len(t.InterfaceSelect))
		return Invalid
	}
	def, ok := b.m.comp.Lookup(iface)
	if !ok {
		return Invalid // the unknown interface is reported where the port is declared
	}
	ds, ok := b.m.DefinitionScope(def)
	if !ok {
		return Invalid
	}
	sym, ok := ds.Own(t.Name)
	if !ok || sym.Kind != SymTypedef && sym.Kind != SymTypeParam {
		b.errorf(diag.CodeUndeclared, "6.18", t.Pos(), "interface %s has no type %q", iface, t.Name)
		return Invalid
	}
	var out Type
	b.inInterface(port, func() { out = b.memberType(sym) })
	return out
}

// varType resolves a declaration's type together with its unpacked dimensions.
func (b *binder) varType(t *ast.Type, dims []ast.Dim) Type {
	return b.wrapUnpacked(b.resolveType(t), dims, t.Position)
}

// wrapUnpacked wraps elem in unpacked dimensions, the last one innermost, so
// "[2][3]" is two arrays of three (LRM 7.4.2).
func (b *binder) wrapUnpacked(elem Type, dims []ast.Dim, at ast.Position) Type {
	if IsInvalid(elem) {
		return elem
	}
	for i := len(dims) - 1; i >= 0; i-- {
		inner := elem
		elem = b.unpacked(elem, &dims[i], at)
		if IsInvalid(elem) {
			return elem
		}
		// The dimension that takes the array past maxObjectBits is refused
		// there; an element already too large was reported where its type
		// is declared.
		if _, isArr := elem.(*UnpackedArray); isArr && !(b.undecided() && openSize(elem)) {
			if _, ok := objectBits(elem); !ok {
				if _, innerOK := objectBits(inner); innerOK {
					pos := at
					if dims[i].LeftExpr != nil {
						pos = dims[i].LeftExpr.Pos()
					}
					b.errorf(diag.CodeInvalidType, "", pos, "the array is more than the %d bytes svparse allows", math.MaxInt32)
					return Invalid
				}
			}
		}
	}
	return elem
}

// unpacked wraps elem in the unpacked dimension d: fixed [n] or [l:r], dynamic
// [], queue [$], associative [type] or [*].
func (b *binder) unpacked(elem Type, d *ast.Dim, at ast.Position) Type {
	switch {
	case d.Wildcard:
		return &AssocArray{Elem: elem}
	case d.LeftExpr == nil:
		return &DynamicArray{Elem: elem}
	}
	if lit, ok := d.LeftExpr.(*ast.Literal); ok && lit.Kind == ast.LitUnbounded {
		bound := -1
		if d.RightExpr != nil {
			if n, ok := b.constInt(d.RightExpr); ok {
				bound = int(n)
			}
		}
		return &Queue{Elem: elem, Bound: bound}
	}
	if d.RightExpr == nil {
		// "[N]" is a size, but "[T]" is an associative array indexed by T.
		if toe, ok := d.LeftExpr.(*ast.TypeOrExpr); ok && b.scope.ClassifyName(toe) == NameType {
			return &AssocArray{Elem: elem, Index: b.typeFromName(toe.X)}
		}
		if te, ok := d.LeftExpr.(*ast.TypeExpr); ok {
			return &AssocArray{Elem: elem, Index: b.resolveType(&te.Type)}
		}
	}
	r, ok := b.dimRange(d, at, maxElems)
	if !ok {
		return Invalid
	}
	return &UnpackedArray{Elem: elem, Range: r}
}

// scopedType is the type "a::b::name" names, with the values own after it:
// "p::C #(1)".
func (b *binder) scopedType(e *ast.ScopedName, own []ast.ParamOverride) Type {
	if path, ok := scopedPath(e); ok && len(path) >= 2 {
		t := &ast.Type{Position: e.Pos(), Name: path[len(path)-1]}
		for i, p := range path[:len(path)-1] {
			if i > 0 {
				t.PackageQualifier += "::"
			}
			t.PackageQualifier += p
		}
		if ovs := scopedOverrides(e); len(ovs) == len(path) {
			// "A #(1)::B #(2)::t" written as an expression, as inside
			// $bits(): the classes' overrides go where the declaration
			// form puts them (see ast.Type.ScopeOverrides).
			t.QualifierSegment = -1
			scope := make([][]ast.ParamOverride, len(path)-1)
			for i := range scope {
				if ovs[i] == nil {
					continue
				}
				if t.QualifierSegment < 0 {
					t.QualifierSegment, t.QualifierOverrides = i, ovs[i]
					continue
				}
				scope[i] = ovs[i]
				t.ScopeOverrides = scope
			}
			if t.QualifierSegment < 0 {
				t.QualifierSegment = 0
			}
		}
		t.ParamOverrides = own
		return b.resolveType(t)
	}
	return Invalid
}

// typeFromName resolves a name-shaped expression that is known to be a type.
func (b *binder) typeFromName(e ast.Expr) Type {
	switch e := e.(type) {
	case *ast.Ident:
		return b.resolveBase(&ast.Type{Position: e.Pos(), Name: e.Name}, e)
	case *ast.ScopedName:
		return b.scopedType(e, nil)
	case *ast.ParameterizedName:
		if e.Scope == nil {
			return b.resolveBase(&ast.Type{Position: e.Pos(), Name: e.Name, ParamOverrides: e.Overrides}, e)
		}
		sn := &ast.ScopedName{Scope: e.Scope, Name: e.Name}
		sn.SetPos(e.Pos())
		return b.scopedType(sn, e.Overrides)
	case *ast.TypeOrExpr:
		return b.typeFromName(e.X)
	case *ast.RangeSelect:
		// "type L = T [1:0]" reads as a part-select until it is known to name a
		// type: the packed dimension of a type (LRM 6.20.3, A.2.2.1).
		if e.Kind != ast.RangeColon {
			return Invalid
		}
		// "T [1:0][N-1:0]" nests the selects outward: the dimensions go back in
		// the order written, leftmost slowest (LRM 7.4.5).
		var dims []ast.Dim
		var inner ast.Expr = e
		for {
			rs, ok := inner.(*ast.RangeSelect)
			if !ok {
				break
			}
			if rs.Kind != ast.RangeColon {
				return Invalid
			}
			dims = append([]ast.Dim{{LeftExpr: rs.Left, RightExpr: rs.Right}}, dims...)
			inner = rs.X
		}
		base := b.typeFromName(inner)
		if IsInvalid(base) {
			return Invalid
		}
		return b.applyPackedDims(base, &ast.Type{Position: e.Pos(), PackedDims: dims})
	case *ast.TypeExpr:
		return b.resolveType(&e.Type)
	case *ast.TypeRef:
		// "parameter type T = type(a)" (LRM 6.23).
		if tr, ok := b.bindSelf(e).(*BTypeRef); ok {
			return tr.T
		}
	}
	return Invalid
}

// typeOfSymbol returns the declared type of a value symbol.
func (b *binder) typeOfSymbol(sym *Symbol) Type {
	tc := b.cache()
	if t, ok := cached(b, tc, symTypes, sym); ok {
		return t
	}
	defer b.claim(tc)()
	if t, ok := cached(b, tc, symTypes, sym); ok {
		return t
	}
	if e, ok := sym.Owner.(*ast.Enum); ok && sym.Kind == SymEnumMember {
		// Not marked as being worked out: a later member may read this one, and
		// finds the enum as far as it is built (see buildEnum).
		t := b.enumOfMember(sym, e)
		keep(b, tc, symTypes, sym, t)
		return t
	}
	busy := tc.working()
	if busy[sym] {
		if sym.Kind == SymParameter {
			b.errorf(diag.CodeCircularParameter, "6.20", sym.Pos(), "parameter %q depends on itself", sym.Name)
		}
		return Invalid
	}
	busy[sym] = true
	defer delete(busy, sym)

	var t Type = Invalid
	b.withScope(sym.Scope, func() {
		switch d := sym.Decl.(type) {
		case *ast.PatternBind:
			t = b.patternVarType(d)
		case *ast.Variable:
			t = b.varType(&d.Type, d.UnpackedDims)
		case *ast.PortDecl:
			if rv, ok := sym.Redeclared.(*ast.Variable); ok && d.Type.Name == "" && len(d.Type.PackedDims) == 0 {
				t = b.varType(&rv.Type, rv.UnpackedDims)
			} else {
				t = b.varType(&d.Type, d.UnpackedDims)
			}
		case *ast.Port:
			if sym.Port != nil {
				d = sym.Port // with an inherited type
			}
			if _, let := sym.Scope.Node.(*ast.Let); let && d.Type.Name == "" && len(d.Type.PackedDims) == 0 {
				break // it has the type of what each use gives it (LRM 11.12)
			}
			if rv, ok := sym.Redeclared.(*ast.Variable); ok && d.Type.Name == "" {
				t = b.varType(&rv.Type, append(append([]ast.Dim(nil), rv.UnpackedDims...), d.UnpackedDims...))
			} else {
				t = b.varType(&d.Type, d.UnpackedDims)
			}
		case *ast.Arg:
			a := inheritedArg(sym.Scope, d)
			t = b.varType(&a.Type, a.UnpackedDims)
		case *ast.Parameter:
			t = b.parameterType(sym, d)
		case *ast.Foreach:
			t = b.foreachVarType(sym, d.Array, d.Vars)
		case *ast.ConstraintForeach:
			t = b.foreachVarType(sym, d.Array, d.Vars)
		case *ast.GenerateFor:
			t = typeInt
		case *ast.Call:
			t = b.iteratorType(sym, d, sym.Scope)
		case *ast.ClockingSignal:
			t = b.clockvarType(sym, d)
		}
	})
	keep(b, tc, symTypes, sym, t)
	return t
}

// enumOfMember is the type of sym, a member of the enum e.
func (b *binder) enumOfMember(sym *Symbol, e *ast.Enum) (t Type) {
	// One in the header of a loop generate has names that belong to the scope
	// around the loop, but its values may be made of the genvar (LRM 6.19, 27.4).
	b.withScope(b.m.enumScope(sym.Scope, e), func() {
		td := b.m.typedefOwning(sym.Scope, e)
		if td == nil {
			t = b.aggregate(e, "")
			return
		}
		if d := td.Decl.(*ast.Typedef); len(d.UnpackedDims) > 0 {
			// The typedef names an array of the enum, and the member is of the
			// enum (LRM 6.19, 7.4.2).
			t = b.aggregate(e, d.Name)
			return
		}
		t = b.typedefType(td)
	})
	return t
}

// typedefOwning finds the typedef in scope s whose body is the enum e. The
// typedefs of a scope are indexed by their enum the first time one is asked
// for: each member of each enum looked through every symbol of its scope,
// which cost the square of the scope's size (LRM 6.19). A scope's symbols do
// not change once the model is built, and two goroutines building the same
// index build the same one.
func (m *Model) typedefOwning(s *Scope, e *ast.Enum) *Symbol {
	if v, ok := m.enumOwners.Load(s); ok {
		return v.(map[*ast.Enum]*Symbol)[e]
	}
	owners := map[*ast.Enum]*Symbol{}
	for _, sym := range s.order {
		if td, ok := sym.Decl.(*ast.Typedef); ok {
			if en, ok := td.Underlying.(*ast.Enum); ok {
				if _, seen := owners[en]; !seen {
					owners[en] = sym // the first, as the search found
				}
			}
		}
	}
	v, _ := m.enumOwners.LoadOrStore(s, owners)
	return v.(map[*ast.Enum]*Symbol)[e]
}

// parameterType is the type of a parameter: the declared one, or for an untyped
// parameter the type of its value (LRM 6.20.2).
func (b *binder) parameterType(sym *Symbol, p *ast.Parameter) Type {
	if p.Type.Name != "" || len(p.Type.PackedDims) > 0 {
		if p.Type.Name == "type" {
			return Invalid
		}
		return b.varType(&p.Type, p.UnpackedDims)
	}
	if home := b.env.home(sym); home != b.env {
		if home == nil {
			return Invalid
		}
		defer b.useEnv(home)()
		return b.parameterType(sym, p)
	}
	// An override is the final value, so the type is its type, not the
	// default's: "parameter N = '0" given 5 is 32 bits.
	if b.env != nil && len(p.UnpackedDims) == 0 {
		if t, ok := b.env.Types[sym]; ok {
			if b.env.chain != nil {
				return t // made so with the specialization (classValueOverride)
			}
			return inferredParameterType(&p.Type, t)
		}
	}
	if p.DefaultExpr == nil || b.probing().leaves(b.env, sym) {
		return typeInteger
	}
	be := b.bindInferredParameter(p.DefaultExpr)
	if be == nil {
		return Invalid
	}
	return inferredParameterType(&p.Type, be.Type())
}

// bindInferredParameter gives a direct unsized fill the minimum implied
// parameter range (LRM 6.20.2, 6.20.4) before evaluation so every bit is
// filled (LRM 5.7.1). Parentheses disappear in bindSelf, but a literal
// within an operator still takes its width from the expression.
func (b *binder) bindInferredParameter(e ast.Expr) BoundExpr {
	be := b.bindSelf(e)
	if lit, ok := be.(*BLiteral); ok && lit.Kind == ast.LitUnbasedUnsized {
		widenTo(intT(32, false, true), be)
	}
	return be
}

// inferredParameterType uses only the final value for a parameter or localparam
// without a type or range (LRM 6.20.2, 6.20.4). Enums, packed structures and
// packed unions are integral too (LRM 6.11.1). Converting to the operand's
// two-state type instead of a logic vector would lose unknown bits.
func inferredParameterType(decl *ast.Type, t Type) Type {
	if !IsIntegral(t) {
		return t
	}
	w, ok := Bits(t)
	if !ok {
		return t
	}
	signed := IsSigned(t)
	if decl.Signed || decl.Unsigned {
		signed = decl.Signed
	}
	if w == 1 {
		return Vector(BaseLogic, signed, Range{0, 0}) // even one bit has an implied range
	}
	return intT(w, signed, true)
}

// foreachVarType is the type of a foreach loop variable (LRM 12.7.3): the
// index type of an associative array's dimension, int for any other.
func (b *binder) foreachVarType(sym *Symbol, array ast.Expr, vars []string) Type {
	if sym.Scope == nil || sym.Scope.Parent == nil || b.depth > maxDepth {
		return typeInt
	}
	var at Type
	b.depth++
	b.withScope(sym.Scope.Parent, func() {
		if be := b.bindSelf(array); be != nil {
			at = be.Type()
		}
	})
	b.depth--
	for _, name := range vars {
		switch t := Resolve(at).(type) {
		case *UnpackedArray:
			at = t.Elem
		case *DynamicArray:
			at = t.Elem
		case *Queue:
			at = t.Elem
		case *AssocArray:
			if ident.Same(name, sym.Name) {
				if t.Index != nil {
					return t.Index
				}
				return typeInt
			}
			at = t.Elem
		default:
			return typeInt
		}
		if ident.Same(name, sym.Name) {
			return typeInt
		}
	}
	return typeInt
}

// patternVarType is the type of a pattern variable: the type of the part of
// the subject it binds (LRM 12.6).
func (b *binder) patternVarType(p *ast.PatternBind) Type {
	pv, ok := b.m.patternVars[p]
	if !ok {
		return Invalid
	}
	var t Type = Invalid
	b.withScope(pv.outer, func() {
		if be := b.bindSelf(pv.subject); be != nil {
			t = be.Type()
		}
	})
	for _, st := range pv.steps {
		var members []Member
		switch r := Resolve(t).(type) {
		case *Union:
			members = r.Members
		case *Struct:
			members = r.Members
		default:
			return Invalid
		}
		found := false
		for i, m := range members {
			if (st.member != "" && sameName(m.Name, st.member)) || (st.member == "" && i == st.pos) {
				t, found = m.Type, true
				break
			}
		}
		if !found {
			return Invalid
		}
	}
	return t
}
