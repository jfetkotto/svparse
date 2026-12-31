package sema

import (
	"math"
	"math/big"
	"slices"
	"strconv"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// evalCall evaluates constant system functions (LRM 11.2.1) and delegates
// user functions to the statement interpreter.
func (b *binder) evalCall(n *BCall) (Const, bool) {
	if n.Sym != nil && n.Sym.Kind == SymFunction && n.Method == "" && n.Recv == nil {
		return b.callFunction(n)
	}
	if this, ok := n.Recv.(*BThis); ok && this.Super && n.Method == "new" {
		return b.superNew(n)
	}
	if n.Sym != nil && n.Sym.Kind == SymFunction && n.Recv != nil {
		if _, isClass := Resolve(n.Recv.Type()).(*Class); isClass {
			return b.callFunction(n)
		}
	}
	if n.Sym == nil && n.Method != "" && n.Recv != nil {
		if c, ok, handled := b.evalValueMethod(n); handled {
			return c, ok
		}
		return b.evalMethod(n)
	}
	if n.Sym != nil || n.Method != "" || len(n.Name) == 0 || n.Name[0] != '$' {
		return b.notConst("20.8", n.src, "a call of %q is not a constant expression", n.Name)
	}
	if len(n.Args) > 0 {
		if l, ok := n.Args[0].(*laterType); ok {
			now := *n
			now.Args = append(b.laterArgs(n.Name, l), n.Args[1:]...)
			n = &now
		}
	}
	if b.effect == nil && sizeQueries[n.Name] && n.Name != "$bits" && len(n.Args) != 0 {
		if referencesDynamicElement(n.Args[0]) {
			return b.notConst("20.7", n.src, "%s cannot refer to an element of a dynamic object in a constant expression", n.Name)
		}
	}
	switch n.Name {
	case "$bits":
		// A size past the integer $bits returns is a limit of this tool, not
		// one of LRM 20.6.2. Binding the call reported it too, unless the
		// type is a parameter's, known only now: the same diagnostic.
		if t := b.argType(n); !IsInvalid(t) && bitsOverInt(t) {
			b.bitsOverLimit(n.src, t)
			return Const{}, false
		}
		return b.evalQuery(n, "20.6", func(t Type) (int64, bool) { w, ok := bitCount(t); return int64(w), ok })
	case "$dimensions", "$unpacked_dimensions":
		return b.evalQuery(n, "20.7", func(t Type) (int64, bool) {
			dims, unpacked, ok, dynamic := dimensionsOf(t)
			ok = ok && (!dynamic || b.effect != nil)
			if n.Name == "$unpacked_dimensions" {
				return int64(unpacked), ok
			}
			return int64(len(dims)), ok
		})
	case "$size", "$left", "$right", "$low", "$high", "$increment":
		return b.evalDimQuery(n)
	case "$typename":
		t := b.argType(n)
		return strConst(typeName(t)), true
	}

	args := make([]Const, len(n.Args))
	for i, a := range n.Args {
		if _, isType := a.(*BTypeRef); isType {
			return b.notConst("20.8", n.src, "%s does not take a type", n.Name)
		}
		eval := b.eval
		switch n.Name {
		case "$sformatf", "$psprintf":
			eval = b.evalText
		case "$clog2", "$countones", "$onehot", "$onehot0", "$isunknown", "$itor", "$rtoi", "$signed", "$unsigned":
			eval = b.evalWide
		}
		c, ok := eval(a)
		if !ok {
			b.alsoEval(n.Args[i+1:]...)
			return Const{}, false
		}
		if c.wide != 0 && c.Kind == ConstInt && topBit(c.Int) == svint.Bit1 {
			switch n.Name {
			case "$clog2", "$countones", "$onehot", "$onehot0":
				return b.noIntegral(n.src) // bits set up to the top of a width not kept
			}
		}
		args[i] = c
	}
	if want, exact := exactSystemArity(n.Name); exact {
		// Binding already reported the arity error. Omitted arguments
		// count in the source but are absent from the bound arguments.
		call, ok := n.src.(*ast.Call)
		if !ok || len(call.Args) != want || len(n.Args) != want {
			return Const{}, false
		}
	}
	need := func(k int) bool {
		if len(args) < k {
			b.notConst("20.8", n.src, "%s needs %d argument(s)", n.Name, k)
			return false
		}
		return true
	}
	real1 := func(f func(float64) float64) (Const, bool) {
		return realConst(f(b.conv(args[0], typeReal).Real)), true
	}
	real2 := func(f func(a, c float64) float64) (Const, bool) {
		return realConst(f(b.conv(args[0], typeReal).Real, b.conv(args[1], typeReal).Real)), true
	}
	switch n.Name {
	case "$isunbounded":
		if !need(1) {
			return Const{}, false
		}
		return intConst(svint.FromBool(args[0].Kind == ConstUnbounded)), true
	case "$clog2":
		if args[0].Kind != ConstInt {
			return b.notConst("20.8", n.src, "$clog2 needs an integral argument")
		}
		return intConst(svint.Clog2(args[0].Int)), true
	case "$signed", "$unsigned":
		if args[0].Kind != ConstInt {
			return b.notConst("20.8", n.src, "%s needs an integral argument", n.Name)
		}
		args[0].Int = withSign(args[0].Int, n.Name == "$signed")
		return args[0], true
	case "$countones":
		if !need(1) || args[0].Kind != ConstInt {
			return Const{}, false
		}
		return intConst(svint.FromInt64(32, int64(args[0].Int.OnesCount()))), true
	case "$countbits":
		// "$countbits(x, c1, ...)" counts the bits of x equal to any control
		// bit (LRM 20.9).
		if !need(2) || args[0].Kind != ConstInt {
			return Const{}, false
		}
		count := 0
		for i := 0; i < args[0].Int.Width(); i++ {
			for _, c := range args[1:] {
				if c.Kind != ConstInt || c.Int.Width() < 1 {
					return Const{}, false
				}
				if args[0].Int.Bit(i) == c.Int.Bit(0) {
					count++
					break
				}
			}
		}
		return intConst(svint.FromInt64(32, int64(count))), true
	case "$onehot", "$onehot0":
		if !need(1) || args[0].Kind != ConstInt {
			return Const{}, false
		}
		k := args[0].Int.OnesCount()
		return intConst(svint.FromBool(k == 1 || (n.Name == "$onehot0" && k == 0))), true
	case "$isunknown":
		if !need(1) || args[0].Kind != ConstInt {
			return Const{}, false
		}
		return intConst(svint.FromBool(!args[0].Int.IsKnown())), true
	case "$itor":
		return realConst(b.conv(args[0], typeReal).Real), true
	case "$rtoi":
		f := b.conv(args[0], typeReal).Real
		return intConst(svint.FromFloat64(math.Trunc(f), 32, true)), true
	case "$realtobits":
		return intConst(svint.FromUint64(64, math.Float64bits(b.conv(args[0], typeReal).Real))), true
	case "$shortrealtobits":
		if args[0].Invalid() || args[0].Kind != ConstInt && args[0].Kind != ConstReal {
			return Const{}, false
		}
		return intConst(svint.FromUint64(32, uint64(shortrealBits(args[0])))), true
	case "$bitstoshortreal":
		if args[0].Kind != ConstInt || args[0].Invalid() {
			return Const{}, false
		}
		u, _ := b.convAssign(args[0], typeInt).Int.AsUnsigned().Uint64()
		return realConst(shortrealFromBits(uint32(u))), true
	case "$bitstoreal":
		if args[0].Kind != ConstInt {
			return Const{}, false
		}
		u, ok := args[0].Int.AsUnsigned().Resize(64).Uint64()
		if !ok {
			return Const{}, false
		}
		return realConst(math.Float64frombits(u)), true
	case "$sqrt":
		return real1(math.Sqrt)
	case "$exp":
		return real1(math.Exp)
	case "$ln":
		return real1(math.Log)
	case "$log10":
		return real1(math.Log10)
	case "$sin":
		return real1(math.Sin)
	case "$cos":
		return real1(math.Cos)
	case "$tan":
		return real1(math.Tan)
	case "$asin":
		return real1(math.Asin)
	case "$acos":
		return real1(math.Acos)
	case "$atan":
		return real1(math.Atan)
	case "$sinh":
		return real1(math.Sinh)
	case "$cosh":
		return real1(math.Cosh)
	case "$tanh":
		return real1(math.Tanh)
	case "$asinh":
		return real1(math.Asinh)
	case "$acosh":
		return real1(math.Acosh)
	case "$atanh":
		return real1(math.Atanh)
	case "$floor":
		return real1(math.Floor)
	case "$ceil":
		return real1(math.Ceil)
	case "$sformatf", "$psprintf":
		if !need(1) {
			return Const{}, false
		}
		if args[0].Kind != ConstString && (args[0].Kind != ConstInt || !args[0].Int.IsKnown()) {
			return b.notConst("20.8", n.src, "the format of %s must be a constant string", n.Name)
		}
		format := stringOf(args[0])
		text, work, ok := formatConst(format, args[1:], maxConstText)
		if !ok {
			if short, any := withoutLong(args[1:]); any {
				if _, _, ok := formatConst(format, short, maxConstText); ok {
					return b.noIntegral(n.src) // "%h" of a long string
				}
			}
			return b.notConst("21.2.1", n.src, "%s with this format and these arguments is not a constant", n.Name)
		}
		if b.textTooLong(n.src, len(text)) {
			return Const{}, false
		}
		b.environment().steps += len(format)/bytePerStep + work/64
		b.madeText(len(text))
		return strConst(text), true
	case "$pow":
		return real2(math.Pow)
	case "$atan2":
		return real2(math.Atan2)
	case "$hypot":
		return real2(math.Hypot)
	}
	return b.notConst("11.2.1", n.src, "%s is not a constant function", n.Name)
}

// shortrealBits rounds only once (LRM 20.5). Converting a wide integer
// through float64 can put it exactly halfway between two float32 values.
func shortrealBits(c Const) uint32 {
	if c.Kind == ConstInt {
		v := c.Int
		if !v.IsKnown() {
			v = twoState(v) // LRM 6.12.1
		}
		n, _ := v.Big()
		f, _ := new(big.Float).SetInt(n).Float32()
		return math.Float32bits(f)
	}
	if math.IsNaN(c.Real) {
		u := math.Float64bits(c.Real)
		if payload := uint32(u>>29) & 0x7fffff; payload != 0 {
			return uint32(u>>32)&0x80000000 | 0x7f800000 | payload
		}
	}
	return math.Float32bits(float32(c.Real))
}

// shortrealFromBits preserves the sign and payload of a NaN in Const.Real.
// A floating-point conversion would quiet a signaling NaN and lose a bit
// on the return trip (LRM 6.24.1, 20.5).
func shortrealFromBits(u uint32) float64 {
	if u&0x7fffffff > 0x7f800000 {
		return math.Float64frombits(uint64(u&0x80000000)<<32 | 0x7ff0000000000000 | uint64(u&0x7fffff)<<29)
	}
	return float64(math.Float32frombits(u))
}

// withoutLong is args with a short string in place of each that has no integral
// value here, and whether there is any.
func withoutLong(args []Const) ([]Const, bool) {
	out := slices.Clone(args)
	any := false
	for i, a := range out {
		if len(a.Str) > maxIntText || a.wide != 0 {
			out[i], any = strConst("x"), true
		}
	}
	return out, any
}

// bitsOverInt reports a type whose size in bits is known but past the
// integer $bits returns (LRM 20.6.2): a limit of this tool, not a rule.
func bitsOverInt(t Type) bool {
	if _, ok := bitCount(t); ok {
		return false
	}
	_, sized := bitsAt(t, math.MaxInt, 0)
	return sized
}

// bitsOverLimit reports a $bits call at e whose argument, of type t, is
// bitsOverInt, citing no clause. It has a code of its own: a check of an
// expression nothing evaluates (an assignment's, a port connection's)
// reports it from what binding found, where other limits of evaluation are
// reported where they trip.
func (b *binder) bitsOverLimit(e ast.Expr, t Type) {
	var pos ast.Position
	if e != nil {
		pos = e.Pos()
	}
	b.errorf(diag.CodeBitsLimit, "", pos, "$bits of %s is more than %d, the most svparse counts", t, maxBitCount)
}

// laterArgs binds the type l now that its size is needed. It is the same each
// time for one set of parameter values, so a loop binds it once, as it does the
// rest of its body (typeCache.boundExprs), in the cache that has those values.
func (b *binder) laterArgs(name string, l *laterType) (args []BoundExpr) {
	tc, key := b.cache(), boundKey{e: l.src}
	private := tc.shared == nil && b.env != nil
	if private {
		if be, ok := cached(b, tc, boundExprs, key); ok {
			return []BoundExpr{be}
		}
	}
	b.withScope(l.in, func() { args = b.bindSystemArgs(name, []ast.Expr{l.src}) })
	if private && len(args) == 1 && !IsInvalid(b.argType(&BCall{Args: args})) {
		keep(b, tc, boundExprs, key, args[0])
	}
	return args
}

// argType is the type of a call's first argument: the type itself for a type
// operand, else the expression's type. A type parameter is the type the
// environment gives it, as "$bits(T)" is evaluated per instance.
func (b *binder) argType(n *BCall) Type {
	if len(n.Args) == 0 {
		return Invalid
	}
	t := n.Args[0].Type()
	if tr, ok := n.Args[0].(*BTypeRef); ok {
		t = tr.T
	}
	if tp, ok := Resolve(t).(*TypeParam); ok && tp.sym != nil && b.env != nil {
		if v, ok := b.env.typeOf(tp.sym); ok {
			return v
		}
	}
	return t
}

func (b *binder) evalQuery(n *BCall, clause string, f func(Type) (int64, bool)) (Const, bool) {
	t := b.argType(n)
	if stopped(t) {
		return b.noValue()
	}
	if IsInvalid(t) {
		return Const{}, false
	}
	v, ok := f(t)
	if !ok && b.around() != nil && Resolve(t) == Invalid {
		return Const{}, false // what is wrong with it is said where it is declared
	}
	if !ok {
		if clause == "20.7" {
			_, _, _, dynamic := dimensionsOf(t)
			if dynamic {
				return b.fixedArrayQueryType(n, t)
			}
		}
		return b.notConst(clause, n.src, "%s of %s is not known at compile time", n.Name, t)
	}
	return intConst(svint.FromInt64(32, v)), true
}

// referencesDynamicElement checks the operand of type() or a constant array query
// without evaluating it (LRM 20.7, 6.23). A selection can have a fixed-size
// result even when it selects an array element or character of variable-size
// storage (LRM 6.16, 7.4), or an instance property (LRM 8.9, 8.19).
func referencesDynamicElement(e BoundExpr) bool {
	found := false
	WalkBound(e, func(x BoundExpr) bool {
		if found {
			return false
		}
		var base BoundExpr
		var property *Symbol
		switch n := x.(type) {
		case *BIndex:
			base = n.X
		case *BPartSelect:
			base = n.X
		case *BName:
			property = n.Sym // an implicit this (LRM 8.11)
		case *BMember:
			property = n.Sym
		case *BCall:
			// WalkBound visits the receiver and arguments. The with
			// expression also belongs to the operand (LRM 7.12).
			found = n.With != nil && referencesDynamicElement(n.With)
		}
		if property != nil && isProperty(property) && !isStaticProperty(property) {
			found = true
		}
		if base != nil {
			t := Resolve(base.Type())
			switch t.(type) {
			case *DynamicArray, *Queue, *AssocArray:
				found = true
			default:
				found = t == String
			}
		}
		return !found
	})
	return found
}

// dimensionsOf lists the fixed dimensions of a type, unpacked ones first and
// then packed ones, each outermost first (LRM 20.7). The second result is how
// many are unpacked. A dynamic dimension stops the walk, while dynamically
// sized aggregate members affect only the fixed-size test.
func dimensionsOf(t Type) (dims []Range, unpacked int, complete, dynamic bool) {
	// The dimension list has its own limit. Check the entire type even
	// when the requested dimension fits in that list (LRM 20.7).
	dynamic = dynamicArrayQueryType(t)
	for i := 0; i < 64; i++ {
		switch u := Resolve(t).(type) {
		case *UnpackedArray:
			dims = append(dims, u.Range)
			unpacked++
			t = u.Elem
			continue
		case *DynamicArray, *Queue, *AssocArray:
			return dims, unpacked, false, true
		case *PackedArray:
			dims = append(dims, u.Range)
			t = u.Elem
			continue
		case *Integral:
			if u.HasRange {
				dims = append(dims, u.Range)
			} else if w := u.Width(); w > 1 {
				dims = append(dims, Range{w - 1, 0})
			}
		case *Enum:
			t = u.Base
			continue
		case *Struct, *Union:
			if IsIntegral(u) {
				if w, ok := Bits(u); ok && w > 0 {
					dims = append(dims, Range{w - 1, 0})
				}
			}
		}
		return dims, unpacked, true, dynamic
	}
	return dims, unpacked, false, dynamic
}

// dynamicArrayQueryType looks for variable-size data without treating members
// as dimensions of the object (LRM 6.24.3, 20.7). Walk each type once, since
// aggregates may share types or form cycles in an incomplete declaration.
func dynamicArrayQueryType(t Type) bool {
	seen := make(map[Type]bool)
	work := []Type{Resolve(t)}
	for len(work) > 0 {
		t = work[len(work)-1]
		work = work[:len(work)-1]
		if seen[t] {
			continue
		}
		seen[t] = true
		var members []Member
		switch u := t.(type) {
		case *DynamicArray, *Queue, *AssocArray:
			return true
		case *UnpackedArray:
			work = append(work, Resolve(u.Elem))
		case *Struct:
			members = u.Members
		case *Union:
			members = u.Members
		}
		for _, m := range members {
			work = append(work, Resolve(m.Type))
		}
	}
	return false
}

func (b *binder) fixedArrayQueryType(n *BCall, t Type) (Const, bool) {
	if _, isType := n.Args[0].(*BTypeRef); isType {
		b.errorf(diag.CodeInvalidExpression, "20.7", n.src.Pos(), "%s needs a fixed-size type when given a type identifier", n.Name)
		return Const{}, false
	}
	return b.notConst("20.7", n.src, "%s needs a fixed-size first argument type in a constant expression (got %s)", n.Name, t)
}

// evalDimQuery handles $size, $left, $right, $low, $high and $increment, whose
// optional second argument picks the dimension (default 1).
func (b *binder) evalDimQuery(n *BCall) (Const, bool) {
	t := b.argType(n)
	if stopped(t) || b.undecided() && openSize(t) {
		return b.noValue()
	}
	if IsInvalid(t) {
		return Const{}, false
	}
	dim := int64(1)
	if len(n.Args) > 1 {
		c, ok := b.eval(n.Args[1])
		if !ok {
			return Const{}, false
		}
		if dim, ok = c.Int64(); !ok {
			return b.notConst("20.7", n.src, "the dimension must be a constant integer")
		}
	}
	dims, _, ok, dynamic := dimensionsOf(t)
	// The first argument's whole type must be fixed-size for a direct
	// constant query, even if the chosen dimension is fixed (LRM 20.7).
	// The constant-function interpreter retains evaluation of local arrays.
	if dynamic && b.effect == nil {
		return b.fixedArrayQueryType(n, t)
	}
	if dynamic && b.effect != nil && b.invalidQueryDimension(n, t, dim) {
		return Const{}, false
	}
	if !ok && dim == int64(len(dims))+1 {
		// A dynamic array or queue: its value has the size (LRM 20.7).
		r, size, known := b.valueRange(n, len(dims))
		if known && size == 0 {
			// An empty array has a size and no bounds (LRM 20.7).
			if n.Name == "$size" {
				return intConst(svint.FromInt64(32, 0).AsSigned()), true
			}
			return intConst(svint.X(32, true)), true
		}
		if known {
			dims, ok = append(dims, r), true
		}
	}
	if dim < 1 || dim > int64(len(dims)) {
		if !ok {
			return b.notConst("20.7", n.src, "%s of %s is not known at compile time", n.Name, t)
		}
		return intConst(svint.X(32, true)), true
	}
	r := dims[dim-1]
	if r.open() {
		return Const{}, false
	}
	var v int64
	switch n.Name {
	case "$size":
		v = int64(r.Size())
	case "$left":
		v = int64(r.Left)
	case "$right":
		v = int64(r.Right)
	case "$low":
		v = int64(min(r.Left, r.Right))
	case "$high":
		v = int64(max(r.Left, r.Right))
	case "$increment":
		v = 1
		if r.Left < r.Right {
			v = -1
		}
	}
	return intConst(svint.FromInt64(32, v)), true
}

// valueRange is the range "[0:size-1]" and the size of the dynamic array or queue reached
// through depth fixed-size dimensions of a query's first argument.
func (b *binder) valueRange(n *BCall, depth int) (Range, int, bool) {
	if len(n.Args) == 0 || n.Args[0] == nil {
		return Range{}, 0, false
	}
	if _, isType := n.Args[0].(*BTypeRef); isType {
		return Range{}, 0, false
	}
	t := b.argType(n)
	for i := 0; i < depth; i++ {
		ua, ok := Resolve(t).(*UnpackedArray)
		if !ok {
			return Range{}, 0, false
		}
		t = ua.Elem
	}
	switch Resolve(t).(type) {
	case *DynamicArray, *Queue:
	default:
		return Range{}, 0, false
	}
	v, ok := b.eval(n.Args[0])
	for i := 0; ok && i < depth; i++ {
		ok = v.Kind == ConstArray && v.Len() > 0
		if ok {
			v = v.Elem(0)
		}
	}
	if !ok || v.Kind != ConstArray {
		return Range{}, 0, false
	}
	return Range{0, v.Len() - 1}, v.Len(), true
}

// evalAssocMethod evaluates num(), size() and exists(k) of an associative
// array (LRM 7.9.1, 7.9.3). first, last, next, prev and delete change a
// variable and run as statements of a constant function.
func (b *binder) evalAssocMethod(n *BCall, aa *AssocArray) (Const, bool) {
	switch n.Method {
	case "num", "size", "exists":
	case "sum", "product", "and", "or", "xor", "find", "find_index", "find_first", "find_first_index",
		"find_last", "find_last_index", "min", "max", "unique", "unique_index":
		return b.evalArrayMethod(n)
	case "first", "last", "next", "prev":
		if call, ok := n.src.(*ast.Call); ok && b.effect != nil {
			return b.effect(call)
		}
		return b.notConst("7.9", n.src, "%s assigns its argument, so it can only run in a constant function", n.Method)
	default:
		return b.notConst("7.9", n.src, "the associative array method %s is not supported in a constant expression", n.Method)
	}
	v, ok := b.eval(n.Recv)
	if !ok {
		return Const{}, false
	}
	if v.Kind != ConstAssoc {
		return b.notConst("7.9", n.src, "the array has no constant value")
	}
	if n.Method != "exists" {
		return intConst(svint.FromInt64(32, int64(len(v.Keys))).AsSigned()), true
	}
	if len(n.Args) != 1 {
		return b.notConst("7.9", n.src, "exists takes one key")
	}
	k, ok := b.eval(n.Args[0])
	if !ok {
		return Const{}, false
	}
	found := false
	if key, valid := b.assocKey(k, aa); valid {
		_, found = assocFind(v, key)
	}
	r := int64(0)
	if found {
		r = 1
	}
	return intConst(svint.FromInt64(32, r).AsSigned()), true
}

// typeName is the name $typename gives a type: a typedef that makes an
// equivalent type is resolved back to the type it names, also as the element
// of an array (LRM 20.6.1 step a).
func typeName(t Type) string {
	switch t := Resolve(t).(type) {
	case *PackedArray:
		return typeName(t.Elem) + " " + t.Range.String()
	case *UnpackedArray:
		return typeName(t.Elem) + " " + t.Range.String()
	case *DynamicArray:
		return typeName(t.Elem) + " []"
	case *Queue:
		if t.Bound >= 0 {
			return typeName(t.Elem) + " [$:" + strconv.Itoa(t.Bound) + "]"
		}
		return typeName(t.Elem) + " [$]"
	case *AssocArray:
		if t.Index == nil {
			return typeName(t.Elem) + " [*]"
		}
		return typeName(t.Elem) + " [" + typeName(t.Index) + "]"
	default:
		return t.String()
	}
}
